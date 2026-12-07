package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
	"github.com/andidu/golang-practicum-project-01/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleBalanceWithdraw(t *testing.T) {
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

	balance := make(map[string]points.Points)
	balance[user1.Login] = points.Points{
		Current:   42.5,
		Withdrawn: 34.3,
	}
	balance[user3.Login] = points.Points{
		Current: 100,
	}
	orderTime := time.Now().Add(-4 * time.Hour)
	orderID := "6145261212345467"
	withdrawals := make(map[string][]points.LocalWithdrawal)
	withdrawals[user1.Login] = []points.LocalWithdrawal{
		{
			Order:       orderID,
			Sum:         34.3,
			ProcessedAt: orderTime,
		},
	}
	service := service.NewMockService(secret, service.NewMockServiceData().WithBalance(balance).WithWithdrawals(withdrawals))
	h := handler.NewHandler(service)

	httpTS := httptest.NewServer(router.GMRouter(h))
	defer httpTS.Close()

	user1Token := testutils.RegisterUser(t, httpTS, user1)
	user2Token := testutils.RegisterUser(t, httpTS, user2)
	user3Token := testutils.RegisterUser(t, httpTS, user3)

	// Pre-create order ids:
	validNewOrderID := "4561261212345467"
	invalidOrderID := "4561261212345465"

	// Pre-populate server:
	err := service.NewOrder(user1.Login, orderID, orderTime)
	require.NoError(t, err)

	type request struct {
		token   string
		login   string
		orderID string
		sum     any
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
			name: "happy path - int",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: validNewOrderID,
				sum:     10,
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "happy path - float",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: validNewOrderID,
				sum:     10.5,
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "happy path - first withdrawal works",
			req: request{
				token:   user3Token,
				login:   user3.Login,
				orderID: validNewOrderID,
				sum:     10.5,
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "new user can't withdraw",
			req: request{
				token:   user2Token,
				login:   user2.Login,
				orderID: validNewOrderID,
				sum:     10.5,
			},
			res: response{
				code: http.StatusPaymentRequired,
			},
		},
		{
			name: "trying to withdraw too much",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: validNewOrderID,
				sum:     1000,
			},
			res: response{
				code: http.StatusPaymentRequired,
			},
		},
		{
			name: "invalid sum",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: validNewOrderID,
				sum:     "invalid",
			},
			res: response{
				code: http.StatusBadRequest,
			},
		},
		{
			name: "using the same order id",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: orderID,
				sum:     10.4,
			},
			res: response{
				code: http.StatusConflict,
			},
		},
		{
			name: "invalid order",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: invalidOrderID,
				sum:     10.5,
			},
			res: response{
				code: http.StatusUnprocessableEntity,
			},
		},
		{
			name: "wrong method",
			req: request{
				token:   user1Token,
				login:   user1.Login,
				orderID: validNewOrderID,
			},
			res: response{
				code: http.StatusMethodNotAllowed,
			},
			method: http.MethodDelete,
		},
		{
			name: "invalid token",
			req: request{
				token:   "Invalid token",
				login:   user1.Login,
				orderID: validNewOrderID,
			},
			res: response{
				code: http.StatusUnauthorized,
			},
		},
	}

	for _, tst := range tests {
		t.Run(tst.name, func(t *testing.T) {
			var method = http.MethodPost
			if tst.method != "" {
				method = tst.method
			}

			headers := make(map[string]string)
			headers["Authorization"] = tst.req.token

			body, err := json.Marshal(struct {
				Order string `json:"order"`
				Sum   any    `json:"sum"`
			}{
				Order: tst.req.orderID,
				Sum:   tst.req.sum,
			})

			assert.NoError(t, err)

			before, err := service.GetBalance(tst.req.login)
			require.NoError(t, err)

			historyBefore, err := service.GetWithdrawals(tst.req.login)
			require.NoError(t, err)

			resp, _ := testutils.TestRequestWithHeaders(t, httpTS, method, "/api/user/balance/withdraw", bytes.NewReader(body), headers)

			assert.Equal(t, tst.res.code, resp.StatusCode)

			after, err := service.GetBalance(tst.req.login)
			require.NoError(t, err)

			historyAfter, err := service.GetWithdrawals(tst.req.login)
			require.NoError(t, err)

			if tst.res.code == http.StatusOK {
				var amount float64

				switch v := tst.req.sum.(type) {
				case int:
					amount = float64(v)
				case float64:
					amount = v
				default:
					t.Fatalf("invalid state: sum is not int nor float")
				}

				assert.InDelta(t, before.Current-amount, after.Current, 1e-9)
				assert.InDelta(t, before.Withdrawn+amount, after.Withdrawn, 1e-9)

				require.Len(t, historyAfter, len(historyBefore)+1)
				assert.Equal(t, tst.req.orderID, historyAfter[0].Order)
				assert.InDelta(t, amount, historyAfter[0].Sum, 1e-9)
			} else {
				assert.Equal(t, before, after)
				assert.Equal(t, historyBefore, historyAfter)
			}
		})
	}
}
