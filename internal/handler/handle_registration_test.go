package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
	"github.com/andidu/golang-practicum-project-01/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleRegistration(t *testing.T) {

	secret := "fixed_secret_key"
	service := service.NewMockService(secret, map[string]accrualorder.AccrualOrder{}, map[string]error{}, map[string]points.Points{})
	handler := handler.NewHandler(service)

	httpTS := httptest.NewServer(router.GMRouter(handler))
	defer httpTS.Close()

	type request struct {
		login    string
		password string
	}
	type response struct {
		code              int
		isAuthHeaderEmpty bool
	}

	service.NewUser("test_user", "test_psw")

	// method will be used only if not empty
	tests := []struct {
		name   string
		req    model.AuthData
		res    response
		method string
	}{
		{
			name: "happy path",
			req: model.AuthData{
				Login:    "some_login",
				Password: "some_psw",
			},
			res: response{
				code:              http.StatusOK,
				isAuthHeaderEmpty: false,
			},
		},
		{
			name: "adding user with existing login",
			req: model.AuthData{
				Login:    "test_user",
				Password: "different",
			},
			res: response{
				code:              http.StatusConflict,
				isAuthHeaderEmpty: true,
			},
		},
		{
			name: "adding user with existing login and the same login",
			req: model.AuthData{
				Login:    "test_user",
				Password: "test_psw",
			},
			res: response{
				code:              http.StatusConflict,
				isAuthHeaderEmpty: true,
			},
		},
		{
			name: "wrong method",
			req: model.AuthData{
				Login:    "new_user",
				Password: "some_psw",
			},
			res: response{
				code:              http.StatusMethodNotAllowed,
				isAuthHeaderEmpty: true,
			},
			method: http.MethodGet,
		},
		{
			name: "login is empty",
			req: model.AuthData{
				Login:    "",
				Password: "some_psw",
			},
			res: response{
				code:              http.StatusBadRequest,
				isAuthHeaderEmpty: true,
			},
		},
		{
			name: "password is empty",
			req: model.AuthData{
				Login:    "some_login",
				Password: "",
			},
			res: response{
				code:              http.StatusBadRequest,
				isAuthHeaderEmpty: true,
			},
		},
	}

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			var method = http.MethodPost
			if tst.method != "" {
				method = tst.method
			}
			body, err := json.Marshal(tst.req)
			require.NoError(t, err)
			resp, _ := testutils.TestRequestWithBody(t, httpTS, method, "/api/user/register", bytes.NewReader(body))

			assert.Equal(t, tst.res.code, resp.StatusCode)
			if tst.res.isAuthHeaderEmpty {
				assert.Empty(t, resp.Header.Get("Authorization"))
			} else {
				assert.NotEmpty(t, resp.Header.Get("Authorization"))
			}
		})
	}
}
