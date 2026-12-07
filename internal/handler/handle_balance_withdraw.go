package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/service"
)

type withdrawRequestBody struct {
	Order string  `json:"order"`
	Sum   float64 `json:"sum"`
}

func (h GMHandler) HandleBalanceWithdraw(w http.ResponseWriter, r *http.Request) {
	login := h.getLogin(w, r)
	if login == "" {
		return
	}

	body, err := parseOWithdrawRequestBody(r)

	if err != nil {
		switch {
		case errors.Is(err, datastorage.ErrInvalidRequest):
			respondWithCode(w, http.StatusBadRequest)
		case errors.Is(err, datastorage.ErrInvalidOrderFormat):
			respondWithCode(w, http.StatusUnprocessableEntity)
		default:
			respondWithCode(w, http.StatusInternalServerError)
		}
		return
	}

	err = h.service.WithdrawPoints(login, body.Order, body.Sum, time.Now())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNegativePrice):
			respondWithCode(w, http.StatusBadRequest)
		case errors.Is(err, datastorage.ErrNotEnoughPoints):
			respondWithCode(w, http.StatusPaymentRequired)
		case errors.Is(err, datastorage.ErrOrderReupload):
			respondWithCode(w, http.StatusConflict)
		case errors.Is(err, datastorage.ErrInvalidOrderFormat):
			respondWithCode(w, http.StatusUnprocessableEntity)
		default:
			respondWithCode(w, http.StatusInternalServerError)
		}
		return
	}

	respondWithCode(w, http.StatusOK)
}

func parseOWithdrawRequestBody(r *http.Request) (withdrawRequestBody, error) {
	b, err := io.ReadAll(r.Body)
	defer r.Body.Close()
	if err != nil {
		return withdrawRequestBody{}, err
	}

	var body withdrawRequestBody

	err = json.Unmarshal(b, &body)
	if err != nil {
		return withdrawRequestBody{}, datastorage.ErrInvalidRequest
	}
	if !datastorage.ValidateOrderID(body.Order) {
		return withdrawRequestBody{}, datastorage.ErrInvalidOrderFormat
	}

	return body, nil
}
