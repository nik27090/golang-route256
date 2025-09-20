-- +goose Up
CREATE TABLE stocks
(
    sku_id         BIGINT PRIMARY KEY,
    total_count    INTEGER NOT NULL CHECK (total_count >= 0),
    reserved_count INTEGER NOT NULL CHECK (reserved_count >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS stocks;