package controller

import (
	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	user_statuses, err := userstatus.GetAllStatus(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "rules get all", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user_statuses)
}
