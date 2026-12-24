package controller

import (
	"database/sql"
	"time"

	"hello-go-backend/internal/ratelimit"
)

const (
	loginMaxPerEmail = 5
	loginMaxPerIP    = 50
	loginWindow      = 15 * time.Minute
)

type Handler struct {
	db           *sql.DB
	cookieSecure bool
	byEmail      *ratelimit.Limiter
	byIP         *ratelimit.Limiter
}

func NewHandler(db *sql.DB, cookieSecure bool) *Handler {
	return &Handler{
		db:           db,
		cookieSecure: cookieSecure,
		byEmail:      ratelimit.New(db, loginMaxPerEmail, loginWindow),
		byIP:         ratelimit.New(db, loginMaxPerIP, loginWindow),
	}
}
