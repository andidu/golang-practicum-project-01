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
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
	"github.com/andidu/golang-practicum-project-01/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleGetOrders(t *testing.T) {
	secret := "fixed_secret_key"
	var testTime = time.Now()

	// Pre-create order ids:
	registeredOrderId := "4561261212345467"
	processingOrderId := "6145261212345467"
	invalidOrderId := "6126451212345467"
	processedOrderId := "6126124512345467"
	newOrderId := "6126121245345467"

	registeredAccrualOrder := accrualorder.AccrualOrder{
		Number: registeredOrderId,
		Status: accrualorder.REGISTERED,
	}
	processingAccrualOrder := accrualorder.AccrualOrder{
		Number: processingOrderId,
		Status: accrualorder.PROCESSING,
	}
	invalidAccrualOrder := accrualorder.AccrualOrder{
		Number: invalidOrderId,
		Status: accrualorder.INVALID,
	}
	processedAccrualOrder := accrualorder.AccrualOrder{
		Number:  processedOrderId,
		Status:  accrualorder.PROCESSED,
		Accrual: 500,
	}

	accruals := make(map[string]accrualorder.AccrualOrder)
	accruals[registeredOrderId] = registeredAccrualOrder
	accruals[processingOrderId] = processingAccrualOrder
	accruals[invalidOrderId] = invalidAccrualOrder
	accruals[processedOrderId] = processedAccrualOrder

	service := service.NewMockService(secret, accruals, map[string]error{}, map[string]points.Points{})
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
	for i, id := range []string{
		newOrderId, processedOrderId, invalidOrderId, processingOrderId, registeredOrderId,
	} {
		err := service.NewOrder(user1.Login, id, testTime.Add(time.Duration(i-4)*time.Hour))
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
					accrualorder.ConvertToOrderTesting(t, registeredAccrualOrder, datastorage.TimeToString(testTime)),
					accrualorder.ConvertToOrderTesting(t, processingAccrualOrder, datastorage.TimeToString(testTime.Add(-1*time.Hour))),
					accrualorder.ConvertToOrderTesting(t, invalidAccrualOrder, datastorage.TimeToString(testTime.Add(-2*time.Hour))),
					accrualorder.ConvertToOrderTesting(t, processedAccrualOrder, datastorage.TimeToString(testTime.Add(-3*time.Hour))),
					{
						Number:      newOrderId,
						Status:      order.NEW,
						Uploaded_at: datastorage.TimeToString(testTime.Add(-4 * time.Hour)),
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

			// Block until background order update has finished
			if len(tst.res.orders) > 0 {
				require.Eventually(t, func() bool {
					got, err := service.GetOrders(user1.Login)
					return err == nil && assert.ObjectsAreEqual(tst.res.orders, got)
				}, time.Second, 10*time.Millisecond)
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
			assert.Equal(t, tst.res.orders, orders)
		})
	}
}
