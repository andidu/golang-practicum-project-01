package service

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
