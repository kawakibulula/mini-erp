BEGIN;

DROP INDEX IF EXISTS sales_orders_idempotency_key_idx;

ALTER TABLE sales_orders
    DROP COLUMN IF EXISTS idempotency_key;

COMMIT;
