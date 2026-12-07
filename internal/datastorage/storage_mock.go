package datastorage

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
)

type MockStorage struct {
	// userMap: login -> password
	// orderMap: order -> login
	// localOrderMap: order -> localOrder

	userMap       map[string]string
	orderMap      map[string]string
	localOrderMap map[string]localorder.LocalOrder
	balance       map[string]points.Points
	withdrawals   map[string][]points.LocalWithdrawal
	secretKey     string

	mutex *sync.Mutex
}

func NewMockDataStorage(secretKey string, balance map[string]points.Points, withdrawals map[string][]points.LocalWithdrawal) MockStorage {
	return MockStorage{
		userMap:       map[string]string{},
		orderMap:      map[string]string{},
		localOrderMap: map[string]localorder.LocalOrder{},
		balance:       balance,
		secretKey:     secretKey,
		withdrawals:   withdrawals,
		mutex:         &sync.Mutex{},
	}
}

var errInternal = errors.New("invalid mock state")

func (s MockStorage) DoesUserExist(login string) (bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	_, ok := s.userMap[login]
	return ok, nil
}

func (s MockStorage) VerifyPassword(login, pasword string) (bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if _, b := s.userMap[login]; !b {
		return false, nil
	}
	return s.userMap[login] == pasword, nil
}

func (s MockStorage) NewUser(login, password string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.userMap[login] = password
	return nil
}

func (s MockStorage) GetUserByOrder(orderId string) (string, bool, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !ValidateOrderId(orderId) {
		return "", false, ErrInvalidOrderFormat
	}
	v, ok := s.orderMap[orderId]
	return v, ok, nil
}

func (s MockStorage) NewOrder(orderId, login string, timestamp time.Time) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if !ValidateOrderId(orderId) {
		return ErrInvalidOrderFormat
	}

	ordersLogin, ok := s.orderMap[orderId]

	if ok && ordersLogin == login {
		return ErrOrderReupload
	}

	if ok {
		return ErrOrderDuplication
	}

	s.orderMap[orderId] = login
	s.localOrderMap[orderId] = localorder.LocalOrder{
		Number:     orderId,
		Status:     order.NEW,
		UploadedAt: timestamp,
	}
	return nil
}

func (s MockStorage) GetOrdersByUser(login string) ([]localorder.LocalOrder, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	orders := make([]localorder.LocalOrder, 0)

	for number, user := range s.orderMap {
		if user == login {
			orders = append(orders, s.localOrderMap[number])
		}
	}

	sort.Slice(orders, func(i, j int) bool {
		return orders[i].UploadedAt.Compare(orders[j].UploadedAt) > 0
	})

	return orders, nil
}

func (s MockStorage) UpdateOrder(accuralOrder accrualorder.AccrualOrder) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	current := s.localOrderMap[accuralOrder.Number]
	status, err := accrualorder.ConvertAccuralStatusToOrderstatus(accuralOrder.Status)
	if err != nil {
		return err
	}

	if current.Status != order.PROCESSED && current.Status != order.INVALID && accuralOrder.Status == accrualorder.PROCESSED {
		login, ok := s.orderMap[accuralOrder.Number]
		if !ok {
			return errInternal
		}
		s.balance[login] = points.Points{
			Current:   s.balance[login].Current + accuralOrder.Accrual,
			Withdrawn: s.balance[login].Withdrawn,
		}
	}

	s.localOrderMap[accuralOrder.Number] = localorder.LocalOrder{
		Number:     current.Number,
		Status:     status,
		Accrual:    accuralOrder.Accrual,
		UploadedAt: current.UploadedAt,
	}

	return nil
}

func (s MockStorage) GetBalance(login string) (points.Points, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	b, ok := s.balance[login]

	if ok {
		return b, nil
	} else {
		return points.Points{}, nil
	}
}

func (s MockStorage) WithdrawPoints(login string, order string, price float64, timestamp time.Time) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	b, ok := s.balance[login]
	if !ok || b.Current < price {
		return ErrNotEnoughPoints
	}

	_, ok = s.orderMap[order]
	if ok {
		return ErrOrderReupload
	}

	withdrawal := points.LocalWithdrawal{
		Order:       order,
		Sum:         price,
		ProcessedAt: timestamp,
	}

	withdrawals := s.withdrawals[login]
	if withdrawals == nil {
		withdrawals = []points.LocalWithdrawal{
			withdrawal,
		}
	} else {
		withdrawals = append(withdrawals, withdrawal)
	}

	s.withdrawals[login] = withdrawals
	s.balance[login] = points.Points{
		Current:   s.balance[login].Current - price,
		Withdrawn: s.balance[login].Withdrawn + price,
	}

	return nil
}

func (s MockStorage) GetWithdrawals(login string) ([]points.LocalWithdrawal, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.withdrawals[login], nil
}

func (s MockStorage) Close() {
	// No-op
}
