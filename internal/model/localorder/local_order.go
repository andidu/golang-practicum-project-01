package localorder

import "time"

type LocalOrder struct {
	Number      string
	Status      string
	Accrual     float64
	Uploaded_at time.Time
}
