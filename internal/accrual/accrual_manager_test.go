package accrual_test

import (
	"context"
	"testing"
	"testing/synctest"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/stretchr/testify/assert"
)

func TestSchedulerQueueProcessing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		context, cancelFunc := context.WithCancel(context.Background())
		defer cancelFunc()

		var orders = make(map[string]accrualorder.AccrualOrder)
		orders["order1"] = accrualorder.AccrualOrder{}
		orders["order2"] = accrualorder.AccrualOrder{}
		orders["order3"] = accrualorder.AccrualOrder{}
		orders["order4"] = accrualorder.AccrualOrder{}
		var order5 = accrualorder.AccrualOrder{
			Number:  "order5",
			Status:  accrualorder.PROCESSED,
			Accrual: 14,
		}
		orders["order5"] = order5

		accrualMock := accrual.NewAccrualMock(orders, map[string]error{})
		manager := accrual.NewAccrualManager(context, accrualMock)

		err := manager.RequestOrder("order1")
		assert.NoError(t, err)
		err = manager.RequestOrder("order2")
		assert.NoError(t, err)
		err = manager.RequestOrder("order3")
		assert.NoError(t, err)
		err = manager.RequestOrder("order4")
		assert.NoError(t, err)
		synctest.Wait()

		err = manager.RequestOrder("order5")
		assert.NoError(t, err)
		synctest.Wait()

		var processedOrder accrualorder.AccrualOrder

		select {
		case processedOrder = <-manager.UpdatedOrders:
		default:
			assert.Fail(t, "No processed order")
		}

		assert.Equal(t, order5, processedOrder)
	})
}
