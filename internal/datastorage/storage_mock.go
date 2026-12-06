package datastorage

import (
	"sort"
	"sync"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
)

type MockStorage struct {
	// userMap: login -> password
	// orderMap: order -> login
	// localOrderMap: order -> localOrder

	userMap       map[string]string
	orderMap      map[string]string
	localOrderMap map[string]localorder.LocalOrder
	secretKey     string

	mutex *sync.Mutex
}

func NewMockDataStorage(secretKey string) MockStorage {
	return MockStorage{
		userMap:       map[string]string{},
		orderMap:      map[string]string{},
		localOrderMap: map[string]localorder.LocalOrder{},
		secretKey:     secretKey,
		mutex:         &sync.Mutex{},
	}
}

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
		Number:      orderId,
		Status:      order.NEW,
		Uploaded_at: timestamp,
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
		return orders[i].Uploaded_at.Compare(orders[j].Uploaded_at) > 0
	})

	return orders, nil
}

func (s MockStorage) UpdateOrder(order accrualorder.AccrualOrder) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	current := s.localOrderMap[order.Number]
	status, err := accrualorder.ConvertAccuralStatusToOrderstatus(order.Status)
	if err != nil {
		return err
	}

	s.localOrderMap[order.Number] = localorder.LocalOrder{
		Number:      current.Number,
		Status:      status,
		Accrual:     order.Accrual,
		Uploaded_at: current.Uploaded_at,
	}

	return nil
}
