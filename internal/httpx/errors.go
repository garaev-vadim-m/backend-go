package httpx

import (
	"errors"
	"hello-go-backend/internal/errs"
	"log"
	"net/http"

	"github.com/lib/pq"
)

func hasPQCode(err error, code string) bool {
	var pqErr *pq.Error

	return errors.As(err, &pqErr) && string(pqErr.Code) == code
}

// WriteServiceError выбирает HTTP-статус по типу ошибки.
// Ошибки из errs формируют наши репозитории, их текст безопасен и уходит клиенту.
// Ошибки драйвера БД и неизвестные ошибки клиенту не показываем: в ответе общая
// фраза, детали пишем в лог.
// op — короткое имя операции для лога, например "product update".
func WriteServiceError(w http.ResponseWriter, op string, err error) {
	switch {
	case errors.Is(err, errs.ErrNotFound):
		WriteError(w, http.StatusNotFound, err)

	case errors.Is(err, errs.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, errors.New("not logged in"))

	case errors.Is(err, errs.ErrInUse), errors.Is(err, errs.ErrOutOfStock):
		WriteError(w, http.StatusConflict, err)

	case errors.Is(err, errs.ErrEmptyCart):
		WriteError(w, http.StatusBadRequest, err)

	case hasPQCode(err, "23505"):
		WriteError(w, http.StatusConflict, errors.New("resource already exists"))

	case hasPQCode(err, "23503"):
		WriteError(w, http.StatusBadRequest, errors.New("referenced entity does not exist"))
	case hasPQCode(err, "22P02"):
		WriteError(w, http.StatusBadRequest, errors.New("invalid value format"))

	default:
		log.Printf("%s: %v", op, err)
		WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
	}
}
