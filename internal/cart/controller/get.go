package controller

import (
	"errors"
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
	"log"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	o, found, err := h.owner(w, r, false)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	if !found {
		httpx.WriteJSON(w, http.StatusOK, cart.Cart{Items: []cart.Item{}, Total: "0.00"})
		return
	}

	c, err := cart.GetCart(r.Context(), h.db, o)
	if err != nil {
		log.Printf("cart get: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, c)
}
