package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/session"
)

var sessionSortColumns = map[string]string{
	"id":           "s.id",
	"user_id":      "s.user_id, s.id",
	"user_name":    "u.name, s.id",
	"user_email":   "u.email NULLS LAST, s.id",
	"token_prefix": "s.token_hash, s.id",
	"created_at":   "s.created_at, s.id",
	"expires_at":   "s.expires_at, s.id",
	"revoked_at":   "s.revoked_at NULLS LAST, s.id",
	"active":       "(s.revoked_at IS NULL AND s.expires_at > now()), s.id",
}

func (h *Handler) AdminSessions(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("id") {
		h.Get(w, r)
		return
	}
	h.GetAll(w, r)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	q, err := httpx.ParseList(r, sessionSortColumns, "id")
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	sessions, err := session.GetAllSessions(h.db, q.Limit, q.Offset, q.OrderBy)
	if err != nil {
		httpx.WriteServiceError(w, "session get all", err)
		return
	}
	total, err := session.CountSessions(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "session count", err)
		return
	}

	httpx.WriteJSONWithTotal(w, http.StatusOK, sessions, total)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.ParseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err)
		return
	}

	item, err := session.GetSession(h.db, id)
	if err != nil {
		httpx.WriteServiceError(w, "session get", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, item)
}
