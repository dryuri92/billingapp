-- name: InsertBilling :one
INSERT INTO billing (account_name, currency, activity_id) VALUES ($1, $2, $3) RETURNING billing_id;

-- name: InsertBillingItem :one
INSERT INTO billing_item (billing_id, item_name, currency, value, currency_rate) SELECT $1, $2, $3, $4, $5 FROM billing WHERE billing_id = $1 AND is_open = true RETURNING item_id;

-- name: ListBillItems :many
SELECT * FROM billing_item WHERE billing_id = $1 ORDER BY billing_item.add_datetime;

-- name: ListAllBils :many
SELECT * FROM billing WHERE is_open = $1;

-- name: ListRangeOpenBils :many
SELECT * FROM billing WHERE is_open = true AND created_at BETWEEN $1 AND $2;

-- name: ChargeBilling :exec
UPDATE billing
SET     is_total_amount_charged = true,
    total_amount = (SELECT COALESCE(SUM(a.value),0) FROM billing_item a WHERE a.billing_id = $1),
    updated_at = NOW()
WHERE billing_id = $1
RETURNING *;

-- name: CloseBilling :exec
UPDATE billing
SET is_open = false,
    close_datetime = NOW(),
    is_total_amount_charged=true,
    updated_at = NOW()
WHERE billing_id = $1;



