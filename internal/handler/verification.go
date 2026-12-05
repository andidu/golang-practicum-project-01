package handler

import (
	"net/http"
	"strings"
)

// Works as a normal URL handler and returns user token if verification was successful, "" otherwise.
func (h GMHandler) VerifyAuthorization(w http.ResponseWriter, r *http.Request) string {
	var authHeader = r.Header.Get("Authorization")
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		respondWithCode(w, http.StatusUnauthorized)
		return ""
	}

	login, err := h.service.VerifyAuthorization(parts[1])

	if err != nil || login == "" {
		respondWithCode(w, http.StatusUnauthorized)
		return ""
	}

	return login
}

// Returns login if present in request context. Otherwise responds with 401 and returns ""
func (h GMHandler) getLogin(w http.ResponseWriter, r *http.Request) string {
	var login, ok = r.Context().Value(LoginField).(string)
	if !ok || login == "" {
		respondWithCode(w, http.StatusUnauthorized)
		return ""
	}

	return login
}
