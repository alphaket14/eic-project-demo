package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/eic-project-demo/internal/models"
	"github.com/eic-project-demo/pkg/database"
	"github.com/google/uuid"
)

// Common errors
var (
	ErrOrderNotFound = errors.New("order not found")
	ErrDatabaseError = errors.New("database error")
)

// OrderRepository handles database operations for orders
type OrderRepository struct {
	db *database.PostgresDB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *database.PostgresDB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create saves a new order to the database
func (r *OrderRepository) Create(ctx context.Context, order *models.Order) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: failed to begin transaction: %v", ErrDatabaseError, err)
	}
	defer tx.Rollback()

	// Insert order
	orderQuery := `
		INSERT INTO orders (id, customer_id, status, total_amount, currency, created_at, updated_at, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	
	metadataJSON, err := json.Marshal(order.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	_, err = tx.ExecContext(ctx, orderQuery,
		order.ID, order.CustomerID, order.Status, order.TotalAmount,
		order.Currency, order.CreatedAt, order.UpdatedAt, metadataJSON)
	if err != nil {
		return fmt.Errorf("%w: failed to insert order: %v", ErrDatabaseError, err)
	}

	// Insert order items
	itemQuery := `
		INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, total_price, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	for _, item := range order.Items {
		itemMetadataJSON, err := json.Marshal(item.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal item metadata: %w", err)
		}

		_, err = tx.ExecContext(ctx, itemQuery,
			item.ID, order.ID, item.ProductID, item.Quantity,
			item.UnitPrice, item.TotalPrice, itemMetadataJSON)
		if err != nil {
			return fmt.Errorf("%w: failed to insert order item: %v", ErrDatabaseError, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%w: failed to commit transaction: %v", ErrDatabaseError, err)
	}

	return nil
}

// GetByID retrieves an order by ID with all its items
func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	// Get order
	orderQuery := `
		SELECT id, customer_id, status, total_amount, currency, created_at, updated_at, metadata
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	var metadataJSON []byte

	err := r.db.QueryRowContext(ctx, orderQuery, id).Scan(
		&order.ID, &order.CustomerID, &order.Status, &order.TotalAmount,
		&order.Currency, &order.CreatedAt, &order.UpdatedAt, &metadataJSON)
	
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("%w: failed to query order: %v", ErrDatabaseError, err)
	}

	// Parse metadata
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &order.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	// Get order items
	itemsQuery := `
		SELECT id, product_id, quantity, unit_price, total_price, metadata
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, itemsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query order items: %v", ErrDatabaseError, err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var itemMetadataJSON []byte

		err := rows.Scan(&item.ID, &item.ProductID, &item.Quantity,
			&item.UnitPrice, &item.TotalPrice, &itemMetadataJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}

		// Parse item metadata
		if len(itemMetadataJSON) > 0 {
			if err := json.Unmarshal(itemMetadataJSON, &item.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal item metadata: %w", err)
			}
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate order items: %w", err)
	}

	order.Items = items
	return &order, nil
}

// List retrieves a paginated list of orders with optional filters
func (r *OrderRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]*models.Order, error) {
	// Build query with filters
	query := `
		SELECT id, customer_id, status, total_amount, currency, created_at, updated_at, metadata
		FROM orders
	`
	
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Add filters
	for key, value := range filters {
		if value != "" && value != nil {
			conditions = append(conditions, fmt.Sprintf("%s = $%d", key, argIndex))
			args = append(args, value)
			argIndex++
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY created_at DESC LIMIT $%d OFFSET $%d"
	args = append(args, limit, offset)
	query = fmt.Sprintf(query, argIndex, argIndex+1)

	// Execute query
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to query orders: %v", ErrDatabaseError, err)
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order
		var metadataJSON []byte

		err := rows.Scan(&order.ID, &order.CustomerID, &order.Status, &order.TotalAmount,
			&order.Currency, &order.CreatedAt, &order.UpdatedAt, &metadataJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Parse metadata
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &order.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		// Get items for this order (simplified - in production you might want to batch this)
		items, err := r.getOrderItems(ctx, order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get items for order %s: %w", order.ID, err)
		}
		order.Items = items

		orders = append(orders, &order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate orders: %w", err)
	}

	return orders, nil
}

// Update updates an existing order
func (r *OrderRepository) Update(ctx context.Context, order *models.Order) error {
	query := `
		UPDATE orders
		SET status = $1, total_amount = $2, updated_at = $3, metadata = $4
		WHERE id = $5
	`

	metadataJSON, err := json.Marshal(order.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	result, err := r.db.ExecContext(ctx, query,
		order.Status, order.TotalAmount, order.UpdatedAt, metadataJSON, order.ID)
	if err != nil {
		return fmt.Errorf("%w: failed to update order: %v", ErrDatabaseError, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrOrderNotFound
	}

	return nil
}

// Delete removes an order and its items
func (r *OrderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: failed to begin transaction: %v", ErrDatabaseError, err)
	}
	defer tx.Rollback()

	// Delete order items first
	_, err = tx.ExecContext(ctx, "DELETE FROM order_items WHERE order_id = $1", id)
	if err != nil {
		return fmt.Errorf("%w: failed to delete order items: %v", ErrDatabaseError, err)
	}

	// Delete order
	result, err := tx.ExecContext(ctx, "DELETE FROM orders WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("%w: failed to delete order: %v", ErrDatabaseError, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrOrderNotFound
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("%w: failed to commit transaction: %v", ErrDatabaseError, err)
	}

	return nil
}

// Count returns the total number of orders matching the filters
func (r *OrderRepository) Count(ctx context.Context, filters map[string]interface{}) (int, error) {
	query := "SELECT COUNT(*) FROM orders"
	
	var conditions []string
	var args []interface{}
	argIndex := 1

	// Add filters
	for key, value := range filters {
		if value != "" && value != nil {
			conditions = append(conditions, fmt.Sprintf("%s = $%d", key, argIndex))
			args = append(args, value)
			argIndex++
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	var count int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%w: failed to count orders: %v", ErrDatabaseError, err)
	}

	return count, nil
}

// getOrderItems retrieves items for a specific order
func (r *OrderRepository) getOrderItems(ctx context.Context, orderID uuid.UUID) ([]models.OrderItem, error) {
	query := `
		SELECT id, product_id, quantity, unit_price, total_price, metadata
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %w", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var itemMetadataJSON []byte

		err := rows.Scan(&item.ID, &item.ProductID, &item.Quantity,
			&item.UnitPrice, &item.TotalPrice, &itemMetadataJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}

		// Parse item metadata
		if len(itemMetadataJSON) > 0 {
			if err := json.Unmarshal(itemMetadataJSON, &item.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal item metadata: %w", err)
			}
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate order items: %w", err)
	}

	return items, nil
}

// GetByStatus retrieves orders by status
func (r *OrderRepository) GetByStatus(ctx context.Context, status models.OrderStatus) ([]*models.Order, error) {
	filters := map[string]interface{}{
		"status": status,
	}
	return r.List(ctx, 0, 1000, filters) // Large limit to get all orders with this status
}

// GetByCustomerID retrieves orders for a specific customer
func (r *OrderRepository) GetByCustomerID(ctx context.Context, customerID string) ([]*models.Order, error) {
	filters := map[string]interface{}{
		"customer_id": customerID,
	}
	return r.List(ctx, 0, 1000, filters) // Large limit to get all customer orders
}

// UpdateStatus updates only the status of an order
func (r *OrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.OrderStatus) error {
	query := `
		UPDATE orders
		SET status = $1, updated_at = $2
		WHERE id = $3
	`

	result, err := r.db.ExecContext(ctx, query, status, time.Now().UTC(), id)
	if err != nil {
		return fmt.Errorf("%w: failed to update order status: %v", ErrDatabaseError, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrOrderNotFound
	}

	return nil
}
