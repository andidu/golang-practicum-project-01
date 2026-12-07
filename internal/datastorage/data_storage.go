package datastorage

import (
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
)

type GMDataStorage interface {
	// Verifies that the password of the given user is correct
	VerifyPassword(login, pasword string) (bool, error)

	// Checks if the user exists
	DoesUserExist(login string) (bool, error)

	// Adds a new user
	NewUser(login, password string) error

	// Gets the login of the user whom this order belongs to
	GetUserByOrder(orderID string) (string, bool, error)

	// Adds a new order for given user
	NewOrder(orderID string, login string, timestamp time.Time) error

	// Returns sorder orders of given user
	GetOrdersByUser(login string) ([]localorder.LocalOrder, error)

	// Updates order with accrual data
	UpdateOrder(order accrualorder.AccrualOrder) error

	// Returns points data
	GetBalance(login string) (points.Points, error)

	// Withdraws points
	WithdrawPoints(login string, order string, price float64, timestamp time.Time) error

	// Get all sorted withdrawals
	GetWithdrawals(login string) ([]points.LocalWithdrawal, error)

	// Clean up all used resources
	Close()
}

var ErrInvalidOrderFormat = errors.New("invalid order format")
var ErrOrderReupload = errors.New("user is trying to upload the same order twice")
var ErrOrderDuplication = errors.New("the order belongs to another user")
var ErrNotEnoughPoints = errors.New("not enough points")
var ErrInvalidRequest = errors.New("invalid request")
var ErrLoginTaken = errors.New("error login taken")
var ErrInvalidState = errors.New("invalid state")
