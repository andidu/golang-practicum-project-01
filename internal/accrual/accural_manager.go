package accrual

import (
	"errors"
	"sync"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualManager struct {
	acc      Accrual
	orderIDs chan string
	Orders   chan accrualorder.AccrualOrder
	cd       *cooldown
}

const requestWorkerCount = 4

func NewAccrualManager(acc Accrual) AccrualManager {
	orderIDs := make(chan string, requestWorkerCount*2)
	orders := make(chan accrualorder.AccrualOrder, requestWorkerCount*2)

	m := AccrualManager{
		acc:      acc,
		orderIDs: orderIDs,
		Orders:   orders,
		cd: &cooldown{
			mutex: &sync.Mutex{},
		},
	}

	for range requestWorkerCount {
		go func() {
			m.requestWorker()
		}()
	}

	return m
}

// Schedules order request
func (m AccrualManager) RequestOrder(id string) {
	m.orderIDs <- id
}

func (m AccrualManager) requestWorker() {
	for id := range m.orderIDs {
		m.Orders <- m.getAccrualOrder(id)
	}
}

func (m AccrualManager) getAccrualOrder(id string) accrualorder.AccrualOrder {
	var accrualOrder accrualorder.AccrualOrder
	var err error

	for {
		// Inner for is needed to catch a new cooldown
		for {
			m.cd.mutex.Lock()
			if m.cd.until.After(time.Now()) {
				duration := time.Until(m.cd.until)
				m.cd.mutex.Unlock()
				time.Sleep(duration)
			} else {
				m.cd.mutex.Unlock()
				break
			}
		}

		accrualOrder, err = m.getAccrualOrderOrError(id)

		var rateLimitErr *ErrAccrualRateLimit
		isRateLimitError := errors.As(err, &rateLimitErr)
		if isRateLimitError && rateLimitErr != nil {
			m.cd.mutex.Lock()
			until := time.Now().Add(time.Duration(rateLimitErr.RetryAfter) * time.Second)
			if until.After(m.cd.until) {
				m.cd.until = until
			}
			m.cd.mutex.Unlock()
		}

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
