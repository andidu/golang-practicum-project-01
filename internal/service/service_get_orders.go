package service

import (
	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
)

func (s GMService) GetOrders(userLogin string) ([]order.Order, error) {
	localOrders, err := s.store.GetOrdersByUser(userLogin)
	if err != nil {
		return nil, err
	}

	orders := make([]order.Order, len(localOrders))
	for i, id := range localOrders {
		localOrder := id
		accrualOrder, err := s.acc.GetOrder(localOrder.Number)
		if err != nil {
			return nil, err
		}

		if accrualOrder.Number == localOrder.Number {
			orders[i], err = accrualorder.ConvertToOrder(accrualOrder, datastorage.TimeToString(localOrder.Uploaded_at))
			if err != nil {
				return nil, err
			}
		} else {
			orders[i] = order.Order{
				Number:      localOrder.Number,
				Status:      order.NEW,
				Uploaded_at: datastorage.TimeToString(localOrder.Uploaded_at),
			}
		}
	}

	return orders, nil
}
