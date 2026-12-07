package handler

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/service"
)

func (h GMHandler) HandlePostOrders(w http.ResponseWriter, r *http.Request) {
	login := h.getLogin(w, r)
	if login == "" {
		return
	}

	orderID, err := parseOrderID(r)
	if err != nil {
		respondWithCode(w, http.StatusBadRequest)
		return
	}

	err = h.service.NewOrder(login, orderID, time.Now())
	if err == nil {
		respondWithCode(w, http.StatusAccepted)
		return
	}

	switch {
	case errors.Is(err, service.ErrInvalidOrderID):
		respondWithCode(w, http.StatusUnprocessableEntity)
		return
	case errors.Is(err, datastorage.ErrOrderDuplication):
		respondWithCode(w, http.StatusConflict)
		return
	case errors.Is(err, datastorage.ErrOrderReupload):
		respondWithCode(w, http.StatusOK)
		return
	default:
		respondWithCode(w, http.StatusInternalServerError)
		return
	}
}

func parseOrderID(r *http.Request) (string, error) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}

	order := string(b)
	if !datastorage.ValidateOrderID(order) {
		return "", datastorage.ErrInvalidOrderFormat
	}

	return order, nil
}
