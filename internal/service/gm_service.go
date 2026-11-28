package service

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
)

type GMService struct {
	// temporary in memory map of users: login -> password
	userMap   map[string]string
	secretKey string
}

// Create a new GMService
func NewService(secretKey string) GMService {
	return GMService{
		userMap:   map[string]string{},
		secretKey: secretKey,
	}
}

var ErrLoginTaken = errors.New("login is taken")
var ErrInvalidCredsFormat = errors.New("both login and password must not be are empty")
var ErrInvalidCreds = errors.New("invalid login+password pair")

// Register a new user. Returns a token for subsequent user authorization and error
func (s GMService) NewUser(login, password string) (string, error) {
	if len(login) == 0 || len(password) == 0 {
		return "", ErrInvalidCredsFormat
	}

	_, ok := s.userMap[login]
	if ok {
		return "", ErrLoginTaken
	}

	s.userMap[login] = password
	return generateToken(login, s.secretKey)
}

// Verify the user credentials are correct. Returns a token for subsequent user authorization and error
func (s GMService) VerifyUser(login, password string) (string, error) {
	if len(login) == 0 || len(password) == 0 {
		return "", ErrInvalidCredsFormat
	}

	p, ok := s.userMap[login]
	if ok && p == password {
		return generateToken(login, s.secretKey)
	}
	return "", ErrInvalidCreds
}

func generateToken(login, secretKey string) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"login": login,
		},
	)

	var tokenString string
	var err error

	if secretKey != "" {
		tokenString, err = token.SignedString([]byte(secretKey))
		if err != nil {
			return "", err
		}
	} else {
		tokenString = token.Raw
	}

	return tokenString, nil
}
