package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/pkg/utils"
	"github.com/achmad-dev/mini-erp/internal/service"
)

type api struct {
	products *service.Products
	stock    *service.Stock
	orders   *service.Orders
	health   *service.Health
}

func NewHandler(products *service.Products, stock *service.Stock, orders *service.Orders, health *service.Health) http.Handler {
	a := &api{products: products, stock: stock, orders: orders, health: health}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", serve(a.checkHealth))
	mux.HandleFunc("GET /api/products", serve(a.listProducts))
	mux.HandleFunc("GET /api/products/summary", serve(a.productSummary))
	mux.HandleFunc("POST /api/products", serve(a.createProduct))
	mux.HandleFunc("PUT /api/products/{id}", serve(a.updateProduct))
	mux.HandleFunc("DELETE /api/products/{id}", serve(a.deleteProduct))
	mux.HandleFunc("POST /api/products/{id}/stock", serve(a.adjustStock))
	mux.HandleFunc("GET /api/products/{id}/movements", serve(a.listMovements))
	mux.HandleFunc("POST /api/orders", serve(a.createOrder))
	mux.HandleFunc("GET /api/orders/{id}", serve(a.getOrder))
	mux.HandleFunc("POST /api/orders/{id}/cancel", serve(a.cancelOrder))
	mux.HandleFunc("GET /api/reports/daily-sales", serve(a.dailySales))
	return mux
}

func serve(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		w.Header().Set("Cache-Control", "no-store")
		if err := fn(w, r.WithContext(ctx)); err != nil {
			utils.WriteError(w, r, err)
		}
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, data any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(data); err != nil {
		return domain.Invalid("Invalid request body. Check the field names and value types.")
	}
	if err := d.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return domain.Invalid("Send exactly one JSON value.")
	}
	return nil
}

func resourceID(r *http.Request) (int32, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		return 0, domain.Invalid("ID must be a positive integer.")
	}
	return int32(id), nil
}

func (a *api) checkHealth(w http.ResponseWriter, r *http.Request) error {
	if err := a.health.Check(r.Context()); err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
