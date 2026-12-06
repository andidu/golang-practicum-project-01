package handler_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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

func TestHandlePostOrders(t *testing.T) {
	secret := "fixed_secret_key"
	service := service.NewMockService(secret, map[string]accrualorder.AccrualOrder{}, map[string]error{}, map[string]points.Points{})
	handler := handler.NewHandler(service)

	httpTS := httptest.NewServer(router.GMRouter(handler))
	defer httpTS.Close()

	// Add users to the Server. These tests rely on user registration happening without an error
	user1 := model.AuthData{
		Login:    "some_login_1",
		Password: "12345678",
	}
	user1Token := testutils.RegisterUser(t, httpTS, user1)

	user2 := model.AuthData{
		Login:    "some_login_2",
		Password: "qwertyui",
	}
	user2Token := testutils.RegisterUser(t, httpTS, user2)

	// Pre-create order ids:
	validNewOrderId := "4561261212345467"
	validExistingOrderId := "6145261212345467"
	invalidOrderId := "4561261212345464"

	// Pre-populate server:
	err := service.NewOrder(user1.Login, validExistingOrderId, time.Now())
	require.NoError(t, err)

	type request struct {
		token   string
		orderId string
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
				token:   user1Token,
				orderId: validNewOrderId,
			},
			res: response{
				code: http.StatusAccepted,
			},
		},
		{
			name: "adding order again",
			req: request{
				token:   user1Token,
				orderId: validExistingOrderId,
			},
			res: response{
				code: http.StatusOK,
			},
		},
		{
			name: "adding order that was registered by another user",
			req: request{
				token:   user2Token,
				orderId: validExistingOrderId,
			},
			res: response{
				code: http.StatusConflict,
			},
		},
		{
			name: "invalid order",
			req: request{
				token:   user1Token,
				orderId: invalidOrderId,
			},
			res: response{
				code: http.StatusUnprocessableEntity,
			},
		},
		{
			name: "wrong method",
			req: request{
				token:   user1Token,
				orderId: validNewOrderId,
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
				orderId: validNewOrderId,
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
			resp, _ := testutils.TestRequestWithHeaders(t, httpTS, method, "/api/user/orders", bytes.NewReader([]byte(tst.req.orderId)), headers)

			assert.Equal(t, tst.res.code, resp.StatusCode)
		})
	}
}
