package testutils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/stretchr/testify/require"
)

func RegisterUser(t *testing.T, ts *httptest.Server, user model.AuthData) string {
	body, err := json.Marshal(user)
	require.NoError(t, err)
	r, _ := TestRequestWithBody(t, ts, http.MethodPost, "/api/user/register", bytes.NewReader(body))
	require.Equal(t, r.StatusCode, http.StatusOK)
	userToken := r.Header.Get("Authorization")
	require.NotEmpty(t, userToken)

	return userToken
}
