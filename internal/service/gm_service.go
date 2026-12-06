package service

import (
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type GMService struct {
	store      datastorage.GMDataStorage
	accManager accrual.AccrualManager
	secretKey  string
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderId = errors.New("invalid order id")
var ErrInternalStorage = errors.New("internal storage error")
var ErrNegativePrice = errors.New("negative price is invalid")

func (s GMService) updateOrder(order accrualorder.AccrualOrder) {
	for {
		err := s.store.UpdateOrder(order)
		if errors.Is(err, accrualorder.ErrInvalidAccrualStatus) {
			return
		}
		if err == nil {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}
