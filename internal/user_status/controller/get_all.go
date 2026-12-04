package controller

import (
	"errors"
	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
	"log"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	user_statuses, err := userstatus.GetAllStatus(h.db)
	if err != nil {
		log.Printf("user statuses get all: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user_statuses)
}
