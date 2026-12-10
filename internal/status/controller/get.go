package controller

import (
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)

	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}
	st, err := status.GetStatus(h.db, id)

	if err != nil {
		httpx.WriteServiceError(w, "status get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, st)
}
