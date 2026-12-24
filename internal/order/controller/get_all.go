package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/order"
)

var orderSortColumns = map[string]string{
	"id":         "o.id",
	"user_id":    "o.user_id, o.id",
	"user_name":  "u.name, o.id",
	"user_email": "u.email NULLS LAST, o.id",
	"status":     "o.status, o.id",
	"total":      "o.total, o.id",
	"created_at": "o.created_at, o.id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, orderSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	userID := scopeUserID(r)
	orders, err := order.GetAllOrders(h.db, userID, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "order get all", err)
		return
	}
	total, err := order.CountOrders(h.db, userID)
	if err != nil {
		httpx.WriteServiceError(w, "order count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, orders, total)
}
