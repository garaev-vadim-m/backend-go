package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/user"
)

var userSortColumns = map[string]string{
	"id":         "u.id",
	"name":       "u.name, u.id",
	"surname":    "u.surname NULLS LAST, u.id",
	"email":      "u.email NULLS LAST, u.id",
	"created_at": "u.created_at, u.id",
	"updated_at": "u.updated_at, u.id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, userSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	users, err := user.GetAllUsers(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "user get all", err)
		return
	}
	total, err := user.CountUsers(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "user count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, users, total)
}
