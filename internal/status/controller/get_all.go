package controller

import (
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	statuses, err := status.GetAllStatus(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "status get all", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, statuses)
}
