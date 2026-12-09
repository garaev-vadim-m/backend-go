package controller

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"hello-go-backend/internal/auth"
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/errs"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/session"
	"hello-go-backend/internal/user"
	"log"
	"net/http"
	"strings"
)

// dummyHash считается один раз при старте. Нужен, чтобы ветка «нет пользователя»
// тратила столько же времени, сколько ветка с реальным bcrypt-хешем.
var dummyHash = func() string {
	h, err := auth.HashPassword("dummy-password-for-timing")
	if err != nil {
		panic(err)
	}
	return h
}()

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("invalid JSON"))
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Email == "" || req.Password == "" {
		httpx.WriteError(w, http.StatusBadRequest, errors.New("email and password are required"))
		return
	}

	id, stored, err := user.GetUserPasswordByEmail(h.db, req.Email)
	if errors.Is(err, errs.ErrNotFound) {
		// Нет пользователя или у него нет пароля. Тратим время на сравнение,
		// чтобы ответ не различался по скорости с веткой «неверный пароль».
		auth.CheckPassword(dummyHash, req.Password)
		httpx.WriteError(w, http.StatusUnauthorized, errors.New("invalid credentials"))
		return
	}
	if err != nil {
		log.Printf("user login: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	// legacy: открытые пароли до перехода на bcrypt. Удалить после миграции паролей (A2).
	if !auth.CheckPassword(stored, req.Password) &&
		subtle.ConstantTimeCompare([]byte(stored), []byte(req.Password)) != 1 {
		httpx.WriteError(w, http.StatusUnauthorized, errors.New("invalid credentials"))
		return
	}

	sessToken, err := session.Create(h.db, id, session.SessionTTL)
	if err != nil {
		log.Printf("user login session: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	session.SetCookie(w, sessToken, session.SessionTTL, h.cookieSecure)

	// Merge гостевой корзины. Сбой merge не блокирует вход: кука остаётся,
	// и перенос повторится при следующем входе.
	adjusted := 0
	if c, err := r.Cookie(cart.CookieName); err == nil && c.Value != "" {
		n, mergeErr := cart.MergeAnon(r.Context(), h.db, id, c.Value)
		if mergeErr != nil {
			log.Printf("user login cart merge: %v", mergeErr)
		} else {
			adjusted = n
			cart.ClearCookie(w, h.cookieSecure)
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"cart_adjusted": adjusted,
	})
}
