package service

func (s GMService) VerifyAuthorization(token string) (bool, error) {
	return s.verifyToken(token)
}
