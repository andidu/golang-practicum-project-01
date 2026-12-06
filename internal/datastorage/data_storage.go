package datastorage

import "errors"

type GMDataStorage interface {
	VerifyPassword(login, pasword string) (bool, error)
	DoesUserExist(login string) (bool, error)
	NewUser(login, password string) error
	GetUserByOrder(orderId string) (string, bool, error)
	NewOrder(orderId string, login string) error
	GetOrdersByUser(login string) ([]string, error)
}

var ErrInvalidOrderFormat = errors.New("invalid order format")

func ValidateOrderId(id string) bool {
	if len(id) == 0 {
		return false
	}

	for _, digit := range id {
		if digit > '9' || digit < '0' {
			return false
		}
	}

	return true
}
