package logger

import (
	"fmt"
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	appErr "github.com/Bumbeee/api-service-qa/internal/errors"
)

var (
	instance *zap.Logger
	once     sync.Once
)

func Get() *zap.Logger {
	once.Do(func() {
		base := os.Getenv("LOG_FILE_BASE_NAME")
		if base == "" {
			base = "app"
		}

		tsFormat := os.Getenv("LOG_FILE_TS_FORMAT")
		if tsFormat == "" {
			tsFormat = "2020-01-02_15-04-05"
		}

		timestamp := time.Now().Format(tsFormat)
		logFile := fmt.Sprintf("%s_%s.log", base, timestamp)

		file, err := os.Create(logFile)
		if err != nil {
			panic(fmt.Sprintf("%v: %v", appErr.ErrLoggerFileCreationFailed, err))
		}

		writeSyncer := zapcore.AddSync(file)

		encoderCfg := zap.NewDevelopmentEncoderConfig()
		encoderCfg.TimeKey = "time"
		encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
		encoder := zapcore.NewConsoleEncoder(encoderCfg)

		core := zapcore.NewCore(encoder, writeSyncer, zapcore.InfoLevel)
		instance = zap.New(core, zap.AddCaller())
	})
	return instance
}
