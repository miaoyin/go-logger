package zap

import (
    "github.com/miaoyin/go-logger"
    "go.uber.org/zap/zapcore"
)

var _ zapcore.Core = (*FilterCore)(nil)

type FilterCore struct {
    inner zapcore.Core
    filter *logger.FilterRule
}

func WrapFilterCore(inner zapcore.Core, filter *logger.FilterRule)*FilterCore{
    return &FilterCore{
        inner: inner,
        filter: filter,
    }
}

func (s *FilterCore) Enabled(level zapcore.Level) bool {
    return s.inner.Enabled(level)
}

func (s *FilterCore) With(fields []zapcore.Field) zapcore.Core {
    return s.inner.With(fields)
}

func (s *FilterCore) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
    if !matchByLoggerName(entry, s.filter){
        return ce
    }
    return s.inner.Check(entry, ce)
}

func (s *FilterCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
    return s.inner.Write(entry, fields)
}

func (s *FilterCore) Sync() error {
    return s.inner.Sync()
}

//matchByLoggerName 过滤
func matchByLoggerName(e zapcore.Entry, rule *logger.FilterRule) bool {
    if rule == nil {
        return true
    }
    // 白名单优先
    if len(rule.AllowLoggerNames) > 0 {
        ok := false
        for _, n := range rule.AllowLoggerNames {
            if e.LoggerName == n {
                ok = true
                break
            }
        }
        if !ok {
            return false
        }
    }
    // 黑名单
    for _, n := range rule.DenyLoggerNames {
        if e.LoggerName == n {
            return false
        }
    }
    return true
}
