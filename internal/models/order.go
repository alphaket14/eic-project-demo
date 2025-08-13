package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/go-playground/validator/v10"
)

// Order represents a customer order in the system
type Order struct {
	ID          uuid.UUID   `json:"id" db:"id" validate:"required"`
	CustomerID  string      `json:"customer_id" db:"customer_id" validate:"required,min=1"`
	Status      OrderStatus `json:"status" db:"status" validate:"required,oneof=pending processing completed cancelled failed"`
	Items       []OrderItem `json:"items" db:"items" validate:"required,min=1,dive"`
	TotalAmount float64     `json:"total_amount" db:"total_amount" validate:"required,min=0"`
	Currency    string      `json:"currency" db:"currency" validate:"required,iso4217"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at" db:"updated_at"`
	Metadata    Metadata    `json:"metadata,omitempty" db:"metadata"`
}

// OrderItem represents an individual item within an order
type OrderItem struct {
	ID          uuid.UUID `json:"id" db:"id" validate:"required"`
	ProductID   string    `json:"product_id" db:"product_id" validate:"required,min=1"`
	Quantity    int       `json:"quantity" db:"quantity" validate:"required,min=1"`
	UnitPrice  float64   `json:"unit_price" db:"unit_price" validate:"required,min=0"`
	TotalPrice float64   `json:"total_price" db:"total_price" validate:"required,min=0"`
	Metadata   Metadata  `json:"metadata,omitempty" db:"metadata"`
}

// OrderStatus represents the current status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusCompleted  OrderStatus = "completed"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusFailed     OrderStatus = "failed"
)

// CreateOrderRequest represents the request to create a new order
type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id" validate:"required,min=1"`
	Items      []OrderItem `json:"items" validate:"required,min=1,dive"`
	Currency   string      `json:"currency" validate:"required,iso4217"`
	Metadata   Metadata    `json:"metadata,omitempty"`
}

// UpdateOrderRequest represents the request to update an existing order
type UpdateOrderRequest struct {
	Status   *OrderStatus `json:"status,omitempty" validate:"omitempty,oneof=pending processing completed cancelled failed"`
	Metadata Metadata     `json:"metadata,omitempty"`
}

// OrderResponse represents the response for order operations
type OrderResponse struct {
	Order     *Order       `json:"order,omitempty"`
	Message   string       `json:"message,omitempty"`
	Errors    []string     `json:"errors,omitempty"`
	Timestamp time.Time    `json:"timestamp"`
}

// Metadata represents flexible key-value pairs for additional data
type Metadata map[string]interface{}

// Validate validates the order using the validator package
func (o *Order) Validate() error {
	validate := validator.New()
	return validate.Struct(o)
}

// Validate validates the create order request
func (r *CreateOrderRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

// Validate validates the update order request
func (r *UpdateOrderRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

// CalculateTotal calculates the total amount for the order
func (o *Order) CalculateTotal() {
	var total float64
	for _, item := range o.Items {
		total += item.TotalPrice
	}
	o.TotalAmount = total
}

// IsValidStatus checks if the order status transition is valid
func (o *Order) IsValidStatus(newStatus OrderStatus) bool {
	validTransitions := map[OrderStatus][]OrderStatus{
		OrderStatusPending: {OrderStatusProcessing, OrderStatusCancelled},
		OrderStatusProcessing: {OrderStatusCompleted, OrderStatusFailed, OrderStatusCancelled},
		OrderStatusCompleted: {},
		OrderStatusCancelled: {},
		OrderStatusFailed: {OrderStatusProcessing},
	}

	allowedStatuses, exists := validTransitions[o.Status]
	if !exists {
		return false
	}

	for _, allowed := range allowedStatuses {
		if allowed == newStatus {
			return true
		}
	}
	return false
}

// CanBeCancelled checks if the order can be cancelled
func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusProcessing
}

// CanBeProcessed checks if the order can be processed
func (o *Order) CanBeProcessed() bool {
	return o.Status == OrderStatusPending
}
