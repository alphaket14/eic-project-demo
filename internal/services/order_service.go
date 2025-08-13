package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/eic-project-demo/internal/models"
	"github.com/eic-project-demo/internal/events"
	"github.com/eic-project-demo/internal/repository"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrOrderNotFound            = errors.New("order not found")
	ErrInvalidStatusTransition  = errors.New("invalid status transition")
	ErrOrderCannotBeCancelled   = errors.New("order cannot be cancelled")
	ErrOrderCannotBeProcessed   = errors.New("order cannot be processed")
	ErrInvalidOrderData         = errors.New("invalid order data")
)

// OrderService handles business logic for order operations
type OrderService struct {
	orderRepo repository.OrderRepository
	eventBus  events.EventBus
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo repository.OrderRepository, eventBus events.EventBus) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		eventBus:  eventBus,
	}
}

// CreateOrder creates a new order and publishes OrderCreated event
func (s *OrderService) CreateOrder(ctx context.Context, req models.CreateOrderRequest) (*models.Order, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidOrderData, err)
	}

	// Create order with generated ID and timestamps
	now := time.Now().UTC()
	order := &models.Order{
		ID:         uuid.New(),
		CustomerID: req.CustomerID,
		Status:     models.OrderStatusPending,
		Items:      make([]models.OrderItem, len(req.Items)),
		Currency:   req.Currency,
		CreatedAt:  now,
		UpdatedAt:  now,
		Metadata:   req.Metadata,
	}

	// Process order items
	for i, itemReq := range req.Items {
		order.Items[i] = models.OrderItem{
			ID:         uuid.New(),
			ProductID:  itemReq.ProductID,
			Quantity:   itemReq.Quantity,
			UnitPrice:  itemReq.UnitPrice,
			TotalPrice: float64(itemReq.Quantity) * itemReq.UnitPrice,
			Metadata:   itemReq.Metadata,
		}
	}

	// Calculate total amount
	order.CalculateTotal()

	// Validate the complete order
	if err := order.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidOrderData, err)
	}

	// Save order to database
	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	// Publish OrderCreated event
	orderCreatedEvent := events.OrderCreatedEvent{
		OrderID:     order.ID,
		CustomerID:  order.CustomerID,
		TotalAmount: order.TotalAmount,
		Currency:    order.Currency,
		Items:       order.Items,
		CreatedAt:   order.CreatedAt,
	}

	event, err := events.NewEvent(
		events.EventTypeOrderCreated,
		"order-service",
		orderCreatedEvent,
		order.ID.String(),
	)
	if err != nil {
		// Log error but don't fail the operation
		// In production, you might want to implement retry logic or dead letter queue
		fmt.Printf("Failed to create event: %v\n", err)
	} else {
		if err := s.eventBus.PublishAsync(*event); err != nil {
			fmt.Printf("Failed to publish event: %v\n", err)
		}
	}

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *OrderService) GetOrder(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to retrieve order: %w", err)
	}
	return order, nil
}

// ListOrders retrieves a paginated list of orders with optional filters
func (s *OrderService) ListOrders(ctx context.Context, page, limit int, filters map[string]interface{}) ([]*models.Order, int, error) {
	offset := (page - 1) * limit
	
	orders, err := s.orderRepo.List(ctx, offset, limit, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to retrieve orders: %w", err)
	}

	total, err := s.orderRepo.Count(ctx, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count orders: %w", err)
	}

	return orders, total, nil
}

// UpdateOrder updates an existing order and publishes OrderUpdated event if status changes
func (s *OrderService) UpdateOrder(ctx context.Context, id uuid.UUID, req models.UpdateOrderRequest) (*models.Order, error) {
	// Get existing order
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to retrieve order: %w", err)
	}

	oldStatus := order.Status
	statusChanged := false

	// Update status if provided
	if req.Status != nil {
		if !order.IsValidStatus(*req.Status) {
			return nil, fmt.Errorf("%w: cannot transition from %s to %s", 
				ErrInvalidStatusTransition, oldStatus, *req.Status)
		}
		order.Status = *req.Status
		statusChanged = true
	}

	// Update metadata if provided
	if req.Metadata != nil {
		if order.Metadata == nil {
			order.Metadata = make(models.Metadata)
		}
		for key, value := range req.Metadata {
			order.Metadata[key] = value
		}
	}

	// Update timestamp
	order.UpdatedAt = time.Now().UTC()

	// Save updated order
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Publish OrderUpdated event if status changed
	if statusChanged {
		orderUpdatedEvent := events.OrderUpdatedEvent{
			OrderID:    order.ID,
			OldStatus:  oldStatus,
			NewStatus:  order.Status,
			UpdatedAt:  order.UpdatedAt,
		}

		event, err := events.NewEvent(
			events.EventTypeOrderUpdated,
			"order-service",
			orderUpdatedEvent,
			order.ID.String(),
		)
		if err != nil {
			fmt.Printf("Failed to create update event: %v\n", err)
		} else {
			if err := s.eventBus.PublishAsync(*event); err != nil {
				fmt.Printf("Failed to publish update event: %v\n", err)
			}
		}
	}

	return order, nil
}

// CancelOrder cancels an order and publishes OrderCancelled event
func (s *OrderService) CancelOrder(ctx context.Context, id uuid.UUID, reason string) (*models.Order, error) {
	// Get existing order
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to retrieve order: %w", err)
	}

	// Check if order can be cancelled
	if !order.CanBeCancelled() {
		return nil, fmt.Errorf("%w: current status is %s", ErrOrderCannotBeCancelled, order.Status)
	}

	// Update order status
	order.Status = models.OrderStatusCancelled
	order.UpdatedAt = time.Now().UTC()
	
	// Add cancellation reason to metadata
	if order.Metadata == nil {
		order.Metadata = make(models.Metadata)
	}
	order.Metadata["cancellation_reason"] = reason
	order.Metadata["cancelled_at"] = order.UpdatedAt

	// Save updated order
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Publish OrderCancelled event
	orderCancelledEvent := events.OrderCancelledEvent{
		OrderID:     order.ID,
		CustomerID:  order.CustomerID,
		Reason:      reason,
		CancelledAt: order.UpdatedAt,
	}

	event, err := events.NewEvent(
		events.EventTypeOrderCancelled,
		"order-service",
		orderCancelledEvent,
		order.ID.String(),
	)
	if err != nil {
		fmt.Printf("Failed to create cancellation event: %v\n", err)
	} else {
		if err := s.eventBus.PublishAsync(*event); err != nil {
			fmt.Printf("Failed to publish cancellation event: %v\n", err)
		}
	}

	return order, nil
}

// GetCustomerOrders retrieves orders for a specific customer
func (s *OrderService) GetCustomerOrders(ctx context.Context, customerID string, page, limit int) ([]*models.Order, int, error) {
	filters := map[string]interface{}{
		"customer_id": customerID,
	}
	
	return s.ListOrders(ctx, page, limit, filters)
}

// ProcessOrder processes an order (changes status from pending to processing)
func (s *OrderService) ProcessOrder(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	// Get existing order
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrOrderNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to retrieve order: %w", err)
	}

	// Check if order can be processed
	if !order.CanBeProcessed() {
		return nil, fmt.Errorf("%w: current status is %s", ErrOrderCannotBeProcessed, order.Status)
	}

	// Update order status
	order.Status = models.OrderStatusProcessing
	order.UpdatedAt = time.Now().UTC()

	// Save updated order
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	// Publish OrderUpdated event
	orderUpdatedEvent := events.OrderUpdatedEvent{
		OrderID:    order.ID,
		OldStatus:  models.OrderStatusPending,
		NewStatus:  order.Status,
		UpdatedAt:  order.UpdatedAt,
	}

	event, err := events.NewEvent(
		events.EventTypeOrderUpdated,
		"order-service",
		orderUpdatedEvent,
		order.ID.String(),
	)
	if err != nil {
		fmt.Printf("Failed to create processing event: %v\n", err)
	} else {
		if err := s.eventBus.PublishAsync(*event); err != nil {
			fmt.Printf("Failed to publish processing event: %v\n", err)
		}
	}

	return order, nil
}
