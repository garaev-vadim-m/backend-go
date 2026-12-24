package controller

import (
	"errors"
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/middleware"
	"hello-go-backend/internal/user"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	me, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, errors.New("not logged in"))
		return
	}

	// Чужой профиль для не-админа отдаём как «не найден»: не раскрываем,
	// что такая запись существует.
	if me.Role != "admin" && me.ID != id {
		httpx.WriteError(w, http.StatusNotFound, errors.New("user not found"))
		return
	}

	u, err := user.GetUser(h.db, id)
	if err != nil {
		httpx.WriteServiceError(w, "user get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, u)
}
