package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/order"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	orders, err := order.GetAllOrders(h.db, scopeUserID(r))
	if err != nil {
		httpx.WriteServiceError(w, "order get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, orders)
}
