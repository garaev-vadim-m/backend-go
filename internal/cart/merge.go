package cart

import (
	"context"
	"database/sql"
	"errors"
)

// MergeAnon переносит гостевую корзину anonID в корзину пользователя userID.
// Все шаги в одной транзакции: либо всё, либо ничего.
// Возвращает число позиций, которые изменены из-за stock (срезано или отброшено).

func MergeAnon(ctx context.Context, db *sql.DB, userID int, anonID string) (int, error) {
	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return 0, err
	}

	defer tx.Rollback()

	// FOR UPDATE: параллельное добавление в гостевую корзину дождётся коммита.
	var anonCartID int

	err = tx.QueryRowContext(ctx,
		`SELECT id FROM carts WHERE anon_id = $1 FOR UPDATE`, anonID).Scan(&anonCartID)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	userCartID, err := ensureCart(ctx, tx, Owner{UserID: &userID})

	if err != nil {
		return 0, err
	}

	// Считаем позиции, которые не перенесутся целиком: товара нет в наличии
	// или сумма превысит stock. Считаем до вставки, пока корзина пользователя прежняя.
	var adjusted int
	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM cart_items ai
		JOIN products p ON p.id = ai.product_id
		LEFT JOIN cart_items ui ON ui.cart_id = $2 AND ui.product_id = ai.product_id
		WHERE ai.cart_id = $1
		  AND (p.stock = 0 OR COALESCE(ui.quantity, 0) + ai.quantity > p.stock)`,
		anonCartID, userCartID).Scan(&adjusted)

	if err != nil {
		return 0, err
	}

	// Переносим с ограничением по stock. Товары с нулевым остатком пропускаем.
	// При конфликте количества складываются, но не выше текущего stock.
	_, err = tx.ExecContext(ctx, `
		INSERT INTO cart_items (cart_id, product_id, quantity)
		SELECT $1, ai.product_id, LEAST(ai.quantity, p.stock)
		FROM cart_items ai
		JOIN products p ON p.id = ai.product_id
		WHERE ai.cart_id = $2 AND p.stock > 0
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = LEAST(
			cart_items.quantity + EXCLUDED.quantity,
			(SELECT stock FROM products WHERE id = EXCLUDED.product_id))`,
		userCartID, anonCartID)
	if err != nil {
		return 0, err
	}

	// Гостевая корзина больше не нужна. Её позиции удалятся каскадом.
	if _, err := tx.ExecContext(ctx, `DELETE FROM carts WHERE id = $1`, anonCartID); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return adjusted, nil
}
