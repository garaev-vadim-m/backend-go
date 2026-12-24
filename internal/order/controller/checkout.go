package controller

import (
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/middleware"
	"hello-go-backend/internal/order"
)

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	me, ok := middleware.IdentityFromContext(r.Context())

	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, errors.New("not logged in"))
		return
	}

	key := r.Header.Get("Idempotency-Key")

	if key == "" || len(key) > 64 {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("idempotency-key header is required (max 64 chars)"))
		return
	}

	o, created, err := order.Checkout(r.Context(), h.db, me.ID, key)

	if err != nil {
		httpx.WriteServiceError(w, "order checkout", err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, o)
}
