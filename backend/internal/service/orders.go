package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/repository"
)

type Orders struct {
	store *repository.Store
}

func NewOrders(store *repository.Store) *Orders {
	return &Orders{store: store}
}

func (s *Orders) Get(ctx context.Context, id int32) (domain.Order, error) {
	o, err := s.store.GetOrder(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return o, domain.NotFound("Order not found.")
	}
	return o, err
}

func (s *Orders) Create(ctx context.Context, input domain.OrderInput, idempotencyKey string) (domain.Order, bool, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if len(idempotencyKey) > 255 {
		return domain.Order{}, false, domain.Invalid("Idempotency-Key must be 255 characters or fewer.")
	}
	input.Customer = strings.TrimSpace(input.Customer)
	o := domain.Order{Customer: input.Customer, Items: make([]domain.OrderItem, 0, len(input.Items))}
	if input.Customer == "" || len(input.Items) == 0 {
		return o, false, domain.Invalid("Customer and at least one item are required.")
	}
	skus := make([]string, 0, len(input.Items))
	seen := make(map[string]bool, len(input.Items))
	for i, item := range input.Items {
		sku := strings.TrimSpace(item.SKU)
		if sku == "" || item.Qty <= 0 {
			return o, false, domain.Invalid(fmt.Sprintf("Item %d requires a SKU and a positive integer quantity.", i+1))
		}
		if seen[sku] {
			return o, false, domain.Invalid(fmt.Sprintf("SKU %q appears more than once.", sku))
		}
		seen[sku] = true
		skus = append(skus, sku)
	}
	var replayed bool
	err := s.store.WithinTransaction(ctx, func(tx *repository.Queries) error {
		if idempotencyKey != "" {
			if err := tx.LockIdempotencyKey(ctx, idempotencyKey); err != nil {
				return err
			}
			existing, found, err := tx.FindOrderByIdempotencyKey(ctx, idempotencyKey)
			if err != nil {
				return err
			}
			if found {
				o = existing
				replayed = true
				return nil
			}
		}
		products, err := tx.LockProductsBySKU(ctx, skus)
		if err != nil {
			return err
		}
		for _, sku := range skus {
			if _, exists := products[sku]; !exists {
				return domain.Invalid(fmt.Sprintf("Unknown SKU %q.", sku))
			}
		}
		const maxExactJSONInteger = 1<<53 - 1
		for i, item := range input.Items {
			p := products[skus[i]]
			if p.Stock < item.Qty {
				return domain.InsufficientStock(p.SKU, p.Stock)
			}
			lineTotal := int64(p.Price) * int64(item.Qty)
			if lineTotal > maxExactJSONInteger-o.Total {
				return domain.Invalid("The combined order total exceeds the supported range.")
			}
			o.Total += lineTotal
			o.Items = append(o.Items, domain.OrderItem{SKU: p.SKU, Qty: item.Qty, UnitPrice: p.Price})
		}
		if err := tx.InsertOrder(ctx, &o, idempotencyKey); err != nil {
			return err
		}
		note := fmt.Sprintf("Sales order #%d", o.ID)
		for _, item := range o.Items {
			if err := tx.InsertOrderItem(ctx, o.ID, item); err != nil {
				return err
			}
			adjustment := domain.StockInput{Type: "out", Qty: item.Qty, Note: note}
			if _, err := moveStock(ctx, tx, products[item.SKU], adjustment); err != nil {
				return err
			}
		}
		return nil
	})
	return o, replayed, err
}

func (s *Orders) Cancel(ctx context.Context, id int32) (domain.Order, error) {
	var o domain.Order
	err := s.store.WithinTransaction(ctx, func(tx *repository.Queries) error {
		status, err := tx.LockOrderStatus(ctx, id)
		if errors.Is(err, repository.ErrNotFound) {
			return domain.NotFound("Order not found.")
		}
		if err != nil {
			return err
		}
		if status == "CANCELLED" {
			return &domain.Error{Code: "ORDER_ALREADY_CANCELLED", Message: "This order is already cancelled."}
		}
		o, err = tx.GetOrder(ctx, id)
		if err != nil {
			return err
		}
		skus := make([]string, 0, len(o.Items))
		for _, item := range o.Items {
			skus = append(skus, item.SKU)
		}
		products, err := tx.LockProductsBySKU(ctx, skus)
		if err != nil {
			return err
		}
		note := fmt.Sprintf("Cancelled sales order #%d", id)
		for _, item := range o.Items {
			p := products[item.SKU]
			adjustment := domain.StockInput{Type: "in", Qty: item.Qty, Note: note}
			if _, err := moveStock(ctx, tx, p, adjustment); err != nil {
				return err
			}
			p.Stock += item.Qty
			products[item.SKU] = p
		}
		return tx.MarkOrderCancelled(ctx, &o)
	})
	return o, err
}

func (s *Orders) DailySales(ctx context.Context, rawDate string) (domain.DailySalesReport, error) {
	day := time.Now().UTC()
	rawDate = strings.TrimSpace(rawDate)
	if rawDate != "" {
		parsed, err := time.Parse("2006-01-02", rawDate)
		if err != nil {
			return domain.DailySalesReport{}, domain.Invalid("Date must use YYYY-MM-DD format.")
		}
		day = parsed.UTC()
	}
	return s.store.DailySales(ctx, day)
}
