package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

type Page struct {
	Limit  int
	Offset int
}

// ParsePage читает ?limit= и ?offset=.
// Некорректные значения (не число, limit <= 0, offset < 0) дают ошибку.
// limit больше MaxLimit обрезается до MaxLimit.

func ParsePage(r *http.Request) (Page, error) {
	p := Page{Limit: DefaultLimit}
	q := r.URL.Query()

	s := q.Get("limit")
	if s == "" {
		s = q.Get("Limit")
	}
	if s != "" {
		n, err := strconv.Atoi(s)

		if err != nil || n <= 0 {
			return Page{}, errors.New("limit must be a positive integer")
		}

		if n > MaxLimit {
			n = MaxLimit
		}

		p.Limit = n
	}

	if s := q.Get("offset"); s != "" {
		n, err := strconv.Atoi(s)

		if err != nil || n < 0 {
			return Page{}, errors.New("offset must be a non-negative integer")
		}

		p.Offset = n
	}

	return p, nil
}

// ParseSort проверяет ?sort= и ?order= по белому списку колонок.
// Возвращает безопасную строку для ORDER BY (ключ всегда из columns).
func ParseSort(r *http.Request, columns map[string]string, defaultKey string) (string, error) {
	key := r.URL.Query().Get("sort")
	if key == "" {
		key = defaultKey
	}
	expr, ok := columns[key]
	if !ok {
		return "", fmt.Errorf("invalid sort field: %s", key)
	}

	dir := strings.ToLower(r.URL.Query().Get("order"))
	switch dir {
	case "", "asc":
		dir = "ASC"
	case "desc":
		dir = "DESC"
	default:
		return "", fmt.Errorf("invalid sort order: %s", dir)
	}

	return expr + " " + dir, nil
}

type ListQuery struct {
	Limit   int
	Offset  int
	OrderBy string
}

func ParseList(r *http.Request, columns map[string]string, defaultKey string) (ListQuery, error) {
	page, err := ParsePage(r)
	if err != nil {
		return ListQuery{}, err
	}
	orderBy, err := ParseSort(r, columns, defaultKey)
	if err != nil {
		return ListQuery{}, err
	}
	return ListQuery{Limit: page.Limit, Offset: page.Offset, OrderBy: orderBy}, nil
}

// WriteJSONWithTotal отдаёт список и общее количество строк до пагинации
// в заголовке X-Total-Count.
func WriteJSONWithTotal(w http.ResponseWriter, status int, v any, total int) {
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	WriteJSON(w, status, v)
}
