package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/eic-project-demo/internal/models"
	"github.com/eic-project-demo/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/go-playground/validator/v10"
)

// OrderHandler handles HTTP requests for order operations
type OrderHandler struct {
	orderService services.OrderService
	validate     *validator.Validate
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService services.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		validate:     validator.New(),
	}
}

// CreateOrder handles POST /api/v1/orders
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Invalid request body",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		errors := make([]string, 0)
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, err.Error())
		}
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Validation failed",
			Errors:    errors,
			Timestamp: time.Now().UTC(),
		})
		return
	}

	// Create order
	order, err := h.orderService.CreateOrder(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to create order",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.OrderResponse{
		Order:     order,
		Message:   "Order created successfully",
		Timestamp: time.Now().UTC(),
	})
}

// GetOrder handles GET /api/v1/orders/:id
func (h *OrderHandler) GetOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Invalid order ID",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	order, err := h.orderService.GetOrder(c.Request.Context(), id)
	if err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, models.OrderResponse{
				Message:   "Order not found",
				Errors:    []string{err.Error()},
				Timestamp: time.Now().UTC(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to retrieve order",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusOK, models.OrderResponse{
		Order:     order,
		Timestamp: time.Now().UTC(),
	})
}

// ListOrders handles GET /api/v1/orders
func (h *OrderHandler) ListOrders(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	customerID := c.Query("customer_id")
	status := c.Query("status")

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Build filters
	filters := make(map[string]interface{})
	if customerID != "" {
		filters["customer_id"] = customerID
	}
	if status != "" {
		filters["status"] = status
	}

	orders, total, err := h.orderService.ListOrders(c.Request.Context(), page, limit, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to retrieve orders",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders":    orders,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_pages": (total + limit - 1) / limit,
		},
		"timestamp": time.Now().UTC(),
	})
}

// UpdateOrder handles PUT /api/v1/orders/:id
func (h *OrderHandler) UpdateOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Invalid order ID",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	var req models.UpdateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Invalid request body",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	// Validate request
	if err := h.validate.Struct(req); err != nil {
		errors := make([]string, 0)
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, err.Error())
		}
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Validation failed",
			Errors:    errors,
			Timestamp: time.Now().UTC(),
		})
		return
	}

	order, err := h.orderService.UpdateOrder(c.Request.Context(), id, req)
	if err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, models.OrderResponse{
				Message:   "Order not found",
				Errors:    []string{err.Error()},
				Timestamp: time.Now().UTC(),
			})
			return
		}
		if err == services.ErrInvalidStatusTransition {
			c.JSON(http.StatusBadRequest, models.OrderResponse{
				Message:   "Invalid status transition",
				Errors:    []string{err.Error()},
				Timestamp: time.Now().UTC(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to update order",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusOK, models.OrderResponse{
		Order:     order,
		Message:   "Order updated successfully",
		Timestamp: time.Now().UTC(),
	})
}

// CancelOrder handles DELETE /api/v1/orders/:id
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Invalid order ID",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	// Parse cancellation reason from query parameter
	reason := c.Query("reason")

	order, err := h.orderService.CancelOrder(c.Request.Context(), id, reason)
	if err != nil {
		if err == services.ErrOrderNotFound {
			c.JSON(http.StatusNotFound, models.OrderResponse{
				Message:   "Order not found",
				Errors:    []string{err.Error()},
				Timestamp: time.Now().UTC(),
			})
			return
		}
		if err == services.ErrOrderCannotBeCancelled {
			c.JSON(http.StatusBadRequest, models.OrderResponse{
				Message:   "Order cannot be cancelled",
				Errors:    []string{err.Error()},
				Timestamp: time.Now().UTC(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to cancel order",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusOK, models.OrderResponse{
		Order:     order,
		Message:   "Order cancelled successfully",
		Timestamp: time.Now().UTC(),
	})
}

// GetCustomerOrders handles GET /api/v1/customers/:id/orders
func (h *OrderHandler) GetCustomerOrders(c *gin.Context) {
	customerID := c.Param("id")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, models.OrderResponse{
			Message:   "Customer ID is required",
			Errors:    []string{"customer_id parameter is missing"},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	orders, total, err := h.orderService.GetCustomerOrders(c.Request.Context(), customerID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.OrderResponse{
			Message:   "Failed to retrieve customer orders",
			Errors:    []string{err.Error()},
			Timestamp: time.Now().UTC(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"customer_id": customerID,
		"orders":      orders,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + limit - 1) / limit,
		},
		"timestamp": time.Now().UTC(),
	})
}
