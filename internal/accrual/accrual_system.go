package accrual

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type AccrualSystem struct {
	address string
	client  *http.Client
}

func NewAccrualSystem(address string) AccrualSystem {
	return AccrualSystem{
		address: address,
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (a AccrualSystem) GetOrder(orderID string) (accrualorder.AccrualOrder, error) {
	res, err := requestAccrualData(a.client, a.address, orderID)
	if err != nil {
		return accrualorder.AccrualOrder{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNoContent {
		return accrualorder.AccrualOrder{}, nil
	}
	if res.StatusCode == http.StatusTooManyRequests {
		cooldown, err := strconv.Atoi(res.Header.Get("Retry-After"))

		if err != nil {
			return accrualorder.AccrualOrder{}, err
		}

		return accrualorder.AccrualOrder{}, &ErrAccrualRateLimit{
			RetryAfter: cooldown,
		}
	}
	if res.StatusCode == http.StatusInternalServerError {
		return accrualorder.AccrualOrder{}, ErrInternalAccrual
	}

	bodyData, err := io.ReadAll(res.Body)
	if err != nil {
		return accrualorder.AccrualOrder{}, err
	}

	var ord accrualorder.AccrualOrder
	err = json.Unmarshal(bodyData, &ord)
	if err != nil {
		return accrualorder.AccrualOrder{}, err
	}

	return ord, err
}

func requestAccrualData(client *http.Client, accrualAddress string, orderID string) (*http.Response, error) {
	url := accrualAddress + "/api/orders/" + orderID

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	res, err := client.Do(req)
	return res, err
}
