package controller

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"hello-go-backend/internal/auth"
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/errs"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/session"
	"hello-go-backend/internal/user"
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

	emailKey := "email:" + req.Email
	ipKey := "ip:" + clientIP(r)

	// Проверяем лимит до любой работы с паролем: заблокированный вход
	// не должен ни сравнивать пароль, ни сообщать, что почта существует.
	blocked, retry, err := h.loginBlocked(r.Context(), emailKey, ipKey)
	if err != nil {
		log.Printf("user login limit check: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	if blocked {
		w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
		httpx.WriteError(w, http.StatusTooManyRequests, errors.New("too many login attempts, try again later"))
		return
	}

	id, stored, err := user.GetUserPasswordByEmail(h.db, req.Email)
	if errors.Is(err, errs.ErrNotFound) {
		// Нет пользователя или у него нет пароля. Тратим время на сравнение,
		// чтобы ответ не различался по скорости с веткой «неверный пароль».
		auth.CheckPassword(dummyHash, req.Password)
		h.recordLoginFailure(r.Context(), emailKey, ipKey)
		httpx.WriteError(w, http.StatusUnauthorized, errors.New("invalid credentials"))
		return
	}
	if err != nil {
		log.Printf("user login: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	// legacy: открытый пароль из старых записей. При успешном входе переведём на bcrypt.
	legacy := false
	if !auth.CheckPassword(stored, req.Password) {
		if subtle.ConstantTimeCompare([]byte(stored), []byte(req.Password)) != 1 {
			h.recordLoginFailure(r.Context(), emailKey, ipKey)
			httpx.WriteError(w, http.StatusUnauthorized, errors.New("invalid credentials"))
			return
		}
		legacy = true
	}

	h.resetLoginLimits(r.Context(), emailKey, ipKey)

	if legacy {
		// Пароль верный, но хранится открыто. Миграция не должна ломать вход:
		// при ошибке записи логируем и продолжаем.
		if hash, err := auth.HashPassword(req.Password); err != nil {
			log.Printf("user login rehash: %v", err)
		} else if err := user.SetPasswordHash(h.db, id, hash); err != nil {
			log.Printf("user login rehash save: %v", err)
		}
	}

	h.resetLoginLimits(r.Context(), emailKey, ipKey)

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
