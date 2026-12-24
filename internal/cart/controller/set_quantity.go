package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

type setQuantityRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

func (h *Handler) SetQuantity(w http.ResponseWriter, r *http.Request) {
	var req setQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}
	if req.ProductID <= 0 || req.Quantity < 0 {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("product_id must be positive, quantity must be non-negative"))
		return
	}

	o, found, err := h.owner(w, r, false)
	if err != nil {
		httpx.WriteServiceError(w, "cart owner", err)
		return
	}
	if !found {
		// Корзины у гостя нет, значит и позиции нет.
		httpx.WriteError(w, http.StatusNotFound, errors.New("item not in cart"))
		return
	}

	if req.Quantity == 0 {
		removed, err := cart.RemoveItem(r.Context(), h.db, o, req.ProductID)
		if err != nil {
			httpx.WriteServiceError(w, "cart remove item", err)
			return
		}
		if !removed {
			httpx.WriteError(w, http.StatusNotFound, errors.New("item not found in cart"))
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := cart.SetQuantity(r.Context(), h.db, o, req.ProductID, req.Quantity); err != nil {
		httpx.WriteServiceError(w, "cart set quantity", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
