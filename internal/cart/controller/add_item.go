package controller

import (
	"encoding/json"
	"errors"
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
	"log"
	"net/http"

	"github.com/lib/pq"
)

type addItemRequest struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}

func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	var req addItemRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}
	if req.ProductID <= 0 || req.Quantity <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("product_id and quantity must be positive"))
		return
	}

	o, _, err := h.owner(w, r, true)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	if err := cart.AddItem(r.Context(), h.db, o, req.ProductID, req.Quantity); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			httpx.WriteError(w, http.StatusNotFound, errors.New("product not found"))
			return
		}
		log.Printf("cart add item: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
