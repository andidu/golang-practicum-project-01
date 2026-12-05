package service

// Returns user login if verification went successfully, "" otherwise.
func (s GMService) VerifyAuthorization(token string) (string, error) {
	return s.verifyToken(token)
}
