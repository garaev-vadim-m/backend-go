package controller

import (
	"errors"
	"log"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
)

func (h *Handler) Count(w http.ResponseWriter, r *http.Request) {
	count, err := product.CountProduct(h.db)
	if err != nil {
		log.Printf("product count: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, struct {
		Count int `json:"count"`
	}{Count: count})
}
