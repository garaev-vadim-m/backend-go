package product

import (
	"database/sql"
	"errors"
	"fmt"

	"hello-go-backend/internal/errs"
	"hello-go-backend/internal/status"

	"github.com/lib/pq"
)

// Общие части SELECT: колонки и JOIN в одном месте.
// Алиасы везде одинаковые: p (products) и st (status).
const productColumns = `
	p.id, p.name, p.description,
	st.id, st.name, st.code,
	p.price::text, p.stock`

const productJoins = `
	LEFT JOIN status st ON st.id = p.status_id`

const orderItemsProductFK = "order_items_product_id_fkey"

type scanner interface {
	Scan(dest ...any) error
}

// scanProduct разбирает строку (с JOIN-нутым статусом) в Product.
// Если статуса нет, status_id и status остаются nil.
func scanProduct(s scanner) (*Product, error) {
	p := &Product{}

	var statusID sql.NullInt64
	var statusName, statusCode sql.NullString

	err := s.Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&statusID,
		&statusName,
		&statusCode,
		&p.Price,
		&p.Stock,
	)
	if err != nil {
		return nil, err
	}

	if statusID.Valid {
		id := int(statusID.Int64)
		p.Status = &status.Status{
			ID:   id,
			Name: statusName.String,
			Code: statusCode.String,
		}
	}

	return p, nil
}

// GetAllProduct возвращает страницу товаров с заданной сортировкой.
func GetAllProduct(db *sql.DB, limit, offset int, orderBy string) ([]*Product, error) {
	query := `SELECT` + productColumns + ` FROM products p` + productJoins + `
		ORDER BY ` + orderBy + `
		LIMIT $1 OFFSET $2`

	rows, err := db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Пустой слайс, а не nil: иначе при пустой странице будет "null".
	products := make([]*Product, 0, limit)

	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func CountProduct(db *sql.DB) (int, error) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM products`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func GetProduct(db *sql.DB, id int) (*Product, error) {
	query := `SELECT` + productColumns + ` FROM products p` + productJoins + ` WHERE p.id = $1`

	p, err := scanProduct(db.QueryRow(query, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return p, nil
}

func CreateProduct(db *sql.DB, name string, description *string, statusId *int, price string, stock int) (*Product, error) {
	// RETURNING не умеет JOIN, поэтому вставляем в CTE и джойним его.
	query := `
	WITH ins AS (
		INSERT INTO products (name, description, status_id, price, stock)
		VALUES ($1, $2, $3, $4::numeric, $5::int)
		RETURNING id, name, description, status_id, price, stock
	)
	SELECT` + productColumns + ` FROM ins p` + productJoins

	p, err := scanProduct(db.QueryRow(query, name, description, statusId, price, stock))
	if err != nil {
		return nil, err
	}

	return p, nil
}

func UpdateProduct(db *sql.DB, id int, name string, description *string, statusId *int, price string, stock int) (*Product, error) {
	query := `
	WITH upd AS (
		UPDATE products
		SET name = $1, description = $2, status_id = $3, price = $4::numeric, stock = $5::int
		WHERE id = $6
		RETURNING id, name, description, status_id, price, stock
	)
	SELECT` + productColumns + ` FROM upd p` + productJoins

	p, err := scanProduct(db.QueryRow(query, name, description, statusId, price, stock, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("product %d: %w", id, errs.ErrNotFound)
		}
		return nil, err
	}

	return p, nil
}

func DeleteProduct(db *sql.DB, id int) error {
	result, err := db.Exec(`DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" && pqErr.Constraint == orderItemsProductFK {
			return fmt.Errorf("product %d: %w", id, errs.ErrInUse)
		}
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("product %d: %w", id, errs.ErrNotFound)
	}
	return nil
}
