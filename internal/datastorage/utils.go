package datastorage

import (
	"crypto/rand"
	"time"

	"golang.org/x/crypto/argon2"
)

func ValidateOrderID(id string) bool {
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

func getSecureHash(value string, salt []byte) []byte {
	hash := argon2.IDKey([]byte(value), []byte(salt), 1, 64*1024, 4, 32)
	return hash
}

func generateSecureHash(value string) ([]byte, []byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, err
	}

	return getSecureHash(value, salt), salt, nil
}
