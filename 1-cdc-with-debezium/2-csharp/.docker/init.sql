-- Source schema for the CDC demo. REPLICA IDENTITY FULL makes DELETE events
-- carry the full old row in `before`, which the consumer needs to delete by id.
CREATE TABLE IF NOT EXISTS products (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    price       NUMERIC(12, 2) NOT NULL,
    category    VARCHAR(64),
    stock       INT NOT NULL DEFAULT 0
);

ALTER TABLE products REPLICA IDENTITY FULL;

INSERT INTO products (name, description, price, category, stock) VALUES
    ('iPhone 15 Pro', 'A17 Pro chip', 27990000, 'phone', 40),
    ('MacBook Air M3', '13-inch laptop', 32990000, 'laptop', 18),
    ('AirPods Pro 2', 'USB-C noise cancelling', 5990000, 'audio', 75),
    ('iPad Air 11', 'M2 tablet', 16990000, 'tablet', 22),
    ('Apple Watch S9', 'GPS 45mm', 10990000, 'wearable', 30);
