package zap

import (
    "fmt"

    "github.com/miaoyin/go-logger"
    "go.uber.org/zap"
)

//zapLogger 适配通用接口
type zapLogger struct {
    raw *zap.Logger
}

func NewLogger(raw *zap.Logger) logger.Logger {
    return &zapLogger{raw: raw.WithOptions(zap.AddCallerSkip(1))}
}

//Debug 调试日志
// kvs支持zap.Field
func (z *zapLogger) Debug(msg string, kvs ...any) {
    z.raw.Debug(msg, KVvsToZapFields(kvs)...)
}

func (z *zapLogger) Info(msg string, kvs ...any) {
    z.raw.Info(msg, KVvsToZapFields(kvs)...)
}

func (z *zapLogger) Warn(msg string, kvs ...any) {
    z.raw.Warn(msg, KVvsToZapFields(kvs)...)
}

func (z *zapLogger) Error(msg string, kvs ...any) {
    z.raw.Error(msg, KVvsToZapFields(kvs)...)
}

func (z *zapLogger) With(kvs ...any) logger.Logger {
    newZap :=z.raw.With(KVvsToZapFields(kvs)...)
    return NewLogger(newZap)
}

func GetRawLogger(log logger.Logger) (*zap.Logger, bool){
    zapLog, ok := log.(*zapLogger)
    return zapLog.raw, ok
}

func KVvsToZapFields(kvs []any) []zap.Field {
    out := make([]zap.Field, 0, len(kvs)/2)
    i := 0
    for i < len(kvs) {
        // 如果本身已经是 zap.Field，直接追加
        if f, ok := kvs[i].(zap.Field); ok {
            out = append(out, f)
            i++
            continue
        }
        // 剩下的必须成对
        if i+1 >= len(kvs) {
            // 奇数兜底，标记坏字段
            out = append(out, zap.Any("!unpaired_key", kvs[i]))
            break
        }
        keyRaw := kvs[i]
        val := kvs[i+1]
        key, ok := keyRaw.(string)
        if !ok {
            key = fmt.Sprintf("!nonstring_key_%T", keyRaw)
        }
        out = append(out, zap.Any(key, val))
        i += 2
    }
    return out
}