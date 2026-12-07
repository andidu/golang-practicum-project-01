package service

import "github.com/andidu/golang-practicum-project-01/internal/datastorage"

// Register a new user. Returns a token for subsequent user authorization and error
func (s GMService) NewUser(login, password string) (string, error) {
	if len(login) == 0 || len(password) == 0 {
		return "", ErrInvalidCredsFormat
	}

	ok, err := s.store.DoesUserExist(login)
	if err != nil {
		return "", err
	}
	if ok {
		return "", datastorage.ErrLoginTaken
	}

	err = s.store.NewUser(login, password)
	if err != nil {
		return "", err
	}
	return generateToken(login, s.secretKey)
}
