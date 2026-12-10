package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var req product.UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}
	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	if req.Price == "" || req.Stock == nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("price and stock are required"))
		return
	}

	p, err := product.UpdateProduct(h.db, id, req.Name, req.Description, req.StatusId, req.Price, *req.Stock)
	if err != nil {
		httpx.WriteServiceError(w, "product update", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, p)
}
