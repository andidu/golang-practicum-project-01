package router

import (
	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/go-chi/chi/v5"
)

func GMRouter(handler handler.GMHandler) *chi.Mux {
	mux := chi.NewRouter()

	mux.Post("/api/user/register", handler.HandleRegistration)
	mux.Post("/api/user/login", handler.HandleLogin)
	mux.Post("/api/user/orders", handler.HandlePostOrders)
	mux.Get("/api/user/orders", handler.HandleGetOrders)
	mux.Get("/api/user/balance", handler.HandleBalance)
	mux.Post("/api/user/balance/withdraw", handler.HandleBalanceWithdraw)
	mux.Get("/api/user/withdrawals", handler.HandleWithdrawals)

	return mux
}
