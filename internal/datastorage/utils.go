package datastorage

import "time"

func ValidateOrderId(id string) bool {
	if len(id) == 0 {
		return false
	}

	for _, digit := range id {
		if digit > '9' || digit < '0' {
			return false
		}
	}

	return true
}

func TimeToString(t time.Time) string {
	return t.Format(time.RFC3339)
}

func StringToTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}
