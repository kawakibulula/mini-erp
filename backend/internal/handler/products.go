package handler

import (
	"net/http"
	"strconv"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/pkg/utils"
)

func queryInt(raw string, fallback, max int) (int, error) {
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		return 0, domain.Invalid("Page and limit must be positive integers within range.")
	}
	return n, nil
}

func (a *api) listProducts(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	page, err := queryInt(query.Get("page"), 1, 1_000_000)
	if err != nil {
		return err
	}
	limit, err := queryInt(query.Get("limit"), 20, 100)
	if err != nil {
		return err
	}
	result, err := a.products.List(r.Context(), domain.ProductQuery{
		Search: query.Get("search"), Filter: query.Get("filter"), Page: page, Limit: limit,
	})
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, result)
	return nil
}

func (a *api) productSummary(w http.ResponseWriter, r *http.Request) error {
	result, err := a.products.Summary(r.Context())
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, result)
	return nil
}

func (a *api) createProduct(w http.ResponseWriter, r *http.Request) error {
	var input domain.ProductInput
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	p, err := a.products.Create(r.Context(), input)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusCreated, p)
	return nil
}

func (a *api) updateProduct(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	var input domain.ProductInput
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	p, err := a.products.Update(r.Context(), id, input)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, p)
	return nil
}

func (a *api) deleteProduct(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	if err := a.products.Delete(r.Context(), id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
