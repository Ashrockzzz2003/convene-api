package logger

import (
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	zapLogger *zap.Logger
	level     *zap.AtomicLevel
}

type config struct {
	zap.Config
	callerSkip int
	writer     zapcore.WriteSyncer
}

type options func(*config) error

var defaultLogger *Logger

func init() {
	var err error
	defaultLogger, err = NewLogger()
	if err != nil {
		panic(err)
	}
}

func parseLevelString(level string) zapcore.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn", "warning":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	case "fatal":
		return zapcore.FatalLevel
	case "panic":
		return zapcore.PanicLevel
	default:
		return zapcore.InfoLevel
	}
}
