package controller

import (
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/rules"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	st, err := rules.GetRule(h.db, id)
	if err != nil {
		httpx.WriteServiceError(w, "rules get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, st)
}
