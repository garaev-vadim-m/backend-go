package cart

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hello-go-backend/internal/errs"
)

type AdminCartItem struct {
	CartID      int    `json:"cart_id"`
	ProductID   int    `json:"product_id"`
	ProductName string `json:"product_name"`
	Quantity    int    `json:"quantity"`
	Price       string `json:"price"`
	Total       string `json:"total"`
}

type AdminCart struct {
	ID        int             `json:"id"`
	UserID    *int            `json:"user_id"`
	UserName  *string         `json:"user_name"`
	UserEmail *string         `json:"user_email"`
	AnonID    *string         `json:"anon_id"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Items     []AdminCartItem `json:"items,omitempty"`
}

const adminCartColumns = `
	c.id, c.user_id, u.name, u.email, c.anon_id, c.created_at, c.updated_at`

const adminCartItemColumns = `
	ci.cart_id, ci.product_id, p.name, ci.quantity, p.price::text, (ci.quantity * p.price)::text`

type adminScanner interface {
	Scan(dest ...any) error
}

func scanAdminCart(s adminScanner) (*AdminCart, error) {
	c := &AdminCart{}
	if err := s.Scan(
		&c.ID,
		&c.UserID,
		&c.UserName,
		&c.UserEmail,
		&c.AnonID,
		&c.CreatedAt,
		&c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return c, nil
}

func scanAdminCartItem(s adminScanner) (*AdminCartItem, error) {
	i := &AdminCartItem{}
	if err := s.Scan(
		&i.CartID,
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

func GetAllCarts(db *sql.DB) ([]*AdminCart, error) {
	rows, err := db.Query(`
		SELECT` + adminCartColumns + `
		FROM carts c
		LEFT JOIN users u ON u.id = c.user_id
		ORDER BY c.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	carts := make([]*AdminCart, 0)
	for rows.Next() {
		c, err := scanAdminCart(rows)
		if err != nil {
			return nil, err
		}
		carts = append(carts, c)
	}
	return carts, rows.Err()
}

func GetCartByID(db *sql.DB, id int) (*AdminCart, error) {
	c, err := scanAdminCart(db.QueryRow(`
		SELECT`+adminCartColumns+`
		FROM carts c
		LEFT JOIN users u ON u.id = c.user_id
		WHERE c.id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("cart %d: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT`+adminCartItemColumns+`
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = $1
		ORDER BY ci.product_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	c.Items = make([]AdminCartItem, 0)
	for rows.Next() {
		item, err := scanAdminCartItem(rows)
		if err != nil {
			return nil, err
		}
		c.Items = append(c.Items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return c, nil
}

func GetAllCartItems(db *sql.DB) ([]*AdminCartItem, error) {
	rows, err := db.Query(`
		SELECT` + adminCartItemColumns + `
		FROM cart_items ci
		JOIN carts c ON c.id = ci.cart_id
		JOIN products p ON p.id = ci.product_id
		ORDER BY ci.cart_id DESC, ci.product_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*AdminCartItem, 0)
	for rows.Next() {
		item, err := scanAdminCartItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
