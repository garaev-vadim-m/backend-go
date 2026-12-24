package ratelimit

import (
	"context"
	"database/sql"
	"time"
)

// Limiter считает неудачные попытки по ключу в окне фиксированной длины.
// Счётчики в Postgres, поэтому переживают перезапуск приложения.
type Limiter struct {
	db     *sql.DB
	max    int
	window time.Duration
}

func New(db *sql.DB, max int, window time.Duration) *Limiter {
	return &Limiter{db: db, max: max, window: window}
}

// Blocked возвращает true и время до снятия блокировки, если лимит достигнут.
// Время берём из базы (now()), как и в Fail, чтобы часы приложения не влияли на окно.
func (l *Limiter) Blocked(ctx context.Context, key string) (bool, time.Duration, error) {
	var failures int
	var remainSec float64

	err := l.db.QueryRowContext(ctx, `
		SELECT failures,
		       EXTRACT(EPOCH FROM (window_start + make_interval(secs => $2) - now()))
		FROM login_attempts
		WHERE key = $1`,
		key, l.window.Seconds(),
	).Scan(&failures, &remainSec)
	if err == sql.ErrNoRows {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}

	// Окно истекло или порог не достигнут: вход разрешён.
	// Сам счётчик сбросится при следующем Fail.
	if remainSec <= 0 || failures < l.max {
		return false, 0, nil
	}
	return true, time.Duration(remainSec * float64(time.Second)), nil
}

// Fail засчитывает неудачную попытку. Если окно истекло, счётчик начинается заново.
func (l *Limiter) Fail(ctx context.Context, key string) error {
	_, err := l.db.ExecContext(ctx, `
		INSERT INTO login_attempts (key, failures, window_start)
		VALUES ($1, 1, now())
		ON CONFLICT (key) DO UPDATE SET
			failures = CASE
				WHEN login_attempts.window_start < now() - make_interval(secs => $2)
				THEN 1 ELSE login_attempts.failures + 1 END,
			window_start = CASE
				WHEN login_attempts.window_start < now() - make_interval(secs => $2)
				THEN now() ELSE login_attempts.window_start END`,
		key, l.window.Seconds())
	return err
}

// Reset снимает счётчик после успешного входа.
func (l *Limiter) Reset(ctx context.Context, key string) error {
	_, err := l.db.ExecContext(ctx, `DELETE FROM login_attempts WHERE key = $1`, key)
	return err
}

// Cleanup удаляет счётчики, окно которых истекло больше olderThan назад.
// Счётчики — временное состояние лимитов, историей не являются.
func (l *Limiter) Cleanup(ctx context.Context, olderThan time.Duration) (int64, error) {
	res, err := l.db.ExecContext(ctx, `
		DELETE FROM login_attempts
		WHERE window_start < now() - make_interval(secs => $1)`,
		olderThan.Seconds())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
