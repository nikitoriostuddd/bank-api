package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"bank-api/internal/middleware"
	"bank-api/internal/models"
	"bank-api/internal/service"

	"github.com/gorilla/mux"
)

type CreditHandler struct {
	creditService *service.CreditService
}

func NewCreditHandler(creditService *service.CreditService) *CreditHandler {
	return &CreditHandler{creditService: creditService}
}

// CreateCredit обрабатывает POST /credits.
func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input models.CreateCreditInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := input.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	credit, err := h.creditService.CreateCredit(input, userID)
	if err != nil {
		if errors.Is(err, service.ErrNotOwner) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, credit)
}

// GetCreditSchedule обрабатывает GET /credits/{creditId}/schedule.
func (h *CreditHandler) GetCreditSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	creditID, err := strconv.ParseInt(mux.Vars(r)["creditId"], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid credit id")
		return
	}

	schedule, err := h.creditService.GetSchedule(creditID, userID)
	if err != nil {
		if errors.Is(err, service.ErrNotOwner) {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	if schedule == nil {
		schedule = []models.PaymentSchedule{}
	}

	writeJSON(w, http.StatusOK, schedule)
}
