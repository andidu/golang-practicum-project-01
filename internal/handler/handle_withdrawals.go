package handler

import (
	"encoding/json"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/logger"
)

func (h GMHandler) HandleWithdrawals(w http.ResponseWriter, r *http.Request) {
	login := h.getLogin(w, r)
	if login == "" {
		return
	}

	withdrawals, err := h.service.GetWithdrawals(login)
	if err != nil {
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	if len(withdrawals) == 0 {
		respondWithCode(w, http.StatusNoContent)
		return
	}

	data, err := json.Marshal(withdrawals)
	if err != nil {
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_, err = w.Write(data)
	if err != nil {
		logger.GMLogger.Errorln("Unable to write response data: ", err)
	}
}
