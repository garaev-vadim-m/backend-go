package controller

import (
	"crypto/rand"
	"encoding/hex"
	"hello-go-backend/internal/cart"
	"hello-go-backend/internal/middleware"
	"net/http"
)

const cartCookie = "cart_id"

const cartCookieMaxAge = 30 * 24 * 60 * 60

func (h *Handler) owner(w http.ResponseWriter, r *http.Request, create bool) (cart.Owner, bool, error) {
	if me, ok := middleware.IdentityFromContext(r.Context()); ok {
		id := me.ID
		return cart.Owner{UserID: &id}, true, nil
	}

	if c, err := r.Cookie(cartCookie); err == nil && c.Value != "" {
		anon := c.Value
		return cart.Owner{AnonID: &anon}, true, nil
	}

	if !create {
		return cart.Owner{}, false, nil
	}

	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return cart.Owner{}, false, err
	}

	anon := hex.EncodeToString(b)

	http.SetCookie(w, &http.Cookie{
		Name:     cartCookie,
		Value:    anon,
		Path:     "/",
		MaxAge:   cartCookieMaxAge,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	return cart.Owner{AnonID: &anon}, true, nil
}
