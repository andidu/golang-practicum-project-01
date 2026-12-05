package service

// Register a new user. Returns a token for subsequent user authorization and error
func (s GMService) NewUser(login, password string) (string, error) {
	if len(login) == 0 || len(password) == 0 {
		return "", ErrInvalidCredsFormat
	}

	ok := s.store.DoesUserExist(login)
	if ok {
		return "", ErrLoginTaken
	}

	s.store.NewUser(login, password)
	return generateToken(login, s.secretKey)
}
