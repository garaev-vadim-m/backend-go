package user

import (
	"database/sql"
	"errors"
	"fmt"

	"hello-go-backend/internal/errs"
	"hello-go-backend/internal/rules"
	userstatus "hello-go-backend/internal/user_status"

	"github.com/lib/pq"
)

const ordersUserFK = "orders_user_id_fkey"

// Общие части SELECT для таблицы users: колонки и JOIN-ы вынесены в
// константы, чтобы list/get/create/update не разъезжались по формату.
// Алиас источника везде один и тот же — u (users, ins CTE или upd CTE).
const userColumns = `
	u.id, u.name, u.surname, u.female, u.email, u.created_at, u.updated_at,
	us.id, us.name, us.code,
	r.id, r.name, r.code`

const userJoins = `
	LEFT JOIN user_status us ON us.id = u.status_id
	LEFT JOIN rules r ON r.id = u.rule_id`

// scanner — общий интерфейс для *sql.Row и *sql.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// scanUser разбирает строку выборки (уже с JOIN-нутым статусом и ролью)
// в модель User. Nullable-колонки берём через sql.Null*, чтобы
// пользователь без статуса/роли не терялся, а получал status: null.
func scanUser(s scanner) (*User, error) {
	u := &User{}

	var statusID sql.NullInt64
	var statusName, statusCode sql.NullString
	var ruleID sql.NullInt64
	var ruleName, ruleCode sql.NullString

	err := s.Scan(
		&u.ID,
		&u.Name,
		&u.Surname,
		&u.Female,
		&u.Email,
		&u.CreatedAt,
		&u.UpdatedAt,
		&statusID,
		&statusName,
		&statusCode,
		&ruleID,
		&ruleName,
		&ruleCode,
	)
	if err != nil {
		return nil, err
	}

	if statusID.Valid {
		u.Status = &userstatus.UserStatus{
			ID:   int(statusID.Int64),
			Name: statusName.String,
			Code: statusCode.String,
		}
	}

	if ruleID.Valid {
		u.Rule = &rules.Rule{
			ID:   int(ruleID.Int64),
			Name: ruleName.String,
			Code: ruleCode.String,
		}
	}

	return u, nil
}

// GetUser возвращает пользователя по id вместе со статусом и ролью.
func GetUser(db *sql.DB, id int) (*User, error) {
	query := `SELECT` + userColumns + ` FROM users u` + userJoins + ` WHERE u.id = $1`

	u, err := scanUser(db.QueryRow(query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return u, nil
}

// GetAllUsers получает страницу пользователей из БД вместе со статусом и ролью.
func GetAllUsers(db *sql.DB, limit, offset int, orderBy string) ([]*User, error) {
	query := `SELECT` + userColumns + ` FROM users u` + userJoins +
		` ORDER BY ` + orderBy + ` LIMIT $1 OFFSET $2`

	rows, err := db.Query(query, limit, offset) // Query() возвращает несколько строк
	if err != nil {
		return nil, err
	}
	defer rows.Close() // не забываем закрыть

	users := make([]*User, 0, limit)

	// Итерируемся по всем строкам
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		// Добавляем пользователя в слайс
		users = append(users, u)
	}

	// Проверяем была ли ошибка при итерации
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func CountUsers(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// ordersUserFK — имя внешнего ключа orders.user_id, см. \d orders.

func DeleteUser(db *sql.DB, id int) error {
	result, err := db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" && pqErr.Constraint == ordersUserFK {
			return fmt.Errorf("user %d: %w", id, errs.ErrInUse)
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("user %d: %w", id, errs.ErrNotFound)
	}
	return nil
}

func CreateUser(db *sql.DB, name string, surname *string, female *string, email *string, password *string, statusID *int, ruleID *int) (*User, error) {
	query := `
	WITH ins AS (
		INSERT INTO users (name, surname, female, email, password, status_id, rule_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, name, surname, female, email, created_at, updated_at, status_id, rule_id
	)
	SELECT` + userColumns + ` FROM ins u` + userJoins

	u, err := scanUser(db.QueryRow(query, name, surname, female, email, password, statusID, ruleID))
	if err != nil {
		return nil, err
	}
	return u, nil
}

func UpdateUser(db *sql.DB, id int, name string, surname *string, female *string, email *string, password *string, statusID *int, ruleID *int) (*User, error) {
	query := `
	WITH upd AS (
		UPDATE users
		SET name = $1, surname = $2, female = $3, email = $4,
    		password = COALESCE(NULLIF($5, ''), password),
     		status_id = $6, rule_id = $7, updated_at = now()
		WHERE id = $8
		RETURNING id, name, surname, female, email, created_at, updated_at, status_id, rule_id
	)
	SELECT` + userColumns + ` FROM upd u` + userJoins

	u, err := scanUser(db.QueryRow(query, name, surname, female, email, password, statusID, ruleID, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}
	return u, nil
}

func GetUserPasswordByEmail(db *sql.DB, email string) (int, string, error) {
	var id int
	var pwd sql.NullString

	err := db.QueryRow(`SELECT id, password FROM users WHERE lower(email) = lower($1)`, email).Scan(&id, &pwd)
	if err == sql.ErrNoRows || (err == nil && !pwd.Valid) {
		return 0, "", fmt.Errorf("user %s: %w", email, errs.ErrNotFound)
	}
	if err != nil {
		return 0, "", err
	}

	return id, pwd.String, nil
}

// SetPasswordHash записывает bcrypt-хеш пароля пользователя.
func SetPasswordHash(db *sql.DB, id int, hash string) error {
	_, err := db.Exec(`UPDATE users SET password = $1 WHERE id = $2`, hash, id)
	return err
}
