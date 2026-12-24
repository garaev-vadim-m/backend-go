package status

import (
	"database/sql"
	"errors"
	"fmt"
	"hello-go-backend/internal/errs"

	"github.com/lib/pq"
)

func GetAllStatus(db *sql.DB, limit, offset int, orderBy string) ([]*Status, error) {
	query := `SELECT id, name, code FROM status ORDER BY ` + orderBy + ` LIMIT $1 OFFSET $2`

	rows, err := db.Query(query, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	statuses := make([]*Status, 0, limit)

	for rows.Next() {
		status := Status{}

		err := rows.Scan(
			&status.ID,
			&status.Name,
			&status.Code,
		)

		if err != nil {
			return nil, err
		}

		statuses = append(statuses, &status)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return statuses, nil
}

func CountStatus(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM status`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func GetStatus(db *sql.DB, id int) (*Status, error) {
	query := `SELECT id, name, code FROM status WHERE id = $1`

	status := &Status{}
	err := db.QueryRow(query, id).Scan(
		&status.ID,
		&status.Name,
		&status.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("status %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return status, nil
}

func CreateStatus(db *sql.DB, name string, code string) (*Status, error) {
	query := `
	INSERT INTO status (name, code)
	VALUES ($1, $2)
	RETURNING id, name, code
	`

	st := &Status{}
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
	result, err := db.Exec(`DELETE FROM status WHERE id = $1`, id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return fmt.Errorf("status %d: %w", id, errs.ErrInUse)
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("status %d: %w", id, errs.ErrNotFound)
	}
	return nil
}

func UpdateStatus(db *sql.DB, id int, name string, code string) (*Status, error) {
	query := `
	UPDATE status
	SET name = $1, code = $2
	WHERE id = $3
	RETURNING id, name, code
	`

	status := &Status{}

	err := db.QueryRow(query, name, code, id).Scan(
		&status.ID,
		&status.Name,
		&status.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("status %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return status, nil
}
