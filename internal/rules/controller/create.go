package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/rules"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}

	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	rule, err := rules.CreateRule(h.db, req.Name, req.Code)
	if err != nil {
		httpx.WriteServiceError(w, "rules create", err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, rule)
}
