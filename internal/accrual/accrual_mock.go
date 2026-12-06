package accrual

import (
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualMock struct {
	orders       map[string]accrualorder.AccrualOrder
	failedOrders map[string]error
}

func NewAccrualMock(orders map[string]accrualorder.AccrualOrder, failedOrders map[string]error) AccrualMock {
	return AccrualMock{
		orders:       orders,
		failedOrders: failedOrders,
	}
}

func (a AccrualMock) GetOrder(orderId string) (accrualorder.AccrualOrder, error) {
	r, ok := a.orders[orderId]
	if ok {
		return r, nil
	}

	err, ok := a.failedOrders[orderId]
	if ok {
		return accrualorder.AccrualOrder{}, err
	}

	return accrualorder.AccrualOrder{}, nil
}
