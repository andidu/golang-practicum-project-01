package main

import (
	"fmt"

	"github.com/andidu/golang-practicum-project-01/internal/logger"
)

func main() {
	err := logger.InitGMLogger()
	if err != nil {
		panic(fmt.Sprintf("can't initialize zap logger: %v", err))
	}

}
