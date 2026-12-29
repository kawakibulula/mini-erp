BEGIN;

DO $seed$
DECLARE
    order_id INTEGER;
    ordered_item RECORD;
    sample_order RECORD;
BEGIN
    IF EXISTS (SELECT 1 FROM products) OR EXISTS (SELECT 1 FROM sales_orders) THEN
        RETURN;
    END IF;

    INSERT INTO products (sku, name, price, stock, is_active) VALUES
        ('BOX-S', 'Small shipping carton', 4500, 160, TRUE),
        ('BOX-L', 'Large shipping carton', 8900, 75, TRUE),
        ('TAPE-48', 'Packing tape, 48 mm', 12500, 90, TRUE),
        ('WRAP-50', 'Stretch wrap, 50 cm', 68500, 16, TRUE),
        ('LBL-100', 'Shipping labels, 100 pack', 24500, 42, TRUE),
        ('BUB-10', 'Bubble wrap, 10 m', 37500, 8, TRUE),
        ('CUT-18', 'Retractable utility knife', 22800, 5, TRUE),
        ('GLOVE-M', 'Grip gloves, medium', 29500, 24, TRUE),
        ('PAL-NEST', 'Nestable plastic pallet', 385000, 10, TRUE),
        ('BIN-24', 'Stackable tote, 24 L', 89000, 36, TRUE),
        ('MARK-BK', 'Black permanent marker', 11500, 18, TRUE),
        ('WRAP-30', 'Stretch wrap, 30 cm', 44000, 0, FALSE);

    INSERT INTO stock_movements (product_id, type, qty, note, created_at)
        SELECT id, 'in', stock, 'Opening inventory', now() - interval '2 days'
        FROM products WHERE stock > 0;

    FOR sample_order IN
        SELECT * FROM (VALUES
            ('Nusa Fulfillment', ARRAY['BOX-S', 'TAPE-48'], ARRAY[24, 3]),
            ('Bumi Retail', ARRAY['LBL-100', 'BIN-24'], ARRAY[4, 2])
        ) AS samples(customer, skus, quantities)
    LOOP
        INSERT INTO sales_orders (customer, total, created_at)
            VALUES (sample_order.customer, 0, now() - interval '1 day')
            RETURNING id INTO order_id;

        FOR ordered_item IN
            SELECT p.id, p.sku, p.price, requested.qty
            FROM unnest(sample_order.skus, sample_order.quantities) AS requested(sku, qty)
            JOIN products p ON p.sku = requested.sku
        LOOP
            INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
                VALUES (order_id, ordered_item.sku, ordered_item.qty, ordered_item.price);
            UPDATE sales_orders SET total = total + ordered_item.price::bigint * ordered_item.qty
                WHERE id = order_id;
            UPDATE products SET stock = stock - ordered_item.qty WHERE id = ordered_item.id;
            INSERT INTO stock_movements (product_id, type, qty, note, created_at)
                VALUES (ordered_item.id, 'out', ordered_item.qty, 'Sales order #' || order_id, now() - interval '1 day');
        END LOOP;
    END LOOP;
END;
$seed$;

COMMIT;
