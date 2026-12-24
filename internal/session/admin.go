package session

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hello-go-backend/internal/errs"
)

type AdminSession struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	UserName    string     `json:"user_name"`
	UserEmail   *string    `json:"user_email"`
	TokenPrefix string     `json:"token_prefix"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   time.Time  `json:"expires_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
	Active      bool       `json:"active"`
}

const adminSessionColumns = `
	s.id, s.user_id, u.name, u.email, LEFT(s.token_hash, 12),
	s.created_at, s.expires_at, s.revoked_at,
	(s.revoked_at IS NULL AND s.expires_at > now())`

func scanAdminSession(s scanner) (*AdminSession, error) {
	item := &AdminSession{}
	if err := s.Scan(
		&item.ID,
		&item.UserID,
		&item.UserName,
		&item.UserEmail,
		&item.TokenPrefix,
		&item.CreatedAt,
		&item.ExpiresAt,
		&item.RevokedAt,
		&item.Active,
	); err != nil {
		return nil, err
	}
	return item, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func GetAllSessions(db *sql.DB, limit, offset int, orderBy string) ([]*AdminSession, error) {
	rows, err := db.Query(`
		SELECT` + adminSessionColumns + `
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		ORDER BY ` + orderBy + `
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := make([]*AdminSession, 0, limit)
	for rows.Next() {
		item, err := scanAdminSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, item)
	}
	return sessions, rows.Err()
}

func CountSessions(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func GetSession(db *sql.DB, id int) (*AdminSession, error) {
	item, err := scanAdminSession(db.QueryRow(`
		SELECT`+adminSessionColumns+`
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("session %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}
