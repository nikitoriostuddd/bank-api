package handler

import (
	"bank-api/internal/models"
	"errors"
	"net/http"
	"strconv"

	"bank-api/internal/middleware"
	"bank-api/internal/service"
)

type CardHandler struct {
	cardService *service.CardService
}

func NewCardHandler(cardService *service.CardService) *CardHandler {
	return &CardHandler{cardService: cardService}
}

// IssueCard обрабатывает POST /cards.
func (h *CardHandler) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	accountID, err := strconv.ParseInt(r.URL.Query().Get("account_id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}

	card, err := h.cardService.IssueCard(accountID, userID)
	if err != nil {
		if errors.Is(err, service.ErrNotOwner) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, card)
}

// GetCards обрабатывает GET /cards?account_id=.
func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	accountID, err := strconv.ParseInt(r.URL.Query().Get("account_id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid account_id")
		return
	}

	cards, err := h.cardService.GetCardsByAccount(accountID, userID)
	if err != nil {
		if errors.Is(err, service.ErrNotOwner) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if cards == nil {
		cards = []models.CardResponse{}
	}

	writeJSON(w, http.StatusOK, cards)
}
