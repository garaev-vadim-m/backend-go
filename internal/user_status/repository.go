package userstatus

import (
	"database/sql"
	"errors"
	"fmt"
	"hello-go-backend/internal/errs"

	"github.com/lib/pq"
)

const usersStatusFK = "users_status_id_fkey"

func GetAllStatus(db *sql.DB, limit, offset int, orderBy string) ([]*UserStatus, error) {
	query := `SELECT id, name, code FROM user_status ORDER BY ` + orderBy + ` LIMIT $1 OFFSET $2`

	rows, err := db.Query(query, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	user_statuses := make([]*UserStatus, 0, limit)

	for rows.Next() {
		user_status := UserStatus{}

		err := rows.Scan(
			&user_status.ID,
			&user_status.Name,
			&user_status.Code,
		)

		if err != nil {
			return nil, err
		}

		user_statuses = append(user_statuses, &user_status)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return user_statuses, nil
}

func CountStatus(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM user_status`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func GetStatus(db *sql.DB, id int) (*UserStatus, error) {
	query := `SELECT id, name, code FROM user_status WHERE id = $1`

	status := &UserStatus{}
	err := db.QueryRow(query, id).Scan(
		&status.ID,
		&status.Name,
		&status.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user status %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return status, nil
}

func CreateStatus(db *sql.DB, name string, code string) (*UserStatus, error) {
	query := `
	INSERT INTO user_status (name, code)
	VALUES ($1, $2)
	RETURNING id, name, code
	`

	st := &UserStatus{}
	err := db.QueryRow(query, name, code).Scan(
		&st.ID,
		&st.Name,
		&st.Code,
	)

	if err != nil {
		return nil, err
	}

	return st, nil
}

func DeleteStatus(db *sql.DB, id int) error {
	result, err := db.Exec(`DELETE FROM user_status WHERE id = $1`, id)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" && pqErr.Constraint == usersStatusFK {
			return fmt.Errorf("user status %d: %w", id, errs.ErrInUse)
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user status %d: %w", id, errs.ErrNotFound)
	}
	return nil
}

func UpdateStatus(db *sql.DB, id int, name string, code string) (*UserStatus, error) {
	query := `
	UPDATE user_status
	SET name = $1, code = $2
	WHERE id = $3
	RETURNING id, name, code
	`

	status := &UserStatus{}

	err := db.QueryRow(query, name, code, id).Scan(
		&status.ID,
		&status.Name,
		&status.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user status %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return status, nil
}
