package service

import (
	"errors"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
)

type GMService struct {
	store     datastorage.GMDataStorage
	secretKey string
}

// Create a new GMService
func NewMockService(secretKey string) GMService {
	return GMService{
		store:     datastorage.NewMockDataStorage(secretKey),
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
