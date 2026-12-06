package datastorage

import (
	"sort"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
)

type MockStorage struct {
	// userMap: login -> password
	// orderMap: order -> login
	// uploadedAtMap: order -> uploaded_at

	userMap       map[string]string
	orderMap      map[string]string
	uploadedAtMap map[string]time.Time
	secretKey     string
}

func NewMockDataStorage(secretKey string) MockStorage {
	return MockStorage{
		userMap:       map[string]string{},
		orderMap:      map[string]string{},
		uploadedAtMap: map[string]time.Time{},
		secretKey:     secretKey,
	}
}

func (s MockStorage) DoesUserExist(login string) (bool, error) {
	_, ok := s.userMap[login]
	return ok, nil
}

func (s MockStorage) VerifyPassword(login, pasword string) (bool, error) {
	if b, _ := s.DoesUserExist(login); !b {
		return false, nil
	}
	return s.userMap[login] == pasword, nil
}

func (s MockStorage) NewUser(login, password string) error {
	s.userMap[login] = password
	return nil
}

func (s MockStorage) GetUserByOrder(orderId string) (string, bool, error) {
	if !ValidateOrderId(orderId) {
		return "", false, ErrInvalidOrderFormat
	}
	v, ok := s.orderMap[orderId]
	return v, ok, nil
}

func (s MockStorage) NewOrder(orderId, login string, timestamp time.Time) error {
	if !ValidateOrderId(orderId) {
		return ErrInvalidOrderFormat
	}
	s.orderMap[orderId] = login
	s.uploadedAtMap[orderId] = timestamp
	return nil
}

func (s MockStorage) GetOrdersByUser(login string) ([]localorder.LocalOrder, error) {
	orders := make([]localorder.LocalOrder, 0)

	for number, user := range s.orderMap {
		if user == login {
			orders = append(orders, localorder.LocalOrder{
				Number:      number,
				Uploaded_at: s.uploadedAtMap[number],
			})
		}
	}

	sort.Slice(orders, func(i, j int) bool {
		return orders[i].Uploaded_at.Compare(orders[j].Uploaded_at) > 0
	})

	return orders, nil
}
