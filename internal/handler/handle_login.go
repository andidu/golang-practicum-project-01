package handler

import (
	"errors"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/service"
)

func (h GMHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	authData, err := parseAuthData(r)
	if err != nil {
		respondWithCode(w, http.StatusBadRequest)
		return
	}

	token, err := h.service.VerifyUser(authData.Login, authData.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCreds):
			respondWithCodeAndMessage(w, http.StatusUnauthorized, "Invalid logic+password pair")
			return
		case errors.Is(err, service.ErrInvalidCredsFormat):
			respondWithCodeAndMessage(w, http.StatusBadRequest, "One of both of the fields were empty. Both login and password must not be empty")
			return
		}
		respondWithCode(w, http.StatusInternalServerError)
		return
	}

	setAuthorization(w, token)
	respondWithCode(w, http.StatusOK)
}
