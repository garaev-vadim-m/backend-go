package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
)

var productSortColumns = map[string]string{
	"id":          "p.id",
	"name":        "p.name, p.id",
	"description": "p.description NULLS LAST, p.id",
	"price":       "p.price, p.id",
	"stock":       "p.stock, p.id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, productSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	products, err := product.GetAllProduct(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "product get all", err)
		return
	}
	total, err := product.CountProduct(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "product count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, products, total)
}
