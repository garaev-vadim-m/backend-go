package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req userstatus.CreateUserStatusRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}

	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	st, err := userstatus.CreateStatus(h.db, req.Name, req.Code)
	if err != nil {
		httpx.WriteServiceError(w, "user status create", err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, st)
}
