package controller

import (
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	o, found, err := h.owner(w, r, false)
	if err != nil {
		httpx.WriteServiceError(w, "cart owner", err)
		return
	}
	if !found {
		httpx.WriteJSON(w, http.StatusOK, cart.Cart{Items: []cart.Item{}, Total: "0.00"})
		return
	}

	c, err := cart.GetCart(r.Context(), h.db, o)
	if err != nil {
		httpx.WriteServiceError(w, "cart get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, c)
}
