package controller

import (
	"net/http"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

func (h *Handler) Clear(w http.ResponseWriter, r *http.Request) {
	o, found, err := h.owner(w, r, false)
	if err != nil {
		httpx.WriteServiceError(w, "cart owner", err)
		return
	}

	// Корзины нет: очищать нечего, ответ тот же, что и при успешной очистке.
	if found {
		if err := cart.ClearCart(r.Context(), h.db, o); err != nil {
			httpx.WriteServiceError(w, "cart clear", err)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
