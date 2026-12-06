package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/datastorage"
	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
	"github.com/andidu/golang-practicum-project-01/internal/testutils"
	"github.com/stretchr/testify/assert"
)

func TestHandleGetWithdrawals(t *testing.T) {
	secret := "fixed_secret_key"

	user1 := model.AuthData{
		Login:    "some_login_1",
		Password: "12345678",
	}
	user2 := model.AuthData{
		Login:    "some_login_2",
		Password: "qwertyui",
	}
	user3 := model.AuthData{
		Login:    "some_login_3",
		Password: "/.,mnbvc",
	}

	// Pre-create order ids:
	w1 := points.LocalWithdrawal{
		Order:       "4561261212345467",
		Sum:         34.3,
		ProcessedAt: time.Now().Add(-1 * time.Hour),
	}
	w2 := points.LocalWithdrawal{
		Order:       "6145261212345467",
		Sum:         11109,
		ProcessedAt: time.Now().Add(-2 * time.Hour),
	}
	w3 := points.LocalWithdrawal{
		Order:       "6126451212345467",
		Sum:         1.09,
		ProcessedAt: time.Now().Add(-5 * time.Hour),
	}
	w4 := points.LocalWithdrawal{
		Order:       "6126124512345467",
		Sum:         42,
		ProcessedAt: time.Now().Add(-12 * time.Hour),
	}
	w5 := points.LocalWithdrawal{
		Order:       "6126121245345467",
		Sum:         404,
		ProcessedAt: time.Now().Add(-1 * time.Hour),
	}

	withdrawals := make(map[string][]points.LocalWithdrawal)
	withdrawals[user1.Login] = []points.LocalWithdrawal{
		w2, w1, w3, // unsorted
	}
	withdrawals[user2.Login] = []points.LocalWithdrawal{
		w4, w5, // unsorted
	}

	service := service.NewMockService(secret, service.NewMockServiceData().WithWithdrawals(withdrawals))
	handler := handler.NewHandler(service)

	httpTS := httptest.NewServer(router.GMRouter(handler))
	defer httpTS.Close()

	user1Token := testutils.RegisterUser(t, httpTS, user1)
	user2Token := testutils.RegisterUser(t, httpTS, user2)
	user3Token := testutils.RegisterUser(t, httpTS, user3)

	type request struct {
		token string
	}
	type response struct {
		code        int
		withdrawals []points.LocalWithdrawal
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
			},
			res: response{
				code:        http.StatusOK,
				withdrawals: []points.LocalWithdrawal{w1, w2, w3},
			},
		},
		{
			name: "happy path 2",
			req: request{
				token: user2Token,
			},
			res: response{
				code:        http.StatusOK,
				withdrawals: []points.LocalWithdrawal{w5, w4},
			},
		},
		{
			name: "happy path 3 - new user",
			req: request{
				token: user3Token,
			},
			res: response{
				code: http.StatusNoContent,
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
			resp, body := testutils.TestRequestWithHeaders(t, httpTS, method, "/api/user/withdrawals", nil, headers)

			assert.Equal(t, tst.res.code, resp.StatusCode)

			if len(tst.res.withdrawals) == 0 {
				return
			}

			bodyBytes := []byte(body)
			var withdrawals []points.Withdrawal

			err := json.Unmarshal(bodyBytes, &withdrawals)
			assert.NoError(t, err)

			var ws = make([]points.Withdrawal, len(tst.res.withdrawals))
			for i, w := range tst.res.withdrawals {
				ws[i] = points.Withdrawal{
					Order:       w.Order,
					Sum:         w.Sum,
					ProcessedAt: datastorage.TimeToString(w.ProcessedAt),
				}
			}

			assert.Equal(t, ws, withdrawals)
		})
	}
}
