package controller

import (
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/rules"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	items, err := rules.GetAllRules(h.db)

	if err != nil {
		httpx.WriteServiceError(w, "rules get all", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}
