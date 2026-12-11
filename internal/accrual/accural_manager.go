package accrual

import (
	"errors"
	"sync"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualManager struct {
	acc              Accrual
	submitedOrderIds chan string
	UpdatedOrders    chan accrualorder.AccrualOrder
	cd               *cooldown
}

type failedOrder struct {
	id   string
	time time.Time
}

const requestWorkerCount = 4

func NewAccrualManager(acc Accrual) AccrualManager {
	schedulerOrderIDs := make(chan string, requestWorkerCount*2)
	orders := make(chan accrualorder.AccrualOrder, requestWorkerCount*2)
	workerOrderIDs := make(chan string, requestWorkerCount*2)
	failedOrders := make(chan failedOrder, requestWorkerCount*2)

	m := AccrualManager{
		acc:              acc,
		submitedOrderIds: schedulerOrderIDs,
		UpdatedOrders:    orders,
		cd: &cooldown{
			mutex: &sync.Mutex{},
		},
	}

	go func() {
		startScheduler(schedulerOrderIDs, workerOrderIDs, failedOrders)
	}()

	for range requestWorkerCount {
		go func() {
			m.requestWorker(workerOrderIDs, failedOrders)
		}()
	}

	return m
}

// Schedules order request
func (m AccrualManager) RequestOrder(id string) {
	m.submitedOrderIds <- id
}

func (m AccrualManager) requestWorker(orderIDs chan string, failedOrders chan failedOrder) {
	for id := range orderIDs {
		m.processAccrualOrder(id, failedOrders)
	}
}

// Processes an order or sends a failed order to the failedOrders chan
func (m AccrualManager) processAccrualOrder(id string, failedOrders chan failedOrder) {
	// For is needed to catch a cooldown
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

	var accrualOrder accrualorder.AccrualOrder
	var err error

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
			m.UpdatedOrders <- accrualOrder
			return
		}
		m.UpdatedOrders <- accrualOrder
	}

	failedOrders <- failedOrder{
		id:   id,
		time: time.Now().Add(500 * time.Millisecond),
	}

}

func (m AccrualManager) getAccrualOrderOrError(id string) (accrualorder.AccrualOrder, error) {
	return m.acc.GetOrder(id)
}

func startScheduler(schedulerOrderIDs, workerOrderIDs chan string, failedOrders chan failedOrder) {
	var pendingMap = make(map[string]time.Time)
	var sendPendingWork chan string

	var timerChannel <-chan time.Time

	timer := time.NewTimer(0)
	timer.Stop()
	defer timer.Stop()

	for {
		var earliestWorkTime time.Time = time.Now()
		var earliestWorkId string
		for id, workTime := range pendingMap {
			if earliestWorkId == "" {
				earliestWorkId = id
				earliestWorkTime = workTime
				continue
			}

			if workTime.Before(earliestWorkTime) {
				earliestWorkId = id
				earliestWorkTime = workTime
			}
		}

		timer.Stop()
		sendPendingWork = nil
		timerChannel = nil

		if earliestWorkId != "" {
			delay := time.Until(earliestWorkTime)

			if delay <= 0 {
				sendPendingWork = workerOrderIDs
			} else {
				timer.Reset(delay)
				timerChannel = timer.C
			}
		}

		select {
		case newOrderId := <-schedulerOrderIDs:
			pendingMap[newOrderId] = time.Now()
		case failedOrder := <-failedOrders:
			pendingMap[failedOrder.id] = failedOrder.time
		case sendPendingWork <- earliestWorkId:
			delete(pendingMap, earliestWorkId)
		case <-timerChannel:
		}
	}
}
