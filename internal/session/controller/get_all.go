package controller

import (
	"net/http"

	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/session"
)

func (h *Handler) AdminSessions(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("id") {
		h.Get(w, r)
		return
	}
	h.GetAll(w, r)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	sessions, err := session.GetAllSessions(h.db)
	if err != nil {
		httpx.WriteServiceError(w, "session get all", err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, sessions)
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
