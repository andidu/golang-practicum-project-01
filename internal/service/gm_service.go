package service

import (
	"errors"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type GMService struct {
	store     datastorage.GMDataStorage
	acc       accrual.Accrual
	secretKey string
}

// Create a new mocked GMService
func NewMockService(secretKey string, accrualOrders map[string]accrualorder.AccrualOrder, failedAccrualOrders map[string]error) GMService {
	return GMService{
		store:     datastorage.NewMockDataStorage(secretKey),
		acc:       accrual.NewAccrualMock(accrualOrders, failedAccrualOrders),
		secretKey: secretKey,
	}
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderId = errors.New("invalid order id")
var ErrOrderReupload = errors.New("user is trying to upload the same order twice")
var ErrOrderDuplication = errors.New("the order belongs to another user")
var ErrInternalStorage = errors.New("internal storage error")
