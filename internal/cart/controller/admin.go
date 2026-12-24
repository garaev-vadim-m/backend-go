package controller

import (
	"net/http"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

func (h *Handler) AdminCarts(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("id") {
		h.GetByID(w, r)
		return
	}
	h.GetAll(w, r)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	carts, err := cart.GetAllCarts(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "cart get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, carts)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	c, err := cart.GetCartByID(h.db, id)
	if err != nil {
		httpx.WriteServiceError(w, "cart get by id", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, c)
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := cart.GetAllCartItems(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "cart items get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, items)
}
