package errs

import "errors"

// ErrNotFound означает, что сущность не найдена. Репозитории оборачивают её
// через %w, контроллеры проверяют через errors.Is и выбирают код 404.
var ErrNotFound = errors.New("not found")

var ErrUnauthorized = errors.New("unauthorized")

var (
	ErrOutOfStock = errors.New("out of stock")
	ErrEmptyCart  = errors.New("cart is empty")
)

var ErrInUse = errors.New("resource is in use")
