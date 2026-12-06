package service

import (
	"strconv"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
)

func (s GMService) GetOrders(userLogin string) ([]order.Order, error) {
	ordersIds, err := s.store.GetOrdersByUser(userLogin)
	if err != nil {
		return nil, err
	}

	orders := make([]order.Order, len(ordersIds))
	for i, id := range ordersIds {
		number := strconv.FormatUint(id, 10)
		accrualOrder, err := s.acc.GetOrder(number)
		if err != nil {
			return nil, err
		}

		if accrualOrder.Number == number {
			orders[i], err = accrualorder.ConvertToOrder(accrualOrder, "") // TODO
			if err != nil {
				return nil, err
			}
		} else {
			orders[i] = order.Order{
				Number:      number,
				Status:      order.NEW,
				Uploaded_at: "", // TODO
			}
		}
	}

	return orders, nil
}
