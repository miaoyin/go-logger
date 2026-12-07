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
var _ Logger = (*NopLogger)(nil)

//NopLogger 空实现
type NopLogger struct{}

func (l *NopLogger) Debug(msg string, kvs ...any) {}
func (l *NopLogger) Info(msg string, kvs ...any)  {}
func (l *NopLogger) Warn(msg string, kvs ...any)  {}
func (l *NopLogger) Error(msg string, kvs ...any) {}
func (l *NopLogger) With(kvs ...any) Logger { return &NopLogger{} }
