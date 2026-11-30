package httpx

import (
	"errors"
	"net/http"
	"strconv"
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
