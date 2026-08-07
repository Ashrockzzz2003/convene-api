package logger

import (
	"context"
	"fmt"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Optionally, log to a file. This is not preferred as all logs should be sent
// to STDOUT or STDERR when running apps.
const logFilePath = "app.log"

// In some cases, a Logger interface would be introduced but that is not done
// for this application because a reusable logging library is not being written
// where the logger itself would be mocked away or substitued with other packages
// that satisfy the interface. While this can help in testing the functions,
// that kind of test-coverage is not something that we are looking for.
//
// In-case such expectations arise, a "Logger" interface would need to be
// created an the existing implementation would be converted to "*implLogger"

type Logger struct {
	log   *zap.Logger
	level zap.AtomicLevel
}

func New(appId, env, level string, file bool) (*Logger, error) {
	atomicLevel := parseLevelString(level)

	outputPaths := []string{"stdout"}
	errOutputPaths := []string{"stdout"}

	if file {
		outputPaths = append(outputPaths, logFilePath)
		errOutputPaths = append(errOutputPaths, logFilePath)
	}

	if env == "dev" {
		cfg := zap.NewDevelopmentConfig()
		cfg.Level = atomicLevel
		cfg.OutputPaths = outputPaths
		cfg.ErrorOutputPaths = errOutputPaths
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder

		return &Logger{
			log: zap.Must(cfg.Build(
				zap.AddCaller(),
				zap.AddCallerSkip(1),
				zap.AddStacktrace(zapcore.InvalidLevel),
				zap.Fields(zap.String("app_id", appId)),
			)),
			level: atomicLevel,
		}, nil
	}

	cfg := zap.Config{
		Level:            atomicLevel,
		Development:      false,
		Encoding:         "json",
		OutputPaths:      outputPaths,
		ErrorOutputPaths: errOutputPaths,
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:       "timestamp",
			LevelKey:      "level",
			NameKey:       "logger",
			MessageKey:    "message",
			StacktraceKey: "stacktrace",
			EncodeLevel:   zapcore.LowercaseLevelEncoder,
			EncodeTime:    zapcore.RFC3339TimeEncoder,
		},
	}

	zl, err := cfg.Build(
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.Fields(
			zap.String("app_id", appId),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}

	return &Logger{
		log:   zl,
		level: atomicLevel,
	}, nil
}

func parseLevelString(level string) zap.AtomicLevel {
	switch strings.ToLower(level) {
	case "debug":
		return zap.NewAtomicLevelAt(zapcore.DebugLevel)
	case "info":
		return zap.NewAtomicLevelAt(zapcore.InfoLevel)
	case "warn", "warning":
		return zap.NewAtomicLevelAt(zapcore.WarnLevel)
	case "error":
		return zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	case "fatal":
		return zap.NewAtomicLevelAt(zapcore.FatalLevel)
	case "panic":
		return zap.NewAtomicLevelAt(zapcore.PanicLevel)
	default:
		return zap.NewAtomicLevelAt(zapcore.InfoLevel)
	}
}

func (l *Logger) With(fields ...Field) *Logger {
	return &Logger{
		log:   l.log.With(fields...),
		level: l.level,
	}
}

func (l *Logger) Named(name literals.Namespace) *Logger {
	return &Logger{
		log:   l.log.Named(string(name)),
		level: l.level,
	}
}

func (l *Logger) SetLevel(level zapcore.Level) {
	l.level.SetLevel(level)
}

func (l *Logger) Sync() error {
	return l.log.Sync()
}

func (l *Logger) Debug(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Debug(msg, fields...)
}

func (l *Logger) Info(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Info(msg, fields...)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Warn(msg, fields...)
}

func (l *Logger) Error(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Error(msg, fields...)
}

func (l *Logger) Fatal(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Fatal(msg, fields...)
}

func (l *Logger) Panic(ctx context.Context, msg string, fields ...Field) {
	fields = GetFieldsFromContext(ctx, fields)
	l.log.Panic(msg, fields...)
}
