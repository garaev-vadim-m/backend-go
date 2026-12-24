package controller

import (
	"errors"
	"strings"

	"github.com/lib/pq"
)

// normalizeEmail приводит почту к виду trim + lower. Пустая строка становится nil.
func normalizeEmail(raw *string) *string {
	if raw == nil {
		return nil
	}
	v := strings.ToLower(strings.TrimSpace(*raw))
	if v == "" {
		return nil
	}
	return &v
}

// validateUser проверяет обязательные поля для создания и обновления.
// Почту принимаем уже нормализованной.
func validateUser(name string, email *string, statusID, ruleID *int) error {
	if name == "" {
		return errors.New("name is required")
	}
	if email == nil {
		return errors.New("email is required")
	}
	if !strings.Contains(*email, "@") {
		return errors.New("email is invalid")
	}
	if statusID == nil {
		return errors.New("status_id is required")
	}
	if ruleID == nil {
		return errors.New("rule_id is required")
	}
	return nil
}

// isDuplicate сообщает, что нарушен уникальный ключ (в нашем случае email).
func isDuplicate(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
