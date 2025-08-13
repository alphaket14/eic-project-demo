package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/google/uuid"
)

// NATSEventBus implements EventBus using NATS
type NATSEventBus struct {
	nc           *nats.Conn
	js           nats.JetStreamContext
	handlers     map[EventType][]EventHandler
	handlersMux  sync.RWMutex
	config       *NATSConfig
	ctx          context.Context
	cancel       context.CancelFunc
	subscriptions []*nats.Subscription
}

// NATSConfig holds NATS configuration
type NATSConfig struct {
	URL         string
	ClusterID   string
	ClientID    string
	QueueGroup  string
	MaxReconnects int
	ReconnectWait time.Duration
	ConnectTimeout time.Duration
}

// LoadNATSConfig loads NATS configuration from environment variables
func LoadNATSConfig() *NATSConfig {
	return &NATSConfig{
		URL:           getEnv("NATS_URL", "nats://localhost:4222"),
		ClusterID:     getEnv("NATS_CLUSTER_ID", "test-cluster"),
		ClientID:      getEnv("NATS_CLIENT_ID", "eic-client"),
		QueueGroup:    getEnv("NATS_QUEUE_GROUP", "order-processors"),
		MaxReconnects: getEnvAsInt("NATS_MAX_RECONNECTS", 10),
		ReconnectWait: getEnvAsDuration("NATS_RECONNECT_WAIT", 2*time.Second),
		ConnectTimeout: getEnvAsDuration("NATS_CONNECT_TIMEOUT", 10*time.Second),
	}
}

// NewNATSEventBus creates a new NATS event bus
func NewNATSEventBus(config *NATSConfig) (*NATSEventBus, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Connect to NATS
	nc, err := nats.Connect(
		config.URL,
		nats.Name(config.ClientID),
		nats.MaxReconnects(config.MaxReconnects),
		nats.ReconnectWait(config.ReconnectWait),
		nats.ConnectTimeout(config.ConnectTimeout),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("NATS reconnected to %s", nc.ConnectedUrl())
		}),
		nats.ErrorHandler(func(nc *nats.Conn, sub *nats.Subscription, err error) {
			log.Printf("NATS error: %v", err)
		}),
	)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	// Create JetStream context
	js, err := nc.JetStream()
	if err != nil {
		nc.Close()
		cancel()
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	// Create stream if it doesn't exist
	stream, err := js.StreamInfo("EVENTS")
	if err != nil {
		// Stream doesn't exist, create it
		streamConfig := &nats.StreamConfig{
			Name:     "EVENTS",
			Subjects: []string{"events.*"},
			Retention: nats.LimitsPolicy,
			MaxAge:   24 * time.Hour,
			MaxMsgs:  10000,
			Storage:  nats.FileStorage,
		}
		
		_, err = js.AddStream(streamConfig)
		if err != nil {
			nc.Close()
			cancel()
			return nil, fmt.Errorf("failed to create stream: %w", err)
		}
		log.Println("Created EVENTS stream")
	} else {
		log.Printf("Using existing EVENTS stream: %s", stream.Config.Name)
	}

	eventBus := &NATSEventBus{
		nc:           nc,
		js:           js,
		handlers:     make(map[EventType][]EventHandler),
		config:       config,
		ctx:          ctx,
		cancel:       cancel,
		subscriptions: make([]*nats.Subscription, 0),
	}

	return eventBus, nil
}

// Start starts the event bus
func (n *NATSEventBus) Start() error {
	log.Println("Starting NATS event bus...")
	
	// Subscribe to all event types
	for eventType := range n.handlers {
		if err := n.subscribeToEventType(eventType); err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", eventType, err)
		}
	}
	
	log.Println("NATS event bus started successfully")
	return nil
}

// Stop stops the event bus
func (n *NATSEventBus) Stop() error {
	log.Println("Stopping NATS event bus...")
	
	// Cancel context
	n.cancel()
	
	// Unsubscribe all subscriptions
	for _, sub := range n.subscriptions {
		sub.Unsubscribe()
	}
	
	// Close NATS connection
	if n.nc != nil {
		n.nc.Close()
	}
	
	log.Println("NATS event bus stopped")
	return nil
}

// Publish publishes an event synchronously
func (n *NATSEventBus) Publish(event Event) error {
	if !event.IsValid() {
		return fmt.Errorf("invalid event: %+v", event)
	}

	subject := fmt.Sprintf("events.%s", event.Type)
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Publish to JetStream for persistence
	ack, err := n.js.Publish(subject, eventBytes)
	if err != nil {
		return fmt.Errorf("failed to publish event to JetStream: %w", err)
	}

	log.Printf("Published event %s with ID %s, stream sequence: %d", 
		event.Type, event.ID, ack.Sequence)

	return nil
}

// PublishAsync publishes an event asynchronously
func (n *NATSEventBus) PublishAsync(event Event) error {
	go func() {
		if err := n.Publish(event); err != nil {
			log.Printf("Async publish failed for event %s: %v", event.ID, err)
		}
	}()
	return nil
}

// Subscribe subscribes to events of a specific type
func (n *NATSEventBus) Subscribe(eventType EventType, handler EventHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	n.handlersMux.Lock()
	defer n.handlersMux.Unlock()

	// Add handler to the list
	n.handlers[eventType] = append(n.handlers[eventType], handler)

	// Subscribe to the event type if this is the first handler
	if len(n.handlers[eventType]) == 1 {
		if err := n.subscribeToEventType(eventType); err != nil {
			return fmt.Errorf("failed to subscribe to event type %s: %w", eventType, err)
		}
	}

	log.Printf("Subscribed handler to event type: %s", eventType)
	return nil
}

// Unsubscribe unsubscribes from events of a specific type
func (n *NATSEventBus) Unsubscribe(eventType EventType, handler EventHandler) error {
	n.handlersMux.Lock()
	defer n.handlersMux.Unlock()

	handlers, exists := n.handlers[eventType]
	if !exists {
		return fmt.Errorf("no handlers found for event type: %s", eventType)
	}

	// Remove the specific handler
	for i, h := range handlers {
		if h == handler {
			n.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			break
		}
	}

	// If no more handlers, unsubscribe from the event type
	if len(n.handlers[eventType]) == 0 {
		delete(n.handlers, eventType)
		// Note: We don't unsubscribe from NATS here as other handlers might be added later
	}

	log.Printf("Unsubscribed handler from event type: %s", eventType)
	return nil
}

// subscribeToEventType subscribes to a specific event type in NATS
func (n *NATSEventBus) subscribeToEventType(eventType EventType) error {
	subject := fmt.Sprintf("events.%s", eventType)
	
	// Subscribe with queue group for load balancing
	sub, err := n.js.QueueSubscribe(subject, n.config.QueueGroup, func(msg *nats.Msg) {
		n.handleMessage(msg)
	}, nats.DeliverNew(), nats.AckExplicit())
	
	if err != nil {
		return fmt.Errorf("failed to subscribe to subject %s: %w", subject, err)
	}

	n.subscriptions = append(n.subscriptions, sub)
	log.Printf("Subscribed to NATS subject: %s with queue group: %s", subject, n.config.QueueGroup)
	
	return nil
}

// handleMessage handles incoming NATS messages
func (n *NATSEventBus) handleMessage(msg *nats.Msg) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in message handler: %v", r)
			msg.Nak()
		}
	}()

	var event Event
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		log.Printf("Failed to unmarshal event: %v", err)
		msg.Nak()
		return
	}

	if !event.IsValid() {
		log.Printf("Invalid event received: %+v", event)
		msg.Nak()
		return
	}

	// Get handlers for this event type
	n.handlersMux.RLock()
	handlers := make([]EventHandler, len(n.handlers[event.Type]))
	copy(handlers, n.handlers[event.Type])
	n.handlersMux.RUnlock()

	if len(handlers) == 0 {
		log.Printf("No handlers found for event type: %s", event.Type)
		msg.Ack()
		return
	}

	// Process event with all handlers
	success := true
	for _, handler := range handlers {
		if handler.CanHandle(event.Type) {
			if err := handler.Handle(event); err != nil {
				log.Printf("Handler failed for event %s: %v", event.ID, err)
				success = false
			}
		}
	}

	// Acknowledge or negative acknowledge based on success
	if success {
		msg.Ack()
		log.Printf("Successfully processed event %s", event.ID)
	} else {
		msg.Nak()
		log.Printf("Failed to process event %s, will retry", event.ID)
	}
}

// GetConnection returns the underlying NATS connection
func (n *NATSEventBus) GetConnection() *nats.Conn {
	return n.nc
}

// GetJetStream returns the JetStream context
func (n *NATSEventBus) GetJetStream() nats.JetStreamContext {
	return n.js
}

// IsConnected checks if the event bus is connected to NATS
func (n *NATSEventBus) IsConnected() bool {
	return n.nc != nil && n.nc.IsConnected()
}

// GetStats returns NATS connection statistics
func (n *NATSEventBus) GetStats() *nats.Statistics {
	if n.nc != nil {
		return n.nc.Stats()
	}
	return nil
}

// Helper functions for environment variables
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := fmt.Sscanf(value, "%d", &fallback); err == nil && intValue == 1 {
			return fallback
		}
	}
	return fallback
}

func getEnvAsDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}
