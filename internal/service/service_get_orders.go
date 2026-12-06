package service

import (
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
)

func (s GMService) GetOrders(userLogin string) ([]order.Order, error) {
	localOrders, err := s.store.GetOrdersByUser(userLogin)
	if err != nil {
		return nil, err
	}

	orders := make([]order.Order, len(localOrders))
	for i, localOrder := range localOrders {
		orders[i] = order.Order{
			Number:      localOrder.Number,
			Status:      localOrder.Status,
			Accrual:     localOrder.Accrual,
			Uploaded_at: datastorage.TimeToString(localOrder.Uploaded_at),
		}
	}

	return orders, nil
}
