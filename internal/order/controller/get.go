package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/order"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	o, err := order.GetOrder(h.db, id, scopeUserID(r))
	if err != nil {
		httpx.WriteServiceError(w, "order get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, o)
}
