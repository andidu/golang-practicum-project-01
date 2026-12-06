package order

// Combination of data from LocalOrder and AccrualOrder
type Order struct {
	Number      string  `json:"number"`
	Status      string  `json:"status"`
	Accrual     float64 `json:"accrual,omitempty"`
	Uploaded_at string  `json:"uploaded_at"`
}
