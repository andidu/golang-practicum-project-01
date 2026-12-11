package accrual

import (
	"context"
	"errors"
	"fmt"

	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
)

type Accrual interface {
	GetOrder(ctx context.Context, orderID string) (accrualorder.AccrualOrder, error)
}

var ErrInternalAccrual = errors.New("internal accrual error")

type ErrAccrualRateLimit struct {
	RetryAfter int
}

func (e *ErrAccrualRateLimit) Error() string {
	return fmt.Sprintf("too many requests to accrual: retry after %d seconds", e.RetryAfter)
}
