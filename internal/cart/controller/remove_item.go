package controller

import (
	"errors"
	"net/http"
	"strconv"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

func (h *Handler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	o, found, err := h.owner(w, r, false)
	if err != nil {
		httpx.WriteServiceError(w, "cart owner", err)
		return
	}
	if !found {
		httpx.WriteError(w, http.StatusNotFound, errors.New("item not in cart"))
		return
	}

	productID, err := strconv.Atoi(r.URL.Query().Get("product_id"))
	if err != nil || productID <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("positive product_id is required"))
		return
	}

	removed, err := cart.RemoveItem(r.Context(), h.db, o, productID)
	if err != nil {
		httpx.WriteServiceError(w, "cart remove item", err)
		return
	}
	if !removed {
		httpx.WriteError(w, http.StatusNotFound, errors.New("item not found in cart"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
