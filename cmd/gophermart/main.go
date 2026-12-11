package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/andidu/golang-practicum-project-01/internal/config"
	"github.com/andidu/golang-practicum-project-01/internal/handler"
	"github.com/andidu/golang-practicum-project-01/internal/logger"
	"github.com/andidu/golang-practicum-project-01/internal/router"
	"github.com/andidu/golang-practicum-project-01/internal/service"
)

func main() {
	err := logger.InitGMLogger()
	if err != nil {
		panic(fmt.Sprintf("can't initialize zap logger: %v", err))
	}

	flags, err := config.ParseGMConfig()
	if err != nil {
		panic(fmt.Sprintf("unable to parse config: %v", err))
	}

	var ctx, stop = signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	service, err := service.NewGMService(ctx, flags.SecretKey, flags.DBURI, flags.AccrualAddress)
	if err != nil {
		panic(fmt.Sprintf("unable to initialize service: %v", err))
	}
	handler := handler.NewHandler(service)
	router := router.GMRouter(handler)

	err = http.ListenAndServe(flags.ServiceAddress, router)
	if err != nil {
		logger.GMLogger.Errorln("Server didn't start", err.Error())
	}
}
