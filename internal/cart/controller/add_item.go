package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/lib/pq"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

const cartItemProductFK = "cart_items_product_id_fkey"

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

	// Куку гостя выдаём только после того, как запрос прошёл валидацию.
	o, _, err := h.owner(w, r, true)
	if err != nil {
		httpx.WriteServiceError(w, "cart owner", err)
		return
	}

	if err := cart.AddItem(r.Context(), h.db, o, req.ProductID, req.Quantity); err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" && pqErr.Constraint == cartItemProductFK {
			httpx.WriteError(w, http.StatusNotFound, errors.New("product not found"))
			return
		}
		httpx.WriteServiceError(w, "cart add item", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
