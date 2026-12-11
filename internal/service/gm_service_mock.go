package service

import (
	"context"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
)

type MockServiceData struct {
	accrualOrders       map[string]accrualorder.AccrualOrder
	failedAccrualOrders map[string]error
	balance             map[string]points.Points
	withdrawals         map[string][]points.LocalWithdrawal
}

func NewMockServiceData() MockServiceData {
	return MockServiceData{
		accrualOrders:       make(map[string]accrualorder.AccrualOrder),
		failedAccrualOrders: make(map[string]error),
		balance:             make(map[string]points.Points),
		withdrawals:         make(map[string][]points.LocalWithdrawal),
	}
}

func (m MockServiceData) WithOrders(accrualOrders map[string]accrualorder.AccrualOrder, failedAccrualOrders map[string]error) MockServiceData {
	return MockServiceData{
		accrualOrders:       accrualOrders,
		failedAccrualOrders: failedAccrualOrders,
		balance:             m.balance,
		withdrawals:         m.withdrawals,
	}
}

func (m MockServiceData) WithBalance(balance map[string]points.Points) MockServiceData {
	return MockServiceData{
		accrualOrders:       m.accrualOrders,
		failedAccrualOrders: m.failedAccrualOrders,
		balance:             balance,
		withdrawals:         m.withdrawals,
	}
}

func (m MockServiceData) WithWithdrawals(withdrawals map[string][]points.LocalWithdrawal) MockServiceData {
	return MockServiceData{
		accrualOrders:       m.accrualOrders,
		failedAccrualOrders: m.failedAccrualOrders,
		balance:             m.balance,
		withdrawals:         withdrawals,
	}
}

// Create a new mocked GMService
func NewMockService(secretKey string, data MockServiceData) GMService {
	var ctx = context.Background()
	accManager := accrual.NewAccrualManager(ctx, accrual.NewAccrualMock(data.accrualOrders, data.failedAccrualOrders))
	db := datastorage.NewMockDataStorage(secretKey, data.balance, data.withdrawals)

	s := GMService{
		ctx:        ctx,
		store:      db,
		accManager: accManager,
		secretKey:  secretKey,
	}

	go func() {
		for order := range accManager.UpdatedOrders {
			s.updateOrder(order)
		}
	}()

	return s
}
