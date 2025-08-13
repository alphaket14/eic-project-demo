-- EIC Project Demo - Database Initialization Script
-- This script creates the necessary tables and indexes for the order processing system

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Create orders table
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    customer_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL CHECK (status IN ('pending', 'processing', 'completed', 'cancelled', 'failed')),
    total_amount DECIMAL(10,2) NOT NULL CHECK (total_amount >= 0),
    currency VARCHAR(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}',
    
    -- Add constraints
    CONSTRAINT orders_customer_id_not_empty CHECK (customer_id != ''),
    CONSTRAINT orders_currency_valid CHECK (currency IN ('USD', 'EUR', 'GBP', 'CAD', 'AUD', 'JPY', 'CHF', 'CNY'))
);

-- Create order_items table
CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id VARCHAR(255) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    unit_price DECIMAL(10,2) NOT NULL CHECK (unit_price >= 0),
    total_price DECIMAL(10,2) NOT NULL CHECK (total_price >= 0),
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Add constraints
    CONSTRAINT order_items_product_id_not_empty CHECK (product_id != ''),
    CONSTRAINT order_items_total_price_correct CHECK (total_price = (quantity * unit_price))
);

-- Create inventory table
CREATE TABLE IF NOT EXISTS inventory (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    product_id VARCHAR(255) NOT NULL UNIQUE,
    product_name VARCHAR(500) NOT NULL,
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    reserved_quantity INTEGER NOT NULL DEFAULT 0 CHECK (reserved_quantity >= 0),
    unit_price DECIMAL(10,2) NOT NULL CHECK (unit_price >= 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'USD' CHECK (currency ~ '^[A-Z]{3}$'),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}',
    
    -- Add constraints
    CONSTRAINT inventory_product_id_not_empty CHECK (product_id != ''),
    CONSTRAINT inventory_product_name_not_empty CHECK (product_name != ''),
    CONSTRAINT inventory_available_quantity CHECK (quantity >= reserved_quantity)
);

-- Create payments table
CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    customer_id VARCHAR(255) NOT NULL,
    amount DECIMAL(10,2) NOT NULL CHECK (amount > 0),
    currency VARCHAR(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$'),
    payment_method VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'refunded')),
    transaction_id VARCHAR(255),
    gateway_response JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}',
    
    -- Add constraints
    CONSTRAINT payments_customer_id_not_empty CHECK (customer_id != ''),
    CONSTRAINT payments_payment_method_not_empty CHECK (payment_method != ''),
    CONSTRAINT payments_transaction_id_unique UNIQUE (transaction_id)
);

-- Create notifications table
CREATE TABLE IF NOT EXISTS notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    customer_id VARCHAR(255) NOT NULL,
    notification_type VARCHAR(100) NOT NULL CHECK (notification_type IN ('email', 'sms', 'push', 'webhook')),
    channel VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'delivered')),
    subject VARCHAR(500),
    content TEXT,
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0 CHECK (retry_count >= 0),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}',
    
    -- Add constraints
    CONSTRAINT notifications_customer_id_not_empty CHECK (customer_id != ''),
    CONSTRAINT notifications_channel_not_empty CHECK (channel != '')
);

-- Create audit_log table for tracking changes
CREATE TABLE IF NOT EXISTS audit_log (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    table_name VARCHAR(100) NOT NULL,
    record_id UUID NOT NULL,
    action VARCHAR(50) NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    old_values JSONB,
    new_values JSONB,
    changed_by VARCHAR(255),
    changed_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    ip_address INET,
    user_agent TEXT,
    metadata JSONB DEFAULT '{}'
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_updated_at ON orders(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_customer_status ON orders(customer_id, status);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_product_id ON order_items(product_id);
CREATE INDEX IF NOT EXISTS idx_order_items_created_at ON order_items(created_at);

CREATE INDEX IF NOT EXISTS idx_inventory_product_id ON inventory(product_id);
CREATE INDEX IF NOT EXISTS idx_inventory_quantity ON inventory(quantity);
CREATE INDEX IF NOT EXISTS idx_inventory_updated_at ON inventory(updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_customer_id ON payments(customer_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payments(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notifications_order_id ON notifications(order_id);
CREATE INDEX IF NOT EXISTS idx_notifications_customer_id ON notifications(customer_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications(notification_type);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_audit_log_table_record ON audit_log(table_name, record_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_action ON audit_log(action);
CREATE INDEX IF NOT EXISTS idx_audit_log_changed_at ON audit_log(changed_at DESC);

-- Create GIN indexes for JSONB fields
CREATE INDEX IF NOT EXISTS idx_orders_metadata_gin ON orders USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_order_items_metadata_gin ON order_items USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_inventory_metadata_gin ON inventory USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_payments_metadata_gin ON payments USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_notifications_metadata_gin ON notifications USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_audit_log_metadata_gin ON audit_log USING GIN (metadata);

-- Create full-text search indexes
CREATE INDEX IF NOT EXISTS idx_inventory_product_name_fts ON inventory USING GIN (to_tsvector('english', product_name));
CREATE INDEX IF NOT EXISTS idx_notifications_content_fts ON notifications USING GIN (to_tsvector('english', content));

-- Create functions for automatic timestamp updates
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for automatic timestamp updates
CREATE TRIGGER update_orders_updated_at BEFORE UPDATE ON orders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_inventory_updated_at BEFORE UPDATE ON inventory
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_payments_updated_at BEFORE UPDATE ON payments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_notifications_updated_at BEFORE UPDATE ON notifications
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create function for audit logging
CREATE OR REPLACE FUNCTION audit_trigger_function()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO audit_log (table_name, record_id, action, new_values, changed_by)
        VALUES (TG_TABLE_NAME, NEW.id, 'INSERT', to_jsonb(NEW), current_user);
        RETURN NEW;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_log (table_name, record_id, action, old_values, new_values, changed_by)
        VALUES (TG_TABLE_NAME, NEW.id, 'UPDATE', to_jsonb(OLD), to_jsonb(NEW), current_user);
        RETURN NEW;
    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO audit_log (table_name, record_id, action, old_values, changed_by)
        VALUES (TG_TABLE_NAME, OLD.id, 'DELETE', to_jsonb(OLD), current_user);
        RETURN OLD;
    END IF;
    RETURN NULL;
END;
$$ language 'plpgsql';

-- Create audit triggers for all tables
CREATE TRIGGER audit_orders_trigger AFTER INSERT OR UPDATE OR DELETE ON orders
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_order_items_trigger AFTER INSERT OR UPDATE OR DELETE ON order_items
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_inventory_trigger AFTER INSERT OR UPDATE OR DELETE ON inventory
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_payments_trigger AFTER INSERT OR UPDATE OR DELETE ON payments
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

CREATE TRIGGER audit_notifications_trigger AFTER INSERT OR UPDATE OR DELETE ON notifications
    FOR EACH ROW EXECUTE FUNCTION audit_trigger_function();

-- Create views for common queries
CREATE OR REPLACE VIEW order_summary AS
SELECT 
    o.id,
    o.customer_id,
    o.status,
    o.total_amount,
    o.currency,
    o.created_at,
    o.updated_at,
    COUNT(oi.id) as item_count,
    SUM(oi.quantity) as total_quantity
FROM orders o
LEFT JOIN order_items oi ON o.id = oi.order_id
GROUP BY o.id, o.customer_id, o.status, o.total_amount, o.currency, o.created_at, o.updated_at;

CREATE OR REPLACE VIEW inventory_status AS
SELECT 
    product_id,
    product_name,
    quantity,
    reserved_quantity,
    (quantity - reserved_quantity) as available_quantity,
    unit_price,
    currency,
    updated_at
FROM inventory
WHERE quantity > 0;

-- Insert sample data for development
INSERT INTO inventory (product_id, product_name, quantity, unit_price, currency) VALUES
('prod-001', 'Laptop Computer', 50, 999.99, 'USD'),
('prod-002', 'Wireless Mouse', 100, 29.99, 'USD'),
('prod-003', 'USB Keyboard', 75, 49.99, 'USD'),
('prod-004', 'Monitor 24"', 30, 199.99, 'USD'),
('prod-005', 'Webcam HD', 60, 79.99, 'USD')
ON CONFLICT (product_id) DO NOTHING;

-- Create indexes for better query performance on common filters
CREATE INDEX IF NOT EXISTS idx_orders_customer_created ON orders(customer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status_created ON orders(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payments_order_status ON payments(order_id, status);
CREATE INDEX IF NOT EXISTS idx_notifications_order_status ON notifications(order_id, status);

-- Grant permissions (adjust as needed for your setup)
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO eic_user;
-- GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO eic_user;
-- GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO eic_user;

-- Create a function to get order statistics
CREATE OR REPLACE FUNCTION get_order_statistics(
    p_customer_id VARCHAR DEFAULT NULL,
    p_start_date TIMESTAMP WITH TIME ZONE DEFAULT NULL,
    p_end_date TIMESTAMP WITH TIME ZONE DEFAULT NULL
)
RETURNS TABLE (
    total_orders BIGINT,
    total_amount DECIMAL(10,2),
    pending_orders BIGINT,
    processing_orders BIGINT,
    completed_orders BIGINT,
    cancelled_orders BIGINT,
    failed_orders BIGINT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        COUNT(*) as total_orders,
        COALESCE(SUM(total_amount), 0) as total_amount,
        COUNT(*) FILTER (WHERE status = 'pending') as pending_orders,
        COUNT(*) FILTER (WHERE status = 'processing') as processing_orders,
        COUNT(*) FILTER (WHERE status = 'completed') as completed_orders,
        COUNT(*) FILTER (WHERE status = 'cancelled') as cancelled_orders,
        COUNT(*) FILTER (WHERE status = 'failed') as failed_orders
    FROM orders
    WHERE (p_customer_id IS NULL OR customer_id = p_customer_id)
      AND (p_start_date IS NULL OR created_at >= p_start_date)
      AND (p_end_date IS NULL OR created_at <= p_end_date);
END;
$$ LANGUAGE plpgsql;

-- Create a function to get low stock alerts
CREATE OR REPLACE FUNCTION get_low_stock_alerts(p_threshold INTEGER DEFAULT 10)
RETURNS TABLE (
    product_id VARCHAR(255),
    product_name VARCHAR(500),
    current_quantity INTEGER,
    threshold INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        i.product_id,
        i.product_name,
        i.quantity,
        p_threshold as threshold
    FROM inventory i
    WHERE i.quantity <= p_threshold
    ORDER BY i.quantity ASC;
END;
$$ LANGUAGE plpgsql;

-- Insert some sample orders for testing (optional)
-- Uncomment the following lines if you want sample data for development

/*
INSERT INTO orders (id, customer_id, status, total_amount, currency, metadata) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'customer-001', 'pending', 1049.98, 'USD', '{"source": "web", "campaign": "summer-sale"}'),
('550e8400-e29b-41d4-a716-446655440002', 'customer-002', 'processing', 129.98, 'USD', '{"source": "mobile-app", "campaign": "referral"}');

INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, total_price) VALUES
('660e8400-e29b-41d4-a716-446655440001', '550e8400-e29b-41d4-a716-446655440001', 'prod-001', 1, 999.99, 999.99),
('660e8400-e29b-41d4-a716-446655440002', '550e8400-e29b-41d4-a716-446655440001', 'prod-002', 1, 29.99, 29.99),
('660e8400-e29b-41d4-a716-446655440003', '550e8400-e29b-41d4-a716-446655440002', 'prod-003', 1, 49.99, 49.99),
('660e8400-e29b-41d4-a716-446655440004', '550e8400-e29b-41d4-a716-446655440002', 'prod-004', 1, 79.99, 79.99);
*/

-- Create a function to clean up old audit logs
CREATE OR REPLACE FUNCTION cleanup_old_audit_logs(p_days_to_keep INTEGER DEFAULT 90)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM audit_log 
    WHERE changed_at < NOW() - INTERVAL '1 day' * p_days_to_keep;
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create a function to get order timeline
CREATE OR REPLACE FUNCTION get_order_timeline(p_order_id UUID)
RETURNS TABLE (
    event_type VARCHAR(100),
    event_time TIMESTAMP WITH TIME ZONE,
    details JSONB
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        'order_created'::VARCHAR(100) as event_type,
        o.created_at as event_time,
        jsonb_build_object('status', o.status, 'total_amount', o.total_amount) as details
    FROM orders o
    WHERE o.id = p_order_id
    
    UNION ALL
    
    SELECT 
        'payment_' || p.status::VARCHAR(100) as event_type,
        p.created_at as event_time,
        jsonb_build_object('amount', p.amount, 'payment_method', p.payment_method) as details
    FROM payments p
    WHERE p.order_id = p_order_id
    
    UNION ALL
    
    SELECT 
        'notification_' || n.status::VARCHAR(100) as event_type,
        n.created_at as event_time,
        jsonb_build_object('type', n.notification_type, 'channel', n.channel) as details
    FROM notifications n
    WHERE n.order_id = p_order_id
    
    ORDER BY event_time;
END;
$$ LANGUAGE plpgsql;

-- Create indexes for the new functions
CREATE INDEX IF NOT EXISTS idx_audit_log_changed_at_old ON audit_log(changed_at) WHERE changed_at < NOW() - INTERVAL '90 days';

-- Add comments to tables and columns for documentation
COMMENT ON TABLE orders IS 'Stores customer orders with their current status and metadata';
COMMENT ON TABLE order_items IS 'Stores individual items within each order';
COMMENT ON TABLE inventory IS 'Stores product inventory levels and pricing';
COMMENT ON TABLE payments IS 'Stores payment information and transaction details';
COMMENT ON TABLE notifications IS 'Stores notification delivery status and history';
COMMENT ON TABLE audit_log IS 'Stores audit trail for all data changes';

COMMENT ON COLUMN orders.status IS 'Current status of the order: pending, processing, completed, cancelled, or failed';
COMMENT ON COLUMN orders.metadata IS 'Flexible JSON storage for additional order information';
COMMENT ON COLUMN inventory.reserved_quantity IS 'Quantity reserved for pending orders';
COMMENT ON COLUMN payments.gateway_response IS 'Raw response from payment gateway for debugging';
COMMENT ON COLUMN notifications.retry_count IS 'Number of retry attempts for failed notifications';
