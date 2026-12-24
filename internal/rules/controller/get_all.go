package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/rules"
)

var rulesSortColumns = map[string]string{
	"id":   "id",
	"name": "name, id",
	"code": "code, id",
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, rulesSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	items, err := rules.GetAllRules(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "rules get all", err)
		return
	}
	total, err := rules.CountRules(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "rules count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, items, total)
}
