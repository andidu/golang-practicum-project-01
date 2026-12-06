package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/logger"
)

func (h GMHandler) HandleGetOrders(w http.ResponseWriter, r *http.Request) {
	login := h.getLogin(w, r)
	if login == "" {
		return
	}

	orders, err := h.service.GetOrders(login)
	if err != nil {
		switch {
		case errors.Is(err, accrual.ErrAccrualRateLimit):
			respondWithCode(w, http.StatusTooManyRequests)
		default:
			respondWithCode(w, http.StatusInternalServerError)
		}
		return
	}

	if len(orders) == 0 {
		respondWithCode(w, http.StatusNoContent)
		return
	}

	data, err := json.Marshal(orders)
	if err != nil {
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_, err = w.Write(data)
	if err != nil {
		logger.GMLogger.Errorln("Unable to write data", err)
		return
	}
}
