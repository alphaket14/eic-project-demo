package unit

import (
	"testing"
	"time"

	"github.com/eic-project-demo/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrder_Validate(t *testing.T) {
	tests := []struct {
		name    string
		order   *models.Order
		wantErr bool
	}{
		{
			name: "valid order",
			order: &models.Order{
				ID:          uuid.New(),
				CustomerID:  "customer-123",
				Status:      models.OrderStatusPending,
				Items: []models.OrderItem{
					{
						ID:         uuid.New(),
						ProductID:  "prod-123",
						Quantity:   2,
						UnitPrice:  10.0,
						TotalPrice: 20.0,
					},
				},
				TotalAmount: 20.0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: false,
		},
		{
			name: "invalid order - missing ID",
			order: &models.Order{
				ID:          uuid.Nil,
				CustomerID:  "customer-123",
				Status:      models.OrderStatusPending,
				Items:       []models.OrderItem{},
				TotalAmount: 0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "invalid order - empty customer ID",
			order: &models.Order{
				ID:          uuid.New(),
				CustomerID:  "",
				Status:      models.OrderStatusPending,
				Items:       []models.OrderItem{},
				TotalAmount: 0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "invalid order - invalid status",
			order: &models.Order{
				ID:          uuid.New(),
				CustomerID:  "customer-123",
				Status:      "invalid-status",
				Items:       []models.OrderItem{},
				TotalAmount: 0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "invalid order - empty items",
			order: &models.Order{
				ID:          uuid.New(),
				CustomerID:  "customer-123",
				Status:      models.OrderStatusPending,
				Items:       []models.OrderItem{},
				TotalAmount: 0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: true,
		},
		{
			name: "invalid order - negative total amount",
			order: &models.Order{
				ID:          uuid.New(),
				CustomerID:  "customer-123",
				Status:      models.OrderStatusPending,
				Items: []models.OrderItem{
					{
						ID:         uuid.New(),
						ProductID:  "prod-123",
						Quantity:   1,
						UnitPrice:  10.0,
						TotalPrice: 10.0,
					},
				},
				TotalAmount: -10.0,
				Currency:    "USD",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOrder_CalculateTotal(t *testing.T) {
	order := &models.Order{
		ID:         uuid.New(),
		CustomerID: "customer-123",
		Status:     models.OrderStatusPending,
		Items: []models.OrderItem{
			{
				ID:         uuid.New(),
				ProductID:  "prod-1",
				Quantity:   2,
				UnitPrice:  10.0,
				TotalPrice: 20.0,
			},
			{
				ID:         uuid.New(),
				ProductID:  "prod-2",
				Quantity:   1,
				UnitPrice:  15.0,
				TotalPrice: 15.0,
			},
		},
		Currency:  "USD",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	order.CalculateTotal()
	assert.Equal(t, 35.0, order.TotalAmount)
}

func TestOrder_IsValidStatus(t *testing.T) {
	order := &models.Order{
		ID:         uuid.New(),
		CustomerID: "customer-123",
		Status:     models.OrderStatusPending,
		Items:      []models.OrderItem{},
		Currency:   "USD",
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	tests := []struct {
		name      string
		newStatus models.OrderStatus
		want      bool
	}{
		{"pending to processing", models.OrderStatusProcessing, true},
		{"pending to cancelled", models.OrderStatusCancelled, true},
		{"pending to completed", false, false},
		{"pending to failed", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := order.IsValidStatus(tt.newStatus)
			assert.Equal(t, tt.want, result)
		})
	}
}

func TestOrder_CanBeCancelled(t *testing.T) {
	tests := []struct {
		name     string
		status   models.OrderStatus
		expected bool
	}{
		{"pending can be cancelled", models.OrderStatusPending, true},
		{"processing can be cancelled", models.OrderStatusProcessing, true},
		{"completed cannot be cancelled", models.OrderStatusCompleted, false},
		{"cancelled cannot be cancelled", models.OrderStatusCancelled, false},
		{"failed cannot be cancelled", models.OrderStatusFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &models.Order{
				ID:         uuid.New(),
				CustomerID: "customer-123",
				Status:     tt.status,
				Items:      []models.OrderItem{},
				Currency:   "USD",
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}
			result := order.CanBeCancelled()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestOrder_CanBeProcessed(t *testing.T) {
	tests := []struct {
		name     string
		status   models.OrderStatus
		expected bool
	}{
		{"pending can be processed", models.OrderStatusPending, true},
		{"processing cannot be processed", models.OrderStatusProcessing, false},
		{"completed cannot be processed", models.OrderStatusCompleted, false},
		{"cancelled cannot be processed", models.OrderStatusCancelled, false},
		{"failed cannot be processed", models.OrderStatusFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := &models.Order{
				ID:         uuid.New(),
				CustomerID: "customer-123",
				Status:     tt.status,
				Items:      []models.OrderItem{},
				Currency:   "USD",
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}
			result := order.CanBeProcessed()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCreateOrderRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		request models.CreateOrderRequest
		wantErr bool
	}{
		{
			name: "valid request",
			request: models.CreateOrderRequest{
				CustomerID: "customer-123",
				Items: []models.OrderItem{
					{
						ID:         uuid.New(),
						ProductID:  "prod-123",
						Quantity:   1,
						UnitPrice:  10.0,
						TotalPrice: 10.0,
					},
				},
				Currency: "USD",
			},
			wantErr: false,
		},
		{
			name: "invalid request - empty customer ID",
			request: models.CreateOrderRequest{
				CustomerID: "",
				Items:      []models.OrderItem{},
				Currency:   "USD",
			},
			wantErr: true,
		},
		{
			name: "invalid request - empty items",
			request: models.CreateOrderRequest{
				CustomerID: "customer-123",
				Items:      []models.OrderItem{},
				Currency:   "USD",
			},
			wantErr: true,
		},
		{
			name: "invalid request - invalid currency",
			request: models.CreateOrderRequest{
				CustomerID: "customer-123",
				Items: []models.OrderItem{
					{
						ID:         uuid.New(),
						ProductID:  "prod-123",
						Quantity:   1,
						UnitPrice:  10.0,
						TotalPrice: 10.0,
					},
				},
				Currency: "INVALID",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestUpdateOrderRequest_Validate(t *testing.T) {
	validStatus := models.OrderStatusCompleted
	invalidStatus := models.OrderStatus("invalid")

	tests := []struct {
		name    string
		request models.UpdateOrderRequest
		wantErr bool
	}{
		{
			name: "valid request with status",
			request: models.UpdateOrderRequest{
				Status: &validStatus,
			},
			wantErr: false,
		},
		{
			name: "valid request with metadata only",
			request: models.UpdateOrderRequest{
				Metadata: models.Metadata{"key": "value"},
			},
			wantErr: false,
		},
		{
			name: "invalid request - invalid status",
			request: models.UpdateOrderRequest{
				Status: &invalidStatus,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOrderItem_Validation(t *testing.T) {
	validItem := models.OrderItem{
		ID:         uuid.New(),
		ProductID:  "prod-123",
		Quantity:   1,
		UnitPrice:  10.0,
		TotalPrice: 10.0,
	}

	t.Run("valid item", func(t *testing.T) {
		order := &models.Order{
			ID:         uuid.New(),
			CustomerID: "customer-123",
			Status:     models.OrderStatusPending,
			Items:      []models.OrderItem{validItem},
			TotalAmount: 10.0,
			Currency:    "USD",
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		err := order.Validate()
		assert.NoError(t, err)
	})

	t.Run("invalid item - empty product ID", func(t *testing.T) {
		invalidItem := validItem
		invalidItem.ProductID = ""
		order := &models.Order{
			ID:         uuid.New(),
			CustomerID: "customer-123",
			Status:     models.OrderStatusPending,
			Items:      []models.OrderItem{invalidItem},
			TotalAmount: 10.0,
			Currency:    "USD",
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		err := order.Validate()
		assert.Error(t, err)
	})

	t.Run("invalid item - zero quantity", func(t *testing.T) {
		invalidItem := validItem
		invalidItem.Quantity = 0
		order := &models.Order{
			ID:         uuid.New(),
			CustomerID: "customer-123",
			Status:     models.OrderStatusPending,
			Items:      []models.OrderItem{invalidItem},
			TotalAmount: 10.0,
			Currency:    "USD",
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		err := order.Validate()
		assert.Error(t, err)
	})

	t.Run("invalid item - negative unit price", func(t *testing.T) {
		invalidItem := validItem
		invalidItem.UnitPrice = -10.0
		order := &models.Order{
			ID:         uuid.New(),
			CustomerID: "customer-123",
			Status:     models.OrderStatusPending,
			Items:      []models.OrderItem{invalidItem},
			TotalAmount: 10.0,
			Currency:    "USD",
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		err := order.Validate()
		assert.Error(t, err)
	})
}

func TestMetadata_Operations(t *testing.T) {
	metadata := make(models.Metadata)
	
	t.Run("add metadata", func(t *testing.T) {
		metadata["key1"] = "value1"
		metadata["key2"] = 42
		metadata["key3"] = true
		
		assert.Equal(t, "value1", metadata["key1"])
		assert.Equal(t, 42, metadata["key2"])
		assert.Equal(t, true, metadata["key3"])
	})
	
	t.Run("metadata in order", func(t *testing.T) {
		order := &models.Order{
			ID:         uuid.New(),
			CustomerID: "customer-123",
			Status:     models.OrderStatusPending,
			Items:      []models.OrderItem{},
			TotalAmount: 0,
			Currency:    "USD",
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Metadata:   metadata,
		}
		
		err := order.Validate()
		assert.NoError(t, err)
		assert.Equal(t, metadata, order.Metadata)
	})
}
