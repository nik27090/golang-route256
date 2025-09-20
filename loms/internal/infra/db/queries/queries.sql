-- name: InsertOrder :one
INSERT INTO orders (user_id, status)
VALUES ($1, $2)
    RETURNING id, user_id, status, created_at;

-- name: InsertOrderItem :exec
INSERT INTO order_items (order_id, sku_id, count)
VALUES ($1, $2, $3);

-- name: GetOrder :many
SELECT o.id, o.user_id, o.status, oi.sku_id, oi.count
FROM orders o
         LEFT JOIN order_items oi ON oi.order_id = o.id
WHERE o.id = $1
ORDER BY oi.sku_id;

-- name: UpdateOrderStatusCAS :one
UPDATE orders
SET status = $3
WHERE id = $1 AND status = $2
    RETURNING id, user_id, status, created_at;

-- name: GetStock :one
SELECT sku_id, total_count, reserved_count
FROM stocks
WHERE sku_id = $1;

-- name: TryReserve :execrows
UPDATE stocks
SET reserved_count = reserved_count + $2
WHERE sku_id = $1
  AND (total_count - reserved_count) >= $2;

-- name: DecReserve :exec
UPDATE stocks
SET reserved_count = reserved_count - $2
WHERE sku_id = $1;

-- name: ApplyOne :exec
UPDATE stocks
SET reserved_count = reserved_count - $2,
    total_count    = total_count    - $2
WHERE sku_id = $1;

-- name: UpdateStock :exec
UPDATE stocks
SET total_count = $2, reserved_count = $3
WHERE sku_id = $1;