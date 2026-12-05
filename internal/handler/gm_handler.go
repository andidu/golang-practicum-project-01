package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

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

const LoginField = "login"

func (h GMHandler) HandleGetOrders(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleBalance(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleBalanceWithdraw(w http.ResponseWriter, r *http.Request) {

}

func (h GMHandler) HandleWithdrawals(w http.ResponseWriter, r *http.Request) {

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
