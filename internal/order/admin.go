package order

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hello-go-backend/internal/errs"
)

type OrderItem struct {
	OrderID     int    `json:"order_id"`
	ProductID   int    `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
	Price       string `json:"price"`
	Total       string `json:"total"`
}

type AdminOrder struct {
	ID        int          `json:"id"`
	UserID    int          `json:"user_id"`
	UserName  string       `json:"user_name"`
	UserEmail *string      `json:"user_email"`
	Status    string       `json:"status"`
	Total     string       `json:"total"`
	CreatedAt time.Time    `json:"created_at"`
	Items     []OrderItem  `json:"items,omitempty"`
}

const adminOrderColumns = `
	o.id, o.user_id, u.name, u.email, o.status, o.total::text, o.created_at`

const orderItemColumns = `
	oi.order_id, oi.product_id, p.name, oi.quantity, oi.price::text, (oi.quantity * oi.price)::text`

type scanner interface {
	Scan(dest ...any) error
}

func scanAdminOrder(s scanner) (*AdminOrder, error) {
	o := &AdminOrder{}
	if err := s.Scan(
		&o.ID,
		&o.UserID,
		&o.UserName,
		&o.UserEmail,
		&o.Status,
		&o.Total,
		&o.CreatedAt,
	); err != nil {
		return nil, err
	}
	return o, nil
}

func scanOrderItem(s scanner) (*OrderItem, error) {
	i := &OrderItem{}
	if err := s.Scan(
		&i.OrderID,
		&i.ProductID,
		&i.ProductName,
		&i.Quantity,
		&i.Price,
		&i.Total,
	); err != nil {
		return nil, err
	}
	return i, nil
}

func GetAllOrders(db *sql.DB, userID *int, limit, offset int, orderBy string) ([]*AdminOrder, error) {
	rows, err := db.Query(`
		SELECT`+adminOrderColumns+`
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE ($1::int IS NULL OR o.user_id = $1)
		ORDER BY `+orderBy+`
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]*AdminOrder, 0, limit)
	for rows.Next() {
		o, err := scanAdminOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func CountOrders(db *sql.DB, userID *int) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM orders o
		WHERE ($1::int IS NULL OR o.user_id = $1)`, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetOrder(db *sql.DB, id int, userID *int) (*AdminOrder, error) {
	o, err := scanAdminOrder(db.QueryRow(`
		SELECT`+adminOrderColumns+`
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE o.id = $1 AND ($2::int IS NULL OR o.user_id = $2)`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("order %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT`+orderItemColumns+`
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = $1
		ORDER BY oi.product_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	o.Items = make([]OrderItem, 0)
	for rows.Next() {
		item, err := scanOrderItem(rows)
		if err != nil {
			return nil, err
		}
		o.Items = append(o.Items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return o, nil
}

func GetAllOrderItems(db *sql.DB, userID *int, limit, offset int, orderBy string) ([]*OrderItem, error) {
	rows, err := db.Query(`
		SELECT`+orderItemColumns+`
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		JOIN products p ON p.id = oi.product_id
		WHERE ($1::int IS NULL OR o.user_id = $1)
		ORDER BY `+orderBy+`
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*OrderItem, 0, limit)
	for rows.Next() {
		item, err := scanOrderItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func CountOrderItems(db *sql.DB, userID *int) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE ($1::int IS NULL OR o.user_id = $1)`, userID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
