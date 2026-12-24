package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/order"
)

var orderItemSortColumns = map[string]string{
	"order_id":     "oi.order_id, oi.product_id",
	"product_id":   "oi.product_id, oi.order_id",
	"product_name": "p.name, oi.order_id, oi.product_id",
	"quantity":     "oi.quantity, oi.order_id, oi.product_id",
	"price":        "oi.price, oi.order_id, oi.product_id",
	"total":        "(oi.quantity * oi.price), oi.order_id, oi.product_id",
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, orderItemSortColumns, "order_id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	userID := scopeUserID(r)
	items, err := order.GetAllOrderItems(h.db, userID, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "order items get all", err)
		return
	}
	total, err := order.CountOrderItems(h.db, userID)
	if err != nil {
		httpx.WriteServiceError(w, "order items count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, items, total)
}
