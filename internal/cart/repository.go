package cart

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"hello-go-backend/internal/errs"
)

// AddItem добавляет товар в корзину, корзину создает при необходимости.
// Повторное добавление увеличивает количество.
func AddItem(ctx context.Context, db *sql.DB, o Owner, productID, qty int) error {
	cartID, err := ensureCart(ctx, db, o)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO cart_items (cart_id, product_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity`,
		cartID, productID, qty)
	return err
}

// GetCart возвращает корзину одним запросом: позиции и итог из одного снимка.
// Пустая корзина: items = [], total = "0.00".
func GetCart(ctx context.Context, db *sql.DB, o Owner) (*Cart, error) {
	cond, arg := o.condition()

	rows, err := db.QueryContext(ctx, `
		SELECT p.id, p.name, p.price::text, ci.quantity,
		       (ci.quantity * p.price)::text,
		       (SUM(ci.quantity * p.price) OVER ())::text
		FROM carts c
		JOIN cart_items ci ON ci.cart_id = c.id
		JOIN products p ON p.id = ci.product_id
		WHERE `+cond+`
		ORDER BY p.id`, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cart := &Cart{Items: []Item{}, Total: "0.00"}

	for rows.Next() {
		var item Item
		var total string
		if err := rows.Scan(&item.ProductID, &item.Name, &item.Price,
			&item.Quantity, &item.Total, &total); err != nil {
			return nil, err
		}
		cart.Items = append(cart.Items, item)
		cart.Total = total
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cart, nil
}

// RemoveItem удаляет товар из корзины пользователя.
// Возвращает false, если такого товара в корзине не было.
func RemoveItem(ctx context.Context, db *sql.DB, o Owner, productID int) (bool, error) {
	cond, arg := o.condition()

	res, err := db.ExecContext(ctx, `
		DELETE FROM cart_items ci
		USING carts c
		WHERE ci.cart_id = c.id
		  AND `+cond+`
		  AND ci.product_id = $2`, arg, productID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func ensureCart(ctx context.Context, q rowQuerier, o Owner) (int, error) {
	var id int
	var err error

	if o.UserID != nil {
		err = q.QueryRowContext(ctx, `
			INSERT INTO carts (user_id) VALUES ($1)
			ON CONFLICT (user_id) DO UPDATE SET updated_at = now()
			RETURNING id`, *o.UserID).Scan(&id)
	} else {
		err = q.QueryRowContext(ctx, `
			INSERT INTO carts (anon_id) VALUES ($1)
			ON CONFLICT (anon_id) DO UPDATE SET updated_at = now()
			RETURNING id`, *o.AnonID).Scan(&id)
	}
	return id, err
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// SetQuantity задаёт количество уже существующей позиции корзины.
// Позиция не создаётся: если её нет, возвращается ErrNotFound.
// Количество не больше текущего остатка товара, иначе ErrOutOfStock.
func SetQuantity(ctx context.Context, db *sql.DB, o Owner, productID, qty int) error {
	cond, arg := o.condition()

	var stock int
	err := db.QueryRowContext(ctx, `
		SELECT p.stock
		FROM carts c
		JOIN cart_items ci ON ci.cart_id = c.id
		JOIN products p ON p.id = ci.product_id
		WHERE `+cond+` AND ci.product_id = $2`, arg, productID).Scan(&stock)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("item %d: %w", productID, errs.ErrNotFound)
	}
	if err != nil {
		return err
	}
	if qty > stock {
		return fmt.Errorf("product %d: %w", productID, errs.ErrOutOfStock)
	}

	_, err = db.ExecContext(ctx, `
		UPDATE cart_items ci SET quantity = $3
		FROM carts c
		WHERE ci.cart_id = c.id AND `+cond+` AND ci.product_id = $2`,
		arg, productID, qty)
	return err
}

// ClearCart удаляет все позиции корзины владельца. Сама корзина остаётся.
func ClearCart(ctx context.Context, db *sql.DB, o Owner) error {
	cond, arg := o.condition()

	_, err := db.ExecContext(ctx, `
		DELETE FROM cart_items ci
		USING carts c
		WHERE ci.cart_id = c.id AND `+cond, arg)
	return err
}
