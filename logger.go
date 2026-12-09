package logger

import (
    "context"
)

type Logger interface {
    Debug(msg string, kvs ...any)
    Info(msg string, kvs ...any)
    Warn(msg string, kvs ...any)
    Error(msg string, kvs ...any)
    With(kvs ...any) Logger
}

type ContextLogger interface {
    Logger
    WithContext(ctx context.Context) Logger
}

//--------------------------------------------
//  空实现
//--------------------------------------------
var _ Logger = (*NoopLogger)(nil)

//NoopLogger 空实现
type NoopLogger struct{}

func (l *NoopLogger) Debug(msg string, kvs ...any) {}
func (l *NoopLogger) Info(msg string, kvs ...any)  {}
func (l *NoopLogger) Warn(msg string, kvs ...any)  {}
func (l *NoopLogger) Error(msg string, kvs ...any) {}
func (l *NoopLogger) With(kvs ...any) Logger { return &NoopLogger{} }
