package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/andidu/golang-practicum-project-01/internal/service"
)

type GMHandler struct {
	service service.GMService
}

func NewHandler(service service.GMService) GMHandler {
	return GMHandler{
		service: service,
	}
}

func (h GMHandler) HandleRegistration(w http.ResponseWriter, r *http.Request) {
	authData, err := parseAuthData(r)
	if err != nil {
		respondWithCode(w, http.StatusBadRequest)
		return
	}

	token, err := h.service.NewUser(authData.Login, authData.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrLoginTaken):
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

func (h GMHandler) HandlePostOrders(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleGetOrders(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleBalance(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleBalanceWithdraw(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleWithdrawals(w http.ResponseWriter, r *http.Request) {

}

// Works as a normal URL handler and returns bool, indicationg whether to continue with request (true) or stop (false).
func (h GMHandler) VerifyAuthorization(w http.ResponseWriter, r *http.Request) bool {
	var authHeader = r.Header.Get("Authorization")
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || strings.EqualFold(parts[0], "Bearer") {
		respondWithCode(w, http.StatusUnauthorized)
		return false
	}

	ok, err := h.service.VerifyAuthorization(parts[1])

	if err != nil || !ok {
		respondWithCode(w, http.StatusUnauthorized)
		return false
	}

	return true
}

func respondWithCode(w http.ResponseWriter, code int) {
	w.WriteHeader(code)
	w.Write([]byte(http.StatusText(code)))
}

func respondWithCodeAndMessage(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	w.Write([]byte(message))
}

func parseAuthData(r *http.Request) (model.AuthData, error) {
	var authData model.AuthData
	var bodyBytes []byte

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return model.AuthData{}, err
	}

	err = json.Unmarshal(bodyBytes, &authData)
	if err != nil {
		return model.AuthData{}, err
	}

	return authData, nil
}

func setAuthorization(w http.ResponseWriter, token string) {
	w.Header().Set("Authorization", fmt.Sprintf("Bearer %s", token))
}
