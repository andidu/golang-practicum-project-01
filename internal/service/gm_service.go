package service

import (
	"context"
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/accrual"
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type GMService struct {
	ctx        context.Context
	store      datastorage.GMDataStorage
	accManager accrual.AccrualManager
	secretKey  string
}

func NewGMService(ctx context.Context, secretKey, dsn, accrualAddress string) (GMService, error) {
	db, err := datastorage.NewDBStorage(dsn)
	if err != nil {
		return GMService{}, err
	}

	unprocessedOrders, err := db.GetUnprocessedOrders()
	if err != nil {
		db.Close()
		return GMService{}, err
	}

	accManager := accrual.NewAccrualManager(
		ctx, accrual.NewAccrualSystem(accrualAddress),
	)

	s := GMService{
		ctx:        ctx,
		store:      db,
		accManager: accManager,
		secretKey:  secretKey,
	}

	go func() {
		for _, order := range unprocessedOrders {
			err := accManager.RequestOrder(order.Number)
			if err != nil {
				return
			}
		}
	}()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case order := <-accManager.UpdatedOrders:
				s.updateOrder(order)
			}
		}
	}()

	return s, nil
}

var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")
var ErrInvalidOrderID = errors.New("invalid order id")
var ErrInternalStorage = errors.New("internal storage error")
var ErrNegativePrice = errors.New("negative price is invalid")

func (s GMService) updateOrder(order accrualorder.AccrualOrder) {
	for {
		err := s.store.UpdateOrder(order)
		if errors.Is(err, accrualorder.ErrInvalidAccrualStatus) {
			return
		}
		if err == nil {
			return
		}

		select {
		case <-s.ctx.Done():
			return
		case <-time.NewTimer(500 * time.Millisecond).C:
		}
	}
}
