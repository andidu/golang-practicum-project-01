package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/andidu/golang-practicum-project-01/internal/model"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
	"github.com/andidu/golang-practicum-project-01/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleGetOrders(t *testing.T) {
	secret := "fixed_secret_key"

	// Pre-create order ids:
	registeredOrderId := uint64(4561261212345467)
	processingOrderId := uint64(6145261212345467)
	invalidOrderId := uint64(6126451212345467)
	processedOrderId := uint64(6126124512345467)
	newOrderId := uint64(6126121245345467)

	registeredAccrualOrder := accrualorder.AccrualOrder{
		Number: strconv.FormatUint(registeredOrderId, 10),
		Status: accrualorder.REGISTERED,
	}
	processingAccrualOrder := accrualorder.AccrualOrder{
		Number: strconv.FormatUint(processingOrderId, 10),
		Status: accrualorder.PROCESSING,
	}
	invalidAccrualOrder := accrualorder.AccrualOrder{
		Number: strconv.FormatUint(invalidOrderId, 10),
		Status: accrualorder.INVALID,
	}
	processedAccrualOrder := accrualorder.AccrualOrder{
		Number:  strconv.FormatUint(processedOrderId, 10),
		Status:  accrualorder.PROCESSED,
		Accrual: 500,
	}

	accruals := make(map[string]accrualorder.AccrualOrder)
	accruals[strconv.FormatUint(registeredOrderId, 10)] = registeredAccrualOrder
	accruals[strconv.FormatUint(processingOrderId, 10)] = processingAccrualOrder
	accruals[strconv.FormatUint(invalidOrderId, 10)] = invalidAccrualOrder
	accruals[strconv.FormatUint(processedOrderId, 10)] = processedAccrualOrder

	service := service.NewMockService(secret, accruals, map[string]error{})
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

	// Pre-populate server:
	for _, id := range []uint64{
		registeredOrderId, processingOrderId, invalidOrderId, processedOrderId, newOrderId,
	} {
		err := service.NewOrder(user1.Login, id)
		require.NoError(t, err)
	}

	type request struct {
		token string
	}
	type response struct {
		code   int
		orders []order.Order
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
				code: http.StatusOK,
				orders: []order.Order{
					accrualorder.ConvertToOrderTesting(t, registeredAccrualOrder, ""),
					accrualorder.ConvertToOrderTesting(t, processingAccrualOrder, ""),
					accrualorder.ConvertToOrderTesting(t, invalidAccrualOrder, ""),
					accrualorder.ConvertToOrderTesting(t, processedAccrualOrder, ""),
					{
						Number: strconv.FormatUint(newOrderId, 10),
						Status: order.NEW,
					},
				},
			},
		},
		{
			name: "user without orders",
			req: request{
				token: user2Token,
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
			resp, body := testutils.TestRequestWithHeaders(t, httpTS, method, "/api/user/orders", nil, headers)

			assert.Equal(t, tst.res.code, resp.StatusCode)

			if len(tst.res.orders) == 0 {
				return
			}

			bodyBytes := []byte(body)
			var orders []order.Order

			err := json.Unmarshal(bodyBytes, &orders)
			assert.NoError(t, err)
			assert.ElementsMatch(t, tst.res.orders, orders)
		})
	}
}
