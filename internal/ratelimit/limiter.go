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
func (l *Limiter) Blocked(ctx context.Context, key string) (bool, time.Duration, error) {
	var failures int
	var windowStart time.Time

	err := l.db.QueryRowContext(ctx,
		`SELECT failures, window_start FROM login_attempts WHERE key = $1`, key,
	).Scan(&failures, &windowStart)
	if err == sql.ErrNoRows {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}

	end := windowStart.Add(l.window)
	if time.Now().After(end) || failures < l.max {
		return false, 0, nil
	}
	return true, time.Until(end), nil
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
