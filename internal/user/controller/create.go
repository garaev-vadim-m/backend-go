package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"hello-go-backend/internal/auth"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/user"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req user.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}

	email := normalizeEmail(req.Email)
	if err := validateUser(req.Name, email, req.StatusID, req.RuleID); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}
	if req.Password == nil || *req.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("password is required"))
		return
	}

	passwordHash, err := auth.HashOptional(req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrWeakPassword) {
			httpx.WriteError(w, http.StatusBadRequest, err)
			return
		}
		httpx.WriteServiceError(w, "user create hash", err)
		return
	}

	u, err := user.CreateUser(h.db, req.Name, req.Surname, req.Female, email, passwordHash, req.StatusID, req.RuleID)
	if err != nil {
		if isDuplicate(err) {
			httpx.WriteError(w, http.StatusConflict, errors.New("email already registered"))
			return
		}
		httpx.WriteServiceError(w, "user create", err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, u)
}
