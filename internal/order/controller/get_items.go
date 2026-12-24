package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/order"
)

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := order.GetAllOrderItems(h.db, scopeUserID(r))
	if err != nil {
		httpx.WriteServiceError(w, "order items get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}
