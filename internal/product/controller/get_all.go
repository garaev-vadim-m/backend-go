package controller

import (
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
		httpx.WriteServiceError(w, "product get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, products)
}
