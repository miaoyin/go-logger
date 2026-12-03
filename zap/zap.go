package zap

import (
    "fmt"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

//-------------------------------------------------
//   配置文件参数
//-------------------------------------------------

// ConfigOptions 业务配置
type ConfigOptions struct {
    //日志级别
    Level      string
    AddCaller  bool
    CallerSkip int
    //AddStacktrace 打印栈信息
    AddStacktrace zapcore.Level
    EnableHooks   []string
}

// BuildZapOptions 从业务配置生成zap.Option
func BuildZapOptions(cfg ConfigOptions) []zap.Option {
    var opts []zap.Option

    if cfg.AddCaller {
        opts = append(opts, zap.AddCaller())
    }

    if cfg.AddStacktrace != zapcore.Level(-1) {
        opts = append(opts, zap.AddStacktrace(cfg.AddStacktrace))
    }

    if cfg.CallerSkip > 0 {
        opts = append(opts, zap.AddCallerSkip(cfg.CallerSkip))
    }

    var hooks []func(zapcore.Entry) error
    for _, name := range cfg.EnableHooks {
        if h, ok := hookRegistry[name]; ok {
            hooks = append(hooks, h)
        }
    }
    if len(hooks) > 0 {
        opts = append(opts, zap.Hooks(hooks...))
    }
    return opts
}

//-------------------------------------------------
//   构造参数参数
//-------------------------------------------------

//CoreConfig 构造core
type CoreConfig struct {
    EncoderType string // json / console
    EncoderCfg  zapcore.EncoderConfig
    Writers     []zapcore.WriteSyncer // 多路输出
    Level       zapcore.LevelEnabler  // core层级别过滤
}

//LoggerConfig 构造logger
type LoggerConfig struct {
    InitialFields []zap.Field                 // 全局固定字段
    ZapOptions    []zap.Option                // AddCaller、AddStacktrace等
    Hooks         []func(zapcore.Entry) error // logger hooks
}

func NewDefaultCoreConfig() CoreConfig {
    encCfg := zap.NewProductionEncoderConfig()
    encCfg.EncodeName = zapcore.FullNameEncoder
    return CoreConfig{
        EncoderType: "json",
        EncoderCfg:  encCfg,
    }
}

func NewDefaultLoggerConfig() LoggerConfig {
    return LoggerConfig{
        ZapOptions: []zap.Option{
            zap.AddCaller(),
        },
    }
}

//-------------------------------------------------
//   构造入口
//-------------------------------------------------

func buildCore(coreCfg CoreConfig) (zapcore.Core, error) {
    var enc zapcore.Encoder
    switch coreCfg.EncoderType {
    case "json":
        enc = zapcore.NewJSONEncoder(coreCfg.EncoderCfg)
    case "console":
        enc = zapcore.NewConsoleEncoder(coreCfg.EncoderCfg)
    default:
        return nil, fmt.Errorf("unsupported encoder type: %s", coreCfg.EncoderType)
    }

    multiWs := zapcore.NewMultiWriteSyncer(coreCfg.Writers...)
    core := zapcore.NewCore(enc, multiWs, coreCfg.Level)
    return core, nil
}

//NewLogger 使用core组装
func NewLogger(core zapcore.Core, loggerCfg LoggerConfig) *zap.Logger {
    // 基础logger
    zl := zap.New(core, loggerCfg.ZapOptions...)

    // 全局固定字段
    if len(loggerCfg.InitialFields) > 0 {
        zl = zl.With(loggerCfg.InitialFields...)
    }

    // 一次性传入全部hooks，不要循环多次WithOptions
    if len(loggerCfg.Hooks) > 0 {
        zl = zl.WithOptions(zap.Hooks(loggerCfg.Hooks...))
    }
    return zl
}

//BuildZap 配置构建
func BuildZap(coreCfg CoreConfig, loggerCfg LoggerConfig) (*zap.Logger, error) {
    core, err := buildCore(coreCfg)
    if err != nil {
        return nil, err
    }
    logger := NewLogger(core, loggerCfg)
    return logger, nil
}
