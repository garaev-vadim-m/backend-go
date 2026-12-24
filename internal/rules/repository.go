package rules

import (
	"database/sql"
	"errors"
	"fmt"
	"hello-go-backend/internal/errs"

	"github.com/lib/pq"
)

func GetAllRules(db *sql.DB, limit, offset int, orderBy string) ([]*Rule, error) {
	query := `SELECT id, name, code FROM rules ORDER BY ` + orderBy + ` LIMIT $1 OFFSET $2`

	rows, err := db.Query(query, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	rules := make([]*Rule, 0, limit)

	for rows.Next() {
		rule := Rule{}

		err := rows.Scan(
			&rule.ID,
			&rule.Name,
			&rule.Code,
		)

		if err != nil {
			return nil, err
		}

		rules = append(rules, &rule)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rules, nil
}

func CountRules(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM rules`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func GetRule(db *sql.DB, id int) (*Rule, error) {
	query := `SELECT id, name, code FROM rules WHERE id = $1`

	rule := &Rule{}

	err := db.QueryRow(query, id).Scan(
		&rule.ID,
		&rule.Name,
		&rule.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("rule %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return rule, nil
}

func CreateRule(db *sql.DB, name string, code string) (*Rule, error) {
	query := `
	INSERT INTO rules (name, code)
	VALUES ($1, $2)
	RETURNING id, name, code
	`

	st := &Rule{}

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

func UpdateRule(db *sql.DB, id int, name string, code string) (*Rule, error) {
	query := `
	UPDATE rules
	SET name = $1, code = $2
	WHERE id = $3
	RETURNING id, name, code
	`

	rule := &Rule{}

	err := db.QueryRow(query, name, code, id).Scan(
		&rule.ID,
		&rule.Name,
		&rule.Code,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("rule %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return rule, nil
}

func DeleteRule(db *sql.DB, id int) error {
	result, err := db.Exec(`DELETE FROM rules WHERE id = $1`, id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return fmt.Errorf("rules %d: %w", id, errs.ErrInUse)
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("rule %d: %w", id, errs.ErrNotFound)
	}
	return nil
}

// GetIDByCode возвращает id роли по её code (например, "user").
func GetIDByCode(db *sql.DB, code string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT id FROM rules WHERE code = $1 ORDER BY id LIMIT 1`, code).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("rule %s: %w", code, errs.ErrNotFound)
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}
