package controller

import (
	"errors"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
	"log"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	statuses, err := status.GetAllStatus(h.db)
	if err != nil {
		log.Printf("status get all: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, statuses)
}
