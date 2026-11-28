package handler

import (
	"net/http"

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

}

func (h GMHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {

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
