package logger

import (
	"go.uber.org/zap"
)

var GMLogger *zap.SugaredLogger

// Initializes GMLogger. Should be called at the beginning of main
func InitGMLogger() error {
	gmLogger, err := zap.NewDevelopment()
	if err != nil {
		return err
	}

	GMLogger = gmLogger.Sugar()
	return nil
}
