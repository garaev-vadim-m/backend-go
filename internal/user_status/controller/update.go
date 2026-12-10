package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"hello-go-backend/internal/httpx"
	userstatus "hello-go-backend/internal/user_status"
	"net/http"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var req userstatus.UpdateUserStatusRequest

	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}

	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	st, err := userstatus.UpdateStatus(h.db, id, req.Name, req.Code)
	if err != nil {
		httpx.WriteServiceError(w, "user status update", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, st)
}
