package accrual

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualManager struct {
	ctx              context.Context
	acc              Accrual
	submitedOrderIDs chan string
	UpdatedOrders    chan accrualorder.AccrualOrder
	cd               *cooldown
}

type failedOrder struct {
	id   string
	time time.Time
}

const requestWorkerCount = 4

func NewAccrualManager(ctx context.Context, acc Accrual) AccrualManager {
	schedulerOrderIDs := make(chan string, requestWorkerCount*2)
	orders := make(chan accrualorder.AccrualOrder, requestWorkerCount*2)
	workerOrderIDs := make(chan string, requestWorkerCount*2)
	failedOrders := make(chan failedOrder, requestWorkerCount*2)

	m := AccrualManager{
		ctx:              ctx,
		acc:              acc,
		submitedOrderIDs: schedulerOrderIDs,
		UpdatedOrders:    orders,
		cd: &cooldown{
			mutex: &sync.Mutex{},
		},
	}

	go func() {
		startScheduler(ctx, schedulerOrderIDs, workerOrderIDs, failedOrders)
	}()

	for range requestWorkerCount {
		go func() {
			m.requestWorker(ctx, workerOrderIDs, failedOrders)
		}()
	}

	return m
}

// Schedules order request
func (m AccrualManager) RequestOrder(id string) error {
	select {
	case <-m.ctx.Done():
		return m.ctx.Err()
	case m.submitedOrderIDs <- id:
		return nil
	}
}

func (m AccrualManager) requestWorker(ctx context.Context, orderIDs chan string, failedOrders chan failedOrder) {
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-orderIDs:
			m.processAccrualOrder(id, failedOrders)
		}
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
			select {
			case <-m.ctx.Done():
				return
			case <-time.NewTimer(duration).C:
			}
		} else {
			m.cd.mutex.Unlock()
			break
		}
	}

	var accrualOrder accrualorder.AccrualOrder
	var err error

	accrualOrder, err = m.getAccrualOrderOrError(id)
	if m.ctx.Err() != nil {
		return
	}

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
			select {
			case <-m.ctx.Done():
				return
			case m.UpdatedOrders <- accrualOrder:
			}
			return
		}
		select {
		case <-m.ctx.Done():
			return
		case m.UpdatedOrders <- accrualOrder:
		}
	}

	select {
	case <-m.ctx.Done():
		return
	case failedOrders <- failedOrder{
		id:   id,
		time: time.Now().Add(500 * time.Millisecond),
	}:
	}

}

func (m AccrualManager) getAccrualOrderOrError(id string) (accrualorder.AccrualOrder, error) {
	return m.acc.GetOrder(m.ctx, id)
}

func startScheduler(ctx context.Context, schedulerOrderIDs, workerOrderIDs chan string, failedOrders chan failedOrder) {
	var pendingMap = make(map[string]time.Time)
	var sendPendingWork chan string

	var timerChannel <-chan time.Time

	timer := time.NewTimer(0)
	timer.Stop()
	defer timer.Stop()

	for {
		var earliestWorkTime time.Time = time.Now()
		var earliestWorkID string
		for id, workTime := range pendingMap {
			if earliestWorkID == "" {
				earliestWorkID = id
				earliestWorkTime = workTime
				continue
			}

			if workTime.Before(earliestWorkTime) {
				earliestWorkID = id
				earliestWorkTime = workTime
			}
		}

		timer.Stop()
		sendPendingWork = nil
		timerChannel = nil

		if earliestWorkID != "" {
			delay := time.Until(earliestWorkTime)

			if delay <= 0 {
				sendPendingWork = workerOrderIDs
			} else {
				timer.Reset(delay)
				timerChannel = timer.C
			}
		}

		select {
		case newOrderID := <-schedulerOrderIDs:
			pendingMap[newOrderID] = time.Now()
		case failedOrder := <-failedOrders:
			pendingMap[failedOrder.id] = failedOrder.time
		case sendPendingWork <- earliestWorkID:
			delete(pendingMap, earliestWorkID)
		case <-timerChannel:
		case <-ctx.Done():
			return
		}
	}
}
