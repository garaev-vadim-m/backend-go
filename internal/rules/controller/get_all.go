package controller

import (
	"errors"
	"hello-go-backend/internal/httpx"
	"hello-go-backend/internal/rules"
	"log"
	"net/http"
)

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	rules, err := rules.GetAllRules(h.db)

	if err != nil {
		log.Printf("rules get all: %v", err)
		httpx.WriteError(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rules)
}
