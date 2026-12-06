package accrual

import (
	"time"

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
		m.Orders <- m.getAccrualOrder(id)
	}
}

func (m AccrualManager) getAccrualOrder(id string) accrualorder.AccrualOrder {
	var accrualOrder accrualorder.AccrualOrder
	var err error

	for {
		accrualOrder, err = m.getAccrualOrderOrError(id)
		if err == nil && accrualOrder.Number != "" {
			if accrualOrder.Status == accrualorder.INVALID || accrualOrder.Status == accrualorder.PROCESSED {
				return accrualOrder
			}
			m.Orders <- accrualOrder
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (m AccrualManager) getAccrualOrderOrError(id string) (accrualorder.AccrualOrder, error) {
	return m.acc.GetOrder(id)
}
