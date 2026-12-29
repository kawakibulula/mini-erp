package handler

import (
	"fmt"
	"net/http"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/pkg/utils"
)

func (a *api) getOrder(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	o, err := a.orders.Get(r.Context(), id)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, o)
	return nil
}

func (a *api) createOrder(w http.ResponseWriter, r *http.Request) error {
	var input domain.OrderInput
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	o, err := a.orders.Create(r.Context(), input)
	if err != nil {
		return err
	}
	w.Header().Set("Location", fmt.Sprintf("/api/orders/%d", o.ID))
	utils.WriteJSON(w, http.StatusCreated, o)
	return nil
}

func (a *api) cancelOrder(w http.ResponseWriter, r *http.Request) error {
	id, err := resourceID(r)
	if err != nil {
		return err
	}
	o, err := a.orders.Cancel(r.Context(), id)
	if err != nil {
		return err
	}
	utils.WriteJSON(w, http.StatusOK, o)
	return nil
}
