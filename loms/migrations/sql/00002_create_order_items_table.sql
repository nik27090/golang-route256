-- +goose Up
CREATE TABLE order_items
(
    id       BIGSERIAL PRIMARY KEY,
    order_id BIGINT  NOT NULL,
    sku_id   BIGINT  NOT NULL,
    count    INTEGER NOT NULL CHECK (count > 0)
);
CREATE INDEX idx_order_items_order_id ON order_items (order_id);

-- +goose Down
DROP TABLE IF EXISTS order_items;