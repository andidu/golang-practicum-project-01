package main

import (
	"fmt"
	"net/http"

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

	flags := config.ParseGMConfig()

	service := service.NewService(flags.SecretKey)
	handler := handler.NewHandler(service)
	router := router.GMRouter(handler)

	err = http.ListenAndServe(flags.ServiceAddress, router)
	if err != nil {
		logger.GMLogger.Errorln("Server didn't start", err.Error())
	}
}
