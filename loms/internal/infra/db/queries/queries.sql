-- name: InsertOrder :one
INSERT INTO orders (user_id, status)
VALUES ($1, @status::order_status) RETURNING id, user_id, status, created_at;

-- name: InsertOrderItem :exec
INSERT INTO order_items (order_id, sku_id, count)
VALUES ($1, $2, $3);

-- name: GetOrder :many
SELECT o.id,
       o.user_id,
       o.status::text AS status, oi.sku_id,
       oi.count
FROM orders o
         LEFT JOIN order_items oi ON oi.order_id = o.id
WHERE o.id = $1
ORDER BY oi.sku_id;

-- name: GetOrderForUpdate :many
SELECT o.id, o.user_id, o.status::text as status, oi.sku_id, oi.count
FROM orders o
         LEFT JOIN order_items oi ON oi.order_id = o.id
WHERE o.id = $1
ORDER BY oi.sku_id
    FOR UPDATE OF o;

-- name: UpdateOrderStatusCAS :one
UPDATE orders
SET status = @new_status::order_status -- @old_status
WHERE id = @id
  AND status = @old_status::order_status
    RETURNING id
    , user_id
    , status
    , created_at;

-- name: GetStock :one
SELECT sku_id, total_count, reserved_count
FROM stocks
WHERE sku_id = $1;

-- name: GetStocksForUpdate :many
SELECT sku_id, total_count, reserved_count
FROM stocks
WHERE sku_id = ANY($1::bigint[])
    FOR UPDATE;

-- name: TryReserve :execrows
UPDATE stocks
SET reserved_count = reserved_count + $2
WHERE sku_id = $1
  AND (total_count - reserved_count) >= $2;

-- name: IncReserve :exec
UPDATE stocks s
SET reserved_count = s.reserved_count + i.need
    FROM (
  SELECT unnest(sqlc.arg(sku_ids)::bigint[]) AS sku_id,
         unnest(sqlc.arg(needs)::int[])      AS need
) AS i
WHERE s.sku_id = i.sku_id;

-- name: DecReserve :exec
UPDATE stocks s
SET reserved_count = s.reserved_count - q.need FROM (
    SELECT unnest(sqlc.arg(sku_id)::bigint[]) AS sku_id,
           unnest(sqlc.arg(needs)::int[])    AS need
) AS q
WHERE s.sku_id = q.sku_id;

-- name: Apply :exec
UPDATE stocks s
SET reserved_count = s.reserved_count - q.need,
    total_count    = s.total_count - q.need FROM (
    SELECT unnest(sqlc.arg(sku_id)::bigint[]) AS sku_id,
           unnest(sqlc.arg(needs)::int[])    AS need
) AS q
WHERE s.sku_id = q.sku_id;

-- name: UpdateStock :exec
UPDATE stocks
SET total_count    = $2,
    reserved_count = $3
WHERE sku_id = $1;