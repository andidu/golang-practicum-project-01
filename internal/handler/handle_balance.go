package handler

import (
	"encoding/json"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/logger"
)

func (h GMHandler) HandleBalance(w http.ResponseWriter, r *http.Request) {
	login := h.getLogin(w, r)
	if login == "" {
		return
	}

	p, err := h.service.GetBalance(login)
	if err != nil {
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	data, err := json.Marshal(p)
	if err != nil {
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_, err = w.Write(data)
	if err != nil {
		logger.GMLogger.Errorln("Failed to write response body: ", err)
	}
}
