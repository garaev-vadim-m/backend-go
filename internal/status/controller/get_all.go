package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
)

var statusSortColumns = map[string]string{
	"id":   "id",
	"name": "name, id",
	"code": "code, id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, statusSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	statuses, err := status.GetAllStatus(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "status get all", err)
		return
	}
	total, err := status.CountStatus(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "status count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, statuses, total)
}
