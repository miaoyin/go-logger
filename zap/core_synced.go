package zap

import "go.uber.org/zap/zapcore"

// SyncedCore 扩展接口
//	支持获取WriteSyncer合并
type SyncedCore interface {
	zapcore.Core
	WriteSyncer() zapcore.WriteSyncer
}

type syncedCore struct {
	inner zapcore.Core
	ws   zapcore.WriteSyncer
}

func WrapSyncedCore(enc zapcore.Encoder, ws zapcore.WriteSyncer, enab zapcore.LevelEnabler) SyncedCore {
	s := &syncedCore{
		inner: zapcore.NewCore(enc, ws, enab),
		ws:   ws,
	}
	return s
}

func (s syncedCore) Enabled(level zapcore.Level) bool {
	return s.inner.Enabled(level)
}

func (s syncedCore) With(fields []zapcore.Field) zapcore.Core {
	return s.inner.With(fields)
}

func (s syncedCore) Check(entry zapcore.Entry, entry2 *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return s.inner.Check(entry, entry2)
}

func (s syncedCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	return s.inner.Write(entry, fields)
}

func (s syncedCore) Sync() error {
	return s.inner.Sync()
}

func (s syncedCore) WriteSyncer() zapcore.WriteSyncer {
	return s.ws
}
