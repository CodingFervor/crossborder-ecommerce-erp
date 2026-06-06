-- Cross-border E-commerce ERP Schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE sellers (id BIGSERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL, email VARCHAR(255) NOT NULL UNIQUE, password_hash VARCHAR(255) NOT NULL, default_currency VARCHAR(3) DEFAULT 'USD', status SMALLINT DEFAULT 1, created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE platforms (id BIGSERIAL PRIMARY KEY, seller_id BIGINT REFERENCES sellers(id), type VARCHAR(20) NOT NULL, name VARCHAR(100), auth_token TEXT, store_id VARCHAR(100), status SMALLINT DEFAULT 1);
CREATE TABLE products (id BIGSERIAL PRIMARY KEY, seller_id BIGINT REFERENCES sellers(id), sku VARCHAR(64) NOT NULL, title VARCHAR(256), category VARCHAR(100), cost_price DECIMAL(12,2), weight DECIMAL(8,3), image_url VARCHAR(512), status SMALLINT DEFAULT 1, created_at TIMESTAMPTZ DEFAULT NOW());
CREATE UNIQUE INDEX uk_product_sku ON products(seller_id, sku);
CREATE TABLE warehouses (id BIGSERIAL PRIMARY KEY, seller_id BIGINT REFERENCES sellers(id), name VARCHAR(100), location VARCHAR(256), country VARCHAR(3));
CREATE TABLE inventory (id BIGSERIAL PRIMARY KEY, warehouse_id BIGINT REFERENCES warehouses(id), product_id BIGINT REFERENCES products(id), available_qty INT DEFAULT 0, locked_qty INT DEFAULT 0, UNIQUE(warehouse_id, product_id));
CREATE TABLE orders (id BIGSERIAL PRIMARY KEY, seller_id BIGINT, platform_id BIGINT, platform_order_no VARCHAR(128), buyer_name VARCHAR(128), country VARCHAR(3), currency VARCHAR(3), amount DECIMAL(12,2), shipping_fee DECIMAL(12,2), platform_fee DECIMAL(12,2), status VARCHAR(20) DEFAULT 'pending', tracking_no VARCHAR(128), logistics_co VARCHAR(64), ordered_at TIMESTAMPTZ, synced_at TIMESTAMPTZ DEFAULT NOW());
CREATE INDEX idx_orders_seller ON orders(seller_id);
CREATE TABLE order_items (id BIGSERIAL PRIMARY KEY, order_id BIGINT REFERENCES orders(id), product_id BIGINT, sku VARCHAR(64), title VARCHAR(256), quantity INT, unit_price DECIMAL(12,2));
CREATE TABLE suppliers (id BIGSERIAL PRIMARY KEY, seller_id BIGINT REFERENCES sellers(id), name VARCHAR(100), contact VARCHAR(100), phone VARCHAR(30), country VARCHAR(3));
CREATE TABLE purchase_orders (id BIGSERIAL PRIMARY KEY, seller_id BIGINT, supplier_id BIGINT, total_cost DECIMAL(12,2), currency VARCHAR(3), status VARCHAR(20) DEFAULT 'draft', created_at TIMESTAMPTZ DEFAULT NOW());
CREATE TABLE profit_records (id BIGSERIAL PRIMARY KEY, seller_id BIGINT, order_id BIGINT, revenue DECIMAL(12,2), cost DECIMAL(12,2), shipping_cost DECIMAL(12,2), platform_fee DECIMAL(12,2), exchange_rate DECIMAL(10,6), profit DECIMAL(12,2), margin DECIMAL(5,2), currency VARCHAR(3));
CREATE TABLE exchange_rates (id BIGSERIAL PRIMARY KEY, from_curr VARCHAR(3), to_curr VARCHAR(3), rate DECIMAL(10,6) NOT NULL, date DATE NOT NULL, updated_at TIMESTAMPTZ DEFAULT NOW(), UNIQUE(from_curr, to_curr, date));
INSERT INTO sellers (name, email, password_hash) VALUES ('Demo Seller', 'seller@example.com', '$2a$10$placeholder');
