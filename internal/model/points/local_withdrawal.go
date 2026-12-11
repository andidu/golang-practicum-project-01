package points

import "time"

type LocalWithdrawal struct {
	Order       string
	Sum         float64
	ProcessedAt time.Time
}
