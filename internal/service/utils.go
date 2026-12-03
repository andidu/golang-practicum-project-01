package service

import "github.com/golang-jwt/jwt/v5"

func generateToken(login, secretKey string) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"login": login,
		},
	)

	var tokenString string
	var err error

	tokenString, err = token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (s GMService) verifyToken(tokenString string) (bool, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(s.secretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}))

	if err != nil {
		return false, err
	}

	if !token.Valid {
		return false, nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return false, nil
	}

	login, ok := claims["login"].(string)
	if !ok || len(login) == 0 {
		return false, nil
	}

	_, ok = s.userMap[login]
	if !ok {
		return false, nil
	}

	return true, nil
}
