package controller

import (
	"database/sql"
	"net/http"

	"hello-go-backend/internal/middleware"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func scopeUserID(r *http.Request) *int {
	me, ok := middleware.IdentityFromContext(r.Context())
	if ok && me.Role != "admin" {
		id := me.ID
		return &id
	}
	return nil
}
