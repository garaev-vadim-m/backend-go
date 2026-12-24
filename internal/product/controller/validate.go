package controller

import (
	"errors"
	"regexp"
)

// pricePattern: до 8 цифр целой части и до 2 знаков после точки,
// соответствует numeric(10,2) в БД.
var pricePattern = regexp.MustCompile(`^\d{1,8}(\.\d{1,2})?$`)

// maxStock совпадает с пределом integer в PostgreSQL.
const maxStock = 2147483647

// validateProduct проверяет обязательные поля товара.
// Используется и при создании, и при обновлении: оба требуют полный объект.
func validateProduct(price string, stock *int) error {
	if price == "" || stock == nil {
		return errors.New("price and stock are required")
	}
	if !pricePattern.MatchString(price) {
		return errors.New("price must be a number with up to 2 decimals (max 99999999.99)")
	}
	if *stock < 0 || *stock > maxStock {
		return errors.New("stock must be between 0 and 2147483647")
	}
	return nil
}
