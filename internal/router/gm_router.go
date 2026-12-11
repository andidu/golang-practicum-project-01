package router

import (
	"context"
	"net/http"

	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/go-chi/chi/v5"
)

func GMRouter(handler handler.GMHandler) *chi.Mux {
	mux := chi.NewRouter()

	mux.Use(func(h http.Handler) http.Handler {
		return verifyAuthorisation(h, handler)
	})

	mux.Post("/api/user/register", handler.HandleRegistration)
	mux.Post("/api/user/login", handler.HandleLogin)
	mux.Post("/api/user/orders", handler.HandlePostOrders)
	mux.Get("/api/user/orders", handler.HandleGetOrders)
	mux.Get("/api/user/balance", handler.HandleBalance)
	mux.Post("/api/user/balance/withdraw", handler.HandleBalanceWithdraw)
	mux.Get("/api/user/withdrawals", handler.HandleWithdrawals)

	return mux
}

func verifyAuthorisation(h http.Handler, gmH handler.GMHandler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/user/register" || r.URL.Path == "/api/user/login" {
			h.ServeHTTP(w, r)
		} else {
			login := gmH.VerifyAuthorization(w, r)
			if login == "" {
				return
			} else {
				ctx := context.WithValue(r.Context(), handler.LoginField, login)
				h.ServeHTTP(w, r.WithContext(ctx))
			}
		}
	}
	return http.HandlerFunc(f)
}
