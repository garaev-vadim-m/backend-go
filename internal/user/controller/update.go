package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"hello-go-backend/internal/auth"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/user"
	"log"
	"net/http"
	"strings"

	"github.com/lib/pq"
)

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	var req user.UpdateUserRequest

	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
		return
	}

	if req.Name == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	passwordHash, err := auth.HashOptional(req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrWeakPassword) {
			httpx.WriteError(w, http.StatusBadRequest, err)
			return
		}
		log.Printf("user create hash: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	var email *string
	if req.Email != nil {
		normalized := strings.ToLower(strings.TrimSpace(*req.Email))
		if normalized != "" {
			email = &normalized
		}
	}

	u, err := user.UpdateUser(h.db, id, req.Name, req.Surname, req.Female, email, passwordHash, req.StatusID, req.RuleID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			httpx.WriteError(w, http.StatusConflict, errors.New("email already registered"))
			return
		}
		httpx.WriteServiceError(w, "user update", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, u)
}
