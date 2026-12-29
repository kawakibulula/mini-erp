package repository

import (
	"context"
	"errors"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/jackc/pgx/v5"
)

func (q *Queries) LockProduct(ctx context.Context, id int32) (domain.StockProduct, error) {
	var p domain.StockProduct
	err := q.db.QueryRow(ctx, `SELECT id, stock FROM products WHERE id = $1 FOR UPDATE`, id).Scan(&p.ID, &p.Stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (q *Queries) LockProductsBySKU(ctx context.Context, skus []string) (map[string]domain.StockProduct, error) {
	rows, err := q.db.Query(ctx, `SELECT id, sku, price, stock FROM products WHERE sku = ANY($1) ORDER BY id FOR UPDATE`, skus)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := make(map[string]domain.StockProduct, len(skus))
	for rows.Next() {
		var p domain.StockProduct
		if err := rows.Scan(&p.ID, &p.SKU, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products[p.SKU] = p
	}
	return products, rows.Err()
}

// SaveStockMovement must use the transaction that locked the product.
func (q *Queries) SaveStockMovement(ctx context.Context, productID, stock int32, input domain.StockInput) (domain.Movement, error) {
	var m domain.Movement
	if _, err := q.db.Exec(ctx, `UPDATE products SET stock = $2 WHERE id = $1`, productID, stock); err != nil {
		return m, err
	}
	err := q.db.QueryRow(ctx, `INSERT INTO stock_movements (product_id, type, qty, note)
		VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id, product_id, type, qty, note, created_at`,
		productID, input.Type, input.Qty, input.Note).Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt)
	return m, err
}

func (q *Queries) ListMovements(ctx context.Context, id int32) ([]domain.Movement, error) {
	var exists bool
	if err := q.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = $1)`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := q.db.Query(ctx, `SELECT id, product_id, type, qty, note, created_at FROM stock_movements
		WHERE product_id = $1 ORDER BY created_at DESC, id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	data := make([]domain.Movement, 0)
	for rows.Next() {
		var m domain.Movement
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Type, &m.Qty, &m.Note, &m.CreatedAt); err != nil {
			return nil, err
		}
		data = append(data, m)
	}
	return data, rows.Err()
}
