package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := status.DeleteStatus(h.db, id); err != nil {
		httpx.WriteServiceError(w, "status delete", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
