package logger

import (
	"go.uber.org/zap"
)

var log *zap.SugaredLogger

func Init() {
	zapLogger, _ := zap.NewProduction()
	log = zapLogger.Sugar()
}

func Get() *zap.SugaredLogger {
	if log == nil {
		Init()
	}
	return log
}

func Sync() {
	if log != nil {
		_ = log.Sync()
	}
}
