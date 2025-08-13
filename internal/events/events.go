package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/eic-project-demo/internal/models"
)

// Event represents a base event structure
type Event struct {
	ID          uuid.UUID       `json:"id" validate:"required"`
	Type        EventType       `json:"type" validate:"required"`
	Source      string          `json:"source" validate:"required"`
	Data        json.RawMessage `json:"data" validate:"required"`
	Timestamp   time.Time       `json:"timestamp" validate:"required"`
	Version     string          `json:"version" validate:"required"`
	CorrelationID string        `json:"correlation_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// EventType represents the type of event
type EventType string

const (
	EventTypeOrderCreated      EventType = "order.created"
	EventTypeOrderUpdated      EventType = "order.updated"
	EventTypeOrderCancelled    EventType = "order.cancelled"
	EventTypeInventoryUpdated  EventType = "inventory.updated"
	EventTypePaymentProcessed  EventType = "payment.processed"
	EventTypePaymentFailed     EventType = "payment.failed"
	EventTypeNotificationSent  EventType = "notification.sent"
	EventTypeNotificationFailed EventType = "notification.failed"
)

// OrderCreatedEvent represents an order creation event
type OrderCreatedEvent struct {
	OrderID     uuid.UUID `json:"order_id" validate:"required"`
	CustomerID  string    `json:"customer_id" validate:"required"`
	TotalAmount float64   `json:"total_amount" validate:"required,min=0"`
	Currency    string    `json:"currency" validate:"required"`
	Items       []models.OrderItem `json:"items" validate:"required,min=1"`
	CreatedAt   time.Time `json:"created_at" validate:"required"`
}

// OrderUpdatedEvent represents an order update event
type OrderUpdatedEvent struct {
	OrderID    uuid.UUID           `json:"order_id" validate:"required"`
	OldStatus  models.OrderStatus  `json:"old_status" validate:"required"`
	NewStatus  models.OrderStatus  `json:"new_status" validate:"required"`
	UpdatedAt  time.Time           `json:"updated_at" validate:"required"`
	Reason     string              `json:"reason,omitempty"`
}

// OrderCancelledEvent represents an order cancellation event
type OrderCancelledEvent struct {
	OrderID    uuid.UUID `json:"order_id" validate:"required"`
	CustomerID string    `json:"customer_id" validate:"required"`
	Reason     string    `json:"reason,omitempty"`
	CancelledAt time.Time `json:"cancelled_at" validate:"required"`
}

// InventoryUpdatedEvent represents an inventory update event
type InventoryUpdatedEvent struct {
	ProductID    string    `json:"product_id" validate:"required"`
	OldQuantity  int       `json:"old_quantity" validate:"required,min=0"`
	NewQuantity  int       `json:"new_quantity" validate:"required,min=0"`
	OrderID      uuid.UUID `json:"order_id" validate:"required"`
	UpdatedAt    time.Time `json:"updated_at" validate:"required"`
}

// PaymentProcessedEvent represents a successful payment event
type PaymentProcessedEvent struct {
	OrderID       uuid.UUID `json:"order_id" validate:"required"`
	CustomerID    string    `json:"customer_id" validate:"required"`
	Amount        float64   `json:"amount" validate:"required,min=0"`
	Currency      string    `json:"currency" validate:"required"`
	PaymentMethod string    `json:"payment_method" validate:"required"`
	TransactionID string    `json:"transaction_id" validate:"required"`
	ProcessedAt   time.Time `json:"processed_at" validate:"required"`
}

// PaymentFailedEvent represents a failed payment event
type PaymentFailedEvent struct {
	OrderID       uuid.UUID `json:"order_id" validate:"required"`
	CustomerID    string    `json:"customer_id" validate:"required"`
	Amount        float64   `json:"amount" validate:"required,min=0"`
	Currency      string    `json:"currency" validate:"required"`
	PaymentMethod string    `json:"payment_method" validate:"required"`
	ErrorCode     string    `json:"error_code" validate:"required"`
	ErrorMessage  string    `json:"error_message" validate:"required"`
	FailedAt      time.Time `json:"failed_at" validate:"required"`
}

// NotificationSentEvent represents a successful notification event
type NotificationSentEvent struct {
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	CustomerID     string    `json:"customer_id" validate:"required"`
	NotificationType string  `json:"notification_type" validate:"required"`
	Channel        string    `json:"channel" validate:"required"`
	SentAt         time.Time `json:"sent_at" validate:"required"`
}

// NotificationFailedEvent represents a failed notification event
type NotificationFailedEvent struct {
	OrderID        uuid.UUID `json:"order_id" validate:"required"`
	CustomerID     string    `json:"customer_id" validate:"required"`
	NotificationType string  `json:"notification_type" validate:"required"`
	Channel        string    `json:"channel" validate:"required"`
	ErrorCode      string    `json:"error_code" validate:"required"`
	ErrorMessage   string    `json:"error_message" validate:"required"`
	FailedAt       time.Time `json:"failed_at" validate:"required"`
}

// EventHandler defines the interface for handling events
type EventHandler interface {
	Handle(event Event) error
	CanHandle(eventType EventType) bool
}

// EventPublisher defines the interface for publishing events
type EventPublisher interface {
	Publish(event Event) error
	PublishAsync(event Event) error
}

// EventSubscriber defines the interface for subscribing to events
type EventSubscriber interface {
	Subscribe(eventType EventType, handler EventHandler) error
	Unsubscribe(eventType EventType, handler EventHandler) error
}

// EventBus defines the interface for the event bus
type EventBus interface {
	EventPublisher
	EventSubscriber
	Start() error
	Stop() error
}

// NewEvent creates a new event with the given parameters
func NewEvent(eventType EventType, source string, data interface{}, correlationID string) (*Event, error) {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	return &Event{
		ID:            uuid.New(),
		Type:          eventType,
		Source:        source,
		Data:          dataBytes,
		Timestamp:     time.Now().UTC(),
		Version:       "1.0",
		CorrelationID: correlationID,
		Metadata:      make(map[string]interface{}),
	}, nil
}

// GetData unmarshals the event data into the provided interface
func (e *Event) GetData(v interface{}) error {
	return json.Unmarshal(e.Data, v)
}

// AddMetadata adds metadata to the event
func (e *Event) AddMetadata(key string, value interface{}) {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
}

// IsValid checks if the event is valid
func (e *Event) IsValid() bool {
	return e.ID != uuid.Nil && 
		   e.Type != "" && 
		   e.Source != "" && 
		   len(e.Data) > 0 && 
		   !e.Timestamp.IsZero() && 
		   e.Version != ""
}
