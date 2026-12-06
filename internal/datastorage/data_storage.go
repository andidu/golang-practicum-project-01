package datastorage

import (
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
)

type GMDataStorage interface {
	// Verifies that the password of the given user is correct
	VerifyPassword(login, pasword string) (bool, error)

	// Checks if the user exists
	DoesUserExist(login string) (bool, error)

	// Adds a new user
	NewUser(login, password string) error

	// Gets the login of the user whom this order belongs to
	GetUserByOrder(orderId string) (string, bool, error)

	// Adds a new order for given user
	NewOrder(orderId string, login string, timestamp time.Time) error

	// Returns sorder orders of given user
	GetOrdersByUser(login string) ([]localorder.LocalOrder, error)
}

var ErrInvalidOrderFormat = errors.New("invalid order format")
