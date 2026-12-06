package service

import (
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
)

type GMService struct {
	store      datastorage.GMDataStorage
	accManager accrual.AccrualManager
	secretKey  string
}

// Create a new mocked GMService
func NewMockService(secretKey string, accrualOrders map[string]accrualorder.AccrualOrder, failedAccrualOrders map[string]error,
	balance map[string]points.Points) GMService {
	accManager := accrual.NewAccrualManager(accrual.NewAccrualMock(accrualOrders, failedAccrualOrders))
	db := datastorage.NewMockDataStorage(secretKey, balance)

	s := GMService{
		store:      db,
		accManager: accManager,
		secretKey:  secretKey,
	}

	go func() {
		for order := range accManager.Orders {
			s.updateOrder(order)
		}
	}()

	return s
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderId = errors.New("invalid order id")
var ErrInternalStorage = errors.New("internal storage error")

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
