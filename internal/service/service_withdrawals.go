package service

import (
	"sort"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
)

func (s GMService) GetWithdrawals(login string) ([]points.Withdrawal, error) {
	ws, err := s.store.GetWithdrawals(login)
	if err != nil {
		return nil, err
	}

	sort.Slice(ws, func(i, j int) bool {
		return ws[i].ProcessedAt.Compare(ws[j].ProcessedAt) > 0
	})

	withdrawals := make([]points.Withdrawal, len(ws))
	for i, w := range ws {
		withdrawals[i] = points.Withdrawal{
			Order:       w.Order,
			Sum:         w.Sum,
			ProcessedAt: datastorage.TimeToString(w.ProcessedAt),
		}
	}

	return withdrawals, nil
}
