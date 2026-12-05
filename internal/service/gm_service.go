package service

import (
	"errors"
)

type GMService struct {
	// temporary in memory map of users: login -> password
	userMap map[string]string
	// temporary in memory map of orders: order id -> login
	orderMap  map[uint64]string
	secretKey string
}

// Create a new GMService
func NewService(secretKey string) GMService {
	return GMService{
		userMap:   map[string]string{},
		orderMap:  map[uint64]string{},
		secretKey: secretKey,
	}
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderId = errors.New("invalid order id")
var ErrOrderReupload = errors.New("user is trying to upload the same order twice")
var ErrOrderDuplication = errors.New("the order belongs to another user")
