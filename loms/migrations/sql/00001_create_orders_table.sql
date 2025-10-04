-- +goose Up
CREATE TYPE order_status AS ENUM ('new', 'awaiting payment', 'failed', 'paid', 'cancelled');

CREATE TABLE orders
(
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT       NOT NULL,
    status     order_status NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status;