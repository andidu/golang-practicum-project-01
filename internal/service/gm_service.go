package service

import (
	"errors"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type GMService struct {
	store      datastorage.GMDataStorage
	accManager accrual.AccrualManager
	secretKey  string
}

// Create a new mocked GMService
func NewMockService(secretKey string, accrualOrders map[string]accrualorder.AccrualOrder, failedAccrualOrders map[string]error) GMService {
	accManager := accrual.NewAccrualManager(accrual.NewAccrualMock(accrualOrders, failedAccrualOrders))
	db := datastorage.NewMockDataStorage(secretKey)

	go func() {
		for order := range accManager.Orders {
			db.UpdateOrder(order)
		}
	}()

	return GMService{
		store:      db,
		accManager: accManager,
		secretKey:  secretKey,
	}
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderId = errors.New("invalid order id")
var ErrInternalStorage = errors.New("internal storage error")
