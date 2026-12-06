package accrual

import (
	"sync"
	"time"
)

type cooldown struct {
	mutex *sync.Mutex
	until time.Time
}
