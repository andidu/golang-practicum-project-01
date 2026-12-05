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

// Returns user login if verification went successfully, "" otherwise.
func (s GMService) verifyToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(s.secretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Name}))

	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", nil
	}

	login, ok := claims["login"].(string)
	if !ok || len(login) == 0 {
		return "", nil
	}

	ok, err = s.store.DoesUserExist(login)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}

	return login, nil
}
