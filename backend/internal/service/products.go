package service

import (
	"context"
	"errors"
	"strings"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/repository"
)

type Products struct {
	store *repository.Store
}

func NewProducts(store *repository.Store) *Products {
	return &Products{store: store}
}

func (s *Products) List(ctx context.Context, query domain.ProductQuery) (domain.ProductPage, error) {
	switch query.Filter {
	case "", "all", "active", "inactive", "low-stock":
	default:
		return domain.ProductPage{}, domain.Invalid("Unknown product filter.")
	}
	query.Search = strings.TrimSpace(query.Search)
	return s.store.ListProducts(ctx, query)
}

func (s *Products) Summary(ctx context.Context) (domain.ProductSummary, error) {
	return s.store.ProductSummary(ctx)
}

func validateProduct(input *domain.ProductInput) error {
	input.SKU = strings.TrimSpace(input.SKU)
	input.Name = strings.TrimSpace(input.Name)
	if input.SKU == "" || input.Name == "" || input.Price == nil || *input.Price < 0 {
		return domain.Invalid("SKU and name are required. Price must be a non-negative integer.")
	}
	return nil
}

func (s *Products) Create(ctx context.Context, input domain.ProductInput) (domain.Product, error) {
	if err := validateProduct(&input); err != nil {
		return domain.Product{}, err
	}
	p, err := s.store.CreateProduct(ctx, input)
	if errors.Is(err, repository.ErrDuplicateSKU) {
		return p, domain.Invalid("That SKU is already in use.")
	}
	return p, err
}

func (s *Products) Update(ctx context.Context, id int32, input domain.ProductInput) (domain.Product, error) {
	if err := validateProduct(&input); err != nil {
		return domain.Product{}, err
	}
	p, err := s.store.UpdateProduct(ctx, id, input)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return p, domain.NotFound("Product not found.")
	case errors.Is(err, repository.ErrDuplicateSKU):
		return p, domain.Invalid("That SKU is already in use.")
	case errors.Is(err, repository.ErrProductReferenced):
		return p, &domain.Error{Code: "SKU_HAS_ORDERS", Message: "The SKU belongs to an existing order."}
	default:
		return p, err
	}
}

func (s *Products) Delete(ctx context.Context, id int32) error {
	err := s.store.DeleteProduct(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return domain.NotFound("Product not found.")
	case errors.Is(err, repository.ErrProductReferenced):
		return &domain.Error{Code: "PRODUCT_HAS_HISTORY", Message: "Products with stock or sales history cannot be deleted."}
	default:
		return err
	}
}
