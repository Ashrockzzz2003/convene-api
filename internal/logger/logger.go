package logger

import (
	"context"
	"fmt"
	"strings"

	"github.com/IAmRiteshKoushik/convene-platform/internal/literals"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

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

func New(appId, level string) (*Logger, error) {
	atomicLevel := parseLevelString(level)

	cfg := zap.Config{
		Level:            atomicLevel,
		Development:      false,
		Encoding:         "json",
		OutputPaths:      []string{"stdout"},
		ErrorOutputPaths: []string{"stdout"},
		EncoderConfig: zapcore.EncoderConfig{
			TimeKey:       "timestamp",
			LevelKey:      "level",
			NameKey:       "logger",
			MessageKey:    "message",
			StacktraceKey: "stacktrace",
			EncodeLevel:   zapcore.LowercaseLevelEncoder,
		},
	}

	zl, err := cfg.Build(
		zap.AddCaller(),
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
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Debug(msg, fields...)
}

func (l *Logger) Info(ctx context.Context, msg string, fields ...Field) {
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Info(msg, fields...)
}

func (l *Logger) Warn(ctx context.Context, msg string, fields ...Field) {
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Warn(msg, fields...)
}

func (l *Logger) Error(ctx context.Context, msg string, fields ...Field) {
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Error(msg, fields...)
}

func (l *Logger) Fatal(ctx context.Context, msg string, fields ...Field) {
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Fatal(msg, fields...)
}

func (l *Logger) Panic(ctx context.Context, msg string, fields ...Field) {
	fields = append(GetFieldsFromContext(ctx), fields...)
	l.log.Panic(msg, fields...)
}
