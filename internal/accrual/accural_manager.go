package accrual

import (
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualManager struct {
	acc      Accrual
	orderIds chan string
	Orders   chan accrualorder.AccrualOrder
}

const RateLimit = 4

func NewAccrualManager(acc Accrual) AccrualManager {
	orderIds := make(chan string, RateLimit*2)
	orders := make(chan accrualorder.AccrualOrder, RateLimit*2)

	m := AccrualManager{
		acc:      acc,
		orderIds: orderIds,
		Orders:   orders,
	}

	for range RateLimit {
		go func() {
			m.requestWorker()
		}()
	}

	return m
}

// Schedules order request
func (m AccrualManager) RequestOrder(id string) {
	m.orderIds <- id
}

func (m AccrualManager) requestWorker() {
	for id := range m.orderIds {
		accrualOrder, err := m.acc.GetOrder(id)

		if err != nil {
			return
		}

		m.Orders <- accrualOrder
	}
}
