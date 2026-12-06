package accrual

import (
	"errors"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type Accrual interface {
	GetOrder(orderId string) (accrualorder.AccrualOrder, error)
}

var ErrInternalAccrual = errors.New("internal accrual error")
var ErrAccrualRateLimit = errors.New("too many requests to accrual")
