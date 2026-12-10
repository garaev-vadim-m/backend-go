package controller

import (
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
	"net/http"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)

	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := product.DeleteProduct(h.db, id); err != nil {
		httpx.WriteServiceError(w, "product delete", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
