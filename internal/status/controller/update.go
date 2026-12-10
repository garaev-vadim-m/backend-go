package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/status"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var req status.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}
	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}
	st, err := status.UpdateStatus(h.db, id, req.Name, req.Code)
	if err != nil {
		httpx.WriteServiceError(w, "status update", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, st)
}
