// Package logger предоставляет обёртку над zap.Logger с поддержкой контекста.
package logger

import (
	"context"

	"go.uber.org/zap"
)

type contextKey string

const (
	loggerKey    contextKey = "logger"
	requestIDKey contextKey = "requestID"
)

// Logger — обёртка над zap.Logger с поддержкой контекста и request-id.
type Logger struct {
	l *zap.Logger
}

// New создаёт новый Logger и сохраняет его в контексте.
func New(ctx context.Context) (context.Context, *Logger, error) {
	l, err := zap.NewProduction()
	if err != nil {
		return ctx, nil, err
	}
	wrapped := &Logger{l: l}
	ctx = context.WithValue(ctx, loggerKey, wrapped)
	return ctx, wrapped, nil
}

// GetLoggerFromCtx извлекает Logger из контекста. Возвращает nil, если логгер не найден.
func GetLoggerFromCtx(ctx context.Context) *Logger {
	if l, ok := ctx.Value(loggerKey).(*Logger); ok {
		return l
	}
	return nil
}

// GetOrCreateLoggerFromCtx возвращает Logger из контекста или создаёт новый production-логгер.
func GetOrCreateLoggerFromCtx(ctx context.Context) *Logger {
	if l := GetLoggerFromCtx(ctx); l != nil {
		return l
	}
	l, _ := zap.NewProduction()
	return &Logger{l: l}
}

func (l *Logger) withRequestID(ctx context.Context, fields []zap.Field) []zap.Field {
	if rid, ok := ctx.Value(requestIDKey).(string); ok && rid != "" {
		fields = append(fields, zap.String(string(requestIDKey), rid))
	}
	return fields
}

// Debug логирует сообщение уровня Debug.
func (l *Logger) Debug(ctx context.Context, msg string, fields ...zap.Field) {
	l.l.Debug(msg, l.withRequestID(ctx, fields)...)
}

// Info логирует сообщение уровня Info.
func (l *Logger) Info(ctx context.Context, msg string, fields ...zap.Field) {
	l.l.Info(msg, l.withRequestID(ctx, fields)...)
}

// Warn логирует сообщение уровня Warn.
func (l *Logger) Warn(ctx context.Context, msg string, fields ...zap.Field) {
	l.l.Warn(msg, l.withRequestID(ctx, fields)...)
}

// Error логирует сообщение уровня Error.
func (l *Logger) Error(ctx context.Context, msg string, fields ...zap.Field) {
	l.l.Error(msg, l.withRequestID(ctx, fields)...)
}

// Fatal логирует сообщение уровня Fatal и завершает процесс.
func (l *Logger) Fatal(ctx context.Context, msg string, fields ...zap.Field) {
	l.l.Fatal(msg, l.withRequestID(ctx, fields)...)
}
