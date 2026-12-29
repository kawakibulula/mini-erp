package repository

import (
	"context"
	"errors"
	"time"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (q *Queries) LockIdempotencyKey(ctx context.Context, key string) error {
	_, err := q.db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, key)
	return err
}

func (q *Queries) FindOrderByIdempotencyKey(ctx context.Context, key string) (domain.Order, bool, error) {
	var id int32
	err := q.db.QueryRow(ctx, `SELECT id FROM sales_orders WHERE idempotency_key = $1`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, false, nil
	}
	if err != nil {
		return domain.Order{}, false, err
	}
	o, err := q.GetOrder(ctx, id)
	return o, true, err
}

func (q *Queries) GetOrder(ctx context.Context, id int32) (domain.Order, error) {
	var o domain.Order
	err := q.db.QueryRow(ctx, `SELECT o.id, o.customer, o.status, o.total, o.created_at, o.cancelled_at,
		coalesce((SELECT jsonb_agg(jsonb_build_object('sku', sku, 'qty', qty, 'unit_price', unit_price) ORDER BY id)
		FROM sales_order_items WHERE order_id = o.id), '[]'::jsonb)
		FROM sales_orders o WHERE o.id = $1`, id).
		Scan(&o.ID, &o.Customer, &o.Status, &o.Total, &o.CreatedAt, &o.CancelledAt, &o.Items)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}

func (q *Queries) LockOrderStatus(ctx context.Context, id int32) (string, error) {
	var status string
	err := q.db.QueryRow(ctx, `SELECT status FROM sales_orders WHERE id = $1 FOR UPDATE`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return status, err
}

func (q *Queries) InsertOrder(ctx context.Context, o *domain.Order, idempotencyKey string) error {
	return q.db.QueryRow(ctx, `INSERT INTO sales_orders (customer, total, idempotency_key)
		VALUES ($1, $2, NULLIF($3, '')) RETURNING id, status, created_at`, o.Customer, o.Total, idempotencyKey).
		Scan(&o.ID, &o.Status, &o.CreatedAt)
}

func (q *Queries) InsertOrderItem(ctx context.Context, orderID int32, item domain.OrderItem) error {
	_, err := q.db.Exec(ctx, `INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
		VALUES ($1, $2, $3, $4)`, orderID, item.SKU, item.Qty, item.UnitPrice)
	return err
}

func (q *Queries) MarkOrderCancelled(ctx context.Context, o *domain.Order) error {
	return q.db.QueryRow(ctx, `UPDATE sales_orders SET status = 'CANCELLED', cancelled_at = now()
		WHERE id = $1 RETURNING status, cancelled_at`, o.ID).Scan(&o.Status, &o.CancelledAt)
}

func (q *Queries) DailySales(ctx context.Context, day time.Time) (domain.DailySalesReport, error) {
	start := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 1)
	report := domain.DailySalesReport{Date: start.Format("2006-01-02")}
	err := q.db.QueryRow(ctx, `SELECT
		count(*),
		coalesce(sum(o.total), 0)::text,
		coalesce((SELECT sum(i.qty) FROM sales_order_items i
			JOIN sales_orders so ON so.id = i.order_id
			WHERE so.status = 'CREATED' AND so.created_at >= $1 AND so.created_at < $2), 0)
		FROM sales_orders o
		WHERE o.status = 'CREATED' AND o.created_at >= $1 AND o.created_at < $2`, start, end).
		Scan(&report.OrderCount, &report.TotalSales, &report.ItemsSold)
	return report, err
}
