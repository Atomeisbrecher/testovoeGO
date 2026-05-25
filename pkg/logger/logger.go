package logger

import (
	"go.uber.org/zap"
)

//Приветствуется: логгирование

func NewApiLogger() *zap.Logger {
	logger, _ := zap.NewProduction()
	return logger
}
