package service

import (
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
)

func (s GMService) WithdrawPoints(login string, order string, price float64, timestamp time.Time) error {
	if price <= 0 {
		return ErrNegativePrice
	}
	if !verifyOrderId(order) {
		return datastorage.ErrInvalidOrderFormat
	}
	return s.store.WithdrawPoints(login, order, price, timestamp)
}
