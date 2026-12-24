package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/user"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := user.DeleteUser(h.db, id); err != nil {
		httpx.WriteServiceError(w, "user delete", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
