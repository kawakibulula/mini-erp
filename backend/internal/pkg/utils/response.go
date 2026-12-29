package utils

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/achmad-dev/mini-erp/internal/domain"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("write response: %v", err)
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var detail *domain.Error
	if !errors.As(err, &detail) {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		detail = &domain.Error{Code: "INTERNAL_ERROR", Message: "Something went wrong."}
	}
	status := http.StatusInternalServerError
	switch detail.Code {
	case "VALIDATION_ERROR":
		status = http.StatusBadRequest
	case "NOT_FOUND":
		status = http.StatusNotFound
	case "PRODUCT_HAS_HISTORY", "SKU_HAS_ORDERS", "INSUFFICIENT_STOCK", "STOCK_LIMIT", "ORDER_ALREADY_CANCELLED":
		status = http.StatusConflict
	case "DATABASE_UNAVAILABLE", "REDIS_UNAVAILABLE":
		status = http.StatusServiceUnavailable
	}
	WriteJSON(w, status, struct {
		Error *domain.Error `json:"error"`
	}{Error: detail})
}
