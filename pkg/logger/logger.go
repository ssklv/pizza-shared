package logger

import (
	"go.uber.org/zap"
)

var Logger *zap.Logger

func InitLogger() {
	var err error
	if Logger, err = zap.NewDevelopment(); err != nil {
		panic("failed to initialize logger" + err.Error())
	}

}
