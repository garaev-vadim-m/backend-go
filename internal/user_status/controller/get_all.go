package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
)

var userStatusSortColumns = map[string]string{
	"id":   "id",
	"name": "name, id",
	"code": "code, id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, userStatusSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	items, err := userstatus.GetAllStatus(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "user status get all", err)
		return
	}
	total, err := userstatus.CountStatus(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "user status count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, items, total)
}
