package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/user"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := user.GetAllUsers(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "user get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, users)
}
