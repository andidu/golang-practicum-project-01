package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/service"
)

func (h GMHandler) HandleRegistration(w http.ResponseWriter, r *http.Request) {
	authData, err := parseAuthData(r)
	if err != nil {
		respondWithCode(w, http.StatusBadRequest)
		return
	}

	token, err := h.service.NewUser(authData.Login, authData.Password)
	if err != nil {
		switch {
		case errors.Is(err, datastorage.ErrLoginTaken):
			respondWithCodeAndMessage(w, http.StatusConflict, fmt.Sprintf("Login '%s' is already taken. Please, use another login", authData.Login))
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
