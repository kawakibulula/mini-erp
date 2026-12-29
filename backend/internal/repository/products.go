package repository

import (
	"context"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/jackc/pgx/v5"
)

const productColumns = `p.id, p.sku, p.name, p.price, p.stock, p.is_active, p.created_at,
	(SELECT created_at FROM stock_movements WHERE product_id = p.id ORDER BY created_at DESC LIMIT 1)`

const productFilter = `(strpos(lower(p.sku), lower($1)) > 0 OR strpos(lower(p.name), lower($1)) > 0 OR $1 = '')
	AND CASE $2 WHEN 'active' THEN p.is_active WHEN 'inactive' THEN NOT p.is_active
		WHEN 'low-stock' THEN p.stock <= 10 ELSE TRUE END`

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.Active, &p.CreatedAt, &p.LastMovementAt)
	return p, err
}

func (s *Store) ListProducts(ctx context.Context, query domain.ProductQuery) (domain.ProductPage, error) {
	result := domain.ProductPage{Data: make([]domain.Product, 0), Page: query.Page, Limit: query.Limit}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM products p WHERE `+productFilter,
			query.Search, query.Filter).Scan(&result.Total); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+productColumns+` FROM products p WHERE `+productFilter+
			` ORDER BY p.id LIMIT $3 OFFSET $4`, query.Search, query.Filter, query.Limit, (query.Page-1)*query.Limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			p, err := scanProduct(rows)
			if err != nil {
				return err
			}
			result.Data = append(result.Data, p)
		}
		return rows.Err()
	})
	return result, err
}

func (q *Queries) ProductSummary(ctx context.Context) (domain.ProductSummary, error) {
	var result domain.ProductSummary
	err := q.db.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE is_active),
		coalesce(sum(price::bigint * stock), 0)::text, count(*) FILTER (WHERE stock <= 10) FROM products`).
		Scan(&result.Products, &result.Active, &result.StockValue, &result.LowStock)
	return result, err
}

func (q *Queries) CreateProduct(ctx context.Context, input domain.ProductInput) (domain.Product, error) {
	p, err := scanProduct(q.db.QueryRow(ctx, `INSERT INTO products AS p (sku, name, price, is_active)
		VALUES ($1, $2, $3, coalesce($4, TRUE)) RETURNING `+productColumns,
		input.SKU, input.Name, input.Price, input.Active))
	return p, productWriteError(err)
}

func (q *Queries) UpdateProduct(ctx context.Context, id int32, input domain.ProductInput) (domain.Product, error) {
	p, err := scanProduct(q.db.QueryRow(ctx, `UPDATE products AS p
		SET sku = $2, name = $3, price = $4, is_active = coalesce($5, p.is_active)
		WHERE p.id = $1 RETURNING `+productColumns, id, input.SKU, input.Name, input.Price, input.Active))
	return p, productWriteError(err)
}

func (q *Queries) DeleteProduct(ctx context.Context, id int32) error {
	result, err := q.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return productWriteError(err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
