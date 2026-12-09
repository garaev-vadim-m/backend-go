package controller

import (
	"errors"
	"hello-go-backend/internal/errs"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/product"
	"log"
	"net/http"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)

	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := product.DeleteProduct(h.db, id); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err)
			return
		}
		if errors.Is(err, errs.ErrInUse) {
			httpx.WriteError(w, http.StatusConflict, errors.New("product is used in orders and cannot be deleted"))
			return
		}
		log.Printf("product delete: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
