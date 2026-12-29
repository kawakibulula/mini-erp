package service

import (
	"context"
	"errors"
	"math"
	"strings"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/repository"
)

type Stock struct {
	store *repository.Store
}

func NewStock(store *repository.Store) *Stock {
	return &Stock{store: store}
}

// moveStock uses the stock quantity read under the current transaction's row lock.
func moveStock(ctx context.Context, tx *repository.Queries, p domain.StockProduct, input domain.StockInput) (domain.Movement, error) {
	updated := int64(p.Stock) + int64(input.Qty)
	if input.Type == "out" {
		updated = int64(p.Stock) - int64(input.Qty)
	}
	if updated < 0 {
		return domain.Movement{}, domain.InsufficientStock(p.SKU, p.Stock)
	}
	if updated > math.MaxInt32 {
		return domain.Movement{}, &domain.Error{Code: "STOCK_LIMIT", Message: "The adjustment would exceed the stock limit."}
	}
	return tx.SaveStockMovement(ctx, p.ID, int32(updated), input)
}

func (s *Stock) AdjustStock(ctx context.Context, id int32, input domain.StockInput) (domain.Movement, error) {
	var m domain.Movement
	if input.Qty <= 0 || (input.Type != "in" && input.Type != "out") {
		return m, domain.Invalid("Direction must be in or out, and quantity must be a positive integer.")
	}
	input.Note = strings.TrimSpace(input.Note)
	err := s.store.WithinTransaction(ctx, func(tx *repository.Queries) error {
		p, err := tx.LockProduct(ctx, id)
		if errors.Is(err, repository.ErrNotFound) {
			return domain.NotFound("Product not found.")
		}
		if err != nil {
			return err
		}
		m, err = moveStock(ctx, tx, p, input)
		return err
	})
	return m, err
}

func (s *Stock) ListMovements(ctx context.Context, id int32) ([]domain.Movement, error) {
	data, err := s.store.ListMovements(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, domain.NotFound("Product not found.")
	}
	return data, err
}
