package controller

import (
	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
	"net/http"
)

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err = userstatus.DeleteStatus(h.db, id); err != nil {
		httpx.WriteServiceError(w, "user status delete", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
