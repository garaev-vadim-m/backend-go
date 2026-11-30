package controller

import (
	"errors"
	"log"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	page, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	products, err := product.GetAllProduct(h.db, page.Limit, page.Offset)
	if err != nil {
		log.Printf("product get all: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	httpx.WriteJSON(w, http.StatusOK, products)
}
