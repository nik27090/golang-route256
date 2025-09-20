-- +goose Up
CREATE TABLE orders
(
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL,
    status     TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE orders
    ADD CONSTRAINT orders_status_chk
        CHECK (status IN ('new', 'awaiting payment', 'failed', 'paid', 'cancelled'));

-- +goose Down
DROP TABLE IF EXISTS orders;