package controller

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"
)

func (h *Handler) loginBlocked(ctx context.Context, emailKey, ipKey string) (bool, time.Duration, error) {
	if blocked, retry, err := h.byEmail.Blocked(ctx, emailKey); err != nil || blocked {
		return blocked, retry, err
	}
	return h.byIP.Blocked(ctx, ipKey)
}

func (h *Handler) recordLoginFailure(ctx context.Context, emailKey, ipKey string) {
	if err := h.byEmail.Fail(ctx, emailKey); err != nil {
		log.Printf("login limit fail email: %v", err)
	}
	if err := h.byIP.Fail(ctx, ipKey); err != nil {
		log.Printf("login limit fail ip: %v", err)
	}
}

func (h *Handler) resetLoginLimits(ctx context.Context, emailKey, ipKey string) {
	if err := h.byEmail.Reset(ctx, emailKey); err != nil {
		log.Printf("login limit reset email: %v", err)
	}
	if err := h.byIP.Reset(ctx, ipKey); err != nil {
		log.Printf("login limit reset ip: %v", err)
	}
}

// clientIP берёт адрес из RemoteAddr. X-Forwarded-For не читаем:
// без доверенного прокси клиент подделает заголовок и обойдёт лимит по IP.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
