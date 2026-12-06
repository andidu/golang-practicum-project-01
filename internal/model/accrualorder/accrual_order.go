package accrualorder

import (
	"errors"
	"testing"

	"github.com/andidu/golang-practicum-project-01/internal/model/order"
	"github.com/stretchr/testify/require"
)

type AccrualOrder struct {
	Number  string  `json:"order"`
	Status  string  `json:"status"`
	Accrual float64 `json:"accrual,omitempty"`
}

var ErrInvalidAccrualStatus = errors.New("invalid accrual order status")

func ConvertAccuralStatusToOrderstatus(aStatus string) (string, error) {
	var status string

	switch aStatus {
	case REGISTERED:
		status = order.PROCESSING
	case PROCESSING:
		status = order.PROCESSING
	case INVALID:
		status = order.INVALID
	case PROCESSED:
		status = order.PROCESSED
	default:
		return "", ErrInvalidAccrualStatus
	}

	return status, nil
}

func ConvertToOrder(a AccrualOrder, uploadedAt string) (order.Order, error) {
	var status string

	switch a.Status {
	case REGISTERED:
		status = order.PROCESSING
	case PROCESSING:
		status = order.PROCESSING
	case INVALID:
		status = order.INVALID
	case PROCESSED:
		status = order.PROCESSED
	default:
		return order.Order{}, ErrInvalidAccrualStatus
	}

	return order.Order{
		Number:      a.Number,
		Status:      status,
		Accrual:     a.Accrual,
		Uploaded_at: uploadedAt,
	}, nil
}

func ConvertToOrderTesting(t *testing.T, a AccrualOrder, uploadedAt string) order.Order {
	order, err := ConvertToOrder(a, uploadedAt)
	require.NoError(t, err)

	return order
}
