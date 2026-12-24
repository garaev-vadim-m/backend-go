package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req product.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}

	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	if err := validateProduct(req.Price, req.Stock); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	p, err := product.CreateProduct(h.db, req.Name, req.Description, req.StatusId, req.Price, *req.Stock)
	if err != nil {
		httpx.WriteServiceError(w, "product create", err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, p)
}
