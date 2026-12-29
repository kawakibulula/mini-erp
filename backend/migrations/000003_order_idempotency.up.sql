BEGIN;

ALTER TABLE sales_orders
    ADD COLUMN IF NOT EXISTS idempotency_key TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS sales_orders_idempotency_key_idx
    ON sales_orders (idempotency_key)
    WHERE idempotency_key IS NOT NULL;

COMMIT;
