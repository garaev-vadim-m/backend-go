package controller

import (
	"net/http"

	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/httpx"
)

var cartSortColumns = map[string]string{
	"id":         "c.id",
	"user_id":    "c.user_id NULLS LAST, c.id",
	"user_name":  "u.name NULLS LAST, c.id",
	"user_email": "u.email NULLS LAST, c.id",
	"anon_id":    "c.anon_id NULLS LAST, c.id",
	"created_at": "c.created_at, c.id",
	"updated_at": "c.updated_at, c.id",
}

var cartItemSortColumns = map[string]string{
	"cart_id":      "ci.cart_id, ci.product_id",
	"product_id":   "ci.product_id, ci.cart_id",
	"product_name": "p.name, ci.cart_id, ci.product_id",
	"quantity":     "ci.quantity, ci.cart_id, ci.product_id",
	"price":        "p.price, ci.cart_id, ci.product_id",
	"total":        "(ci.quantity * p.price), ci.cart_id, ci.product_id",
}

func (h *Handler) AdminCarts(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("id") {
		h.GetByID(w, r)
		return
	}
	h.GetAll(w, r)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, cartSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	carts, err := cart.GetAllCarts(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "cart get all", err)
		return
	}
	total, err := cart.CountCarts(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "cart count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, carts, total)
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
	q, err := httpx.ParseList(r, cartItemSortColumns, "cart_id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	items, err := cart.GetAllCartItems(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "cart items get all", err)
		return
	}
	total, err := cart.CountCartItems(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "cart items count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, items, total)
}
