package handler_test

import (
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
)

func TestHandleBalance(t *testing.T) {
	secret := "fixed_secret_key"

	// Add users to the Server. These tests rely on user registration happening without an error
	user1 := model.AuthData{
		Login:    "some_login_1",
		Password: "12345678",
	}
	user2 := model.AuthData{
		Login:    "some_login_2",
		Password: "12345679",
	}

	balance := make(map[string]points.Points)
	balance[user1.Login] = points.Points{
		Current:   42.5,
		Withdrawn: 34.3,
	}

	service := service.NewMockService(secret, map[string]accrualorder.AccrualOrder{}, map[string]error{}, balance)
	handler := handler.NewHandler(service)

	httpTS := httptest.NewServer(router.GMRouter(handler))
	defer httpTS.Close()

	user1Token := testutils.RegisterUser(t, httpTS, user1)
	user2Token := testutils.RegisterUser(t, httpTS, user2)

	type request struct {
		token   string
		balance *points.Points
	}
	type response struct {
		code int
	}

	// method will be used only if not empty
	tests := []struct {
		name   string
		req    request
		res    response
		method string
	}{
		{
			name: "happy path",
			req: request{
				token: user1Token,
				balance: &points.Points{
					Current:   42.5,
					Withdrawn: 34.3,
				},
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "new ('empty') user",
			req: request{
				token: user2Token,
				balance: &points.Points{
					Current:   0,
					Withdrawn: 0,
				},
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "wrong method",
			req: request{
				token: user1Token,
			},
			res: response{
				code: http.StatusMethodNotAllowed,
			},
			method: http.MethodDelete,
		},
		{
			name: "invalid token",
			req: request{
				token: "Invalid token",
			},
			res: response{
				code: http.StatusUnauthorized,
			},
		},
	}

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			var method = http.MethodGet
			if tst.method != "" {
				method = tst.method
			}

			headers := make(map[string]string)
			headers["Authorization"] = tst.req.token
			resp, respBody := testutils.TestRequestWithHeaders(t, httpTS, method, "/api/user/balance", nil, headers)

			assert.Equal(t, tst.res.code, resp.StatusCode)
			if tst.req.balance != nil {
				body := []byte(respBody)
				var balance points.Points
				err := json.Unmarshal(body, &balance)
				assert.NoError(t, err)
				assert.Equal(t, tst.req.balance.Current, balance.Current)
				assert.Equal(t, tst.req.balance.Withdrawn, balance.Withdrawn)
			}
		})
	}
}
