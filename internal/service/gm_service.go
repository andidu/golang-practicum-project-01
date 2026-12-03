package service

import (
	"errors"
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
