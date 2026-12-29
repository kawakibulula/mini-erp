package handler

import (
	"net/http"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/pkg/utils"
)

func (a *api) adjustStock(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	var input domain.StockInput
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	m, err := a.stock.AdjustStock(r.Context(), id, input)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusCreated, m)
	return nil
}

func (a *api) listMovements(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	data, err := a.stock.ListMovements(r.Context(), id)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, struct {
		Data []domain.Movement `json:"data"`
	}{Data: data})
	return nil
}
