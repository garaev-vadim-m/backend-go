package controller

import (
	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	st, err := userstatus.GetStatus(h.db, id)
	if err != nil {
		httpx.WriteServiceError(w, "user status get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, st)
}
