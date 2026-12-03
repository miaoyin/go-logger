package zap

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

//------------------------------------------
//   encoder编码
//------------------------------------------

type EncoderFactory func(zapcore.EncoderConfig) zapcore.Encoder

var encoderFactoryRegistry = map[string]EncoderFactory{
	"json":    zapcore.NewJSONEncoder,
	"console": zapcore.NewConsoleEncoder,
}

// RegisterEncoder 注册钩子
func RegisterEncoder(encoderType string, fn EncoderFactory) {
	encoderFactoryRegistry[encoderType] = fn
}

//MakeEncoder 工厂方法
func MakeEncoder(encoderType string, encoderCfg zapcore.EncoderConfig) (zapcore.Encoder, error) {
	fn, ok := encoderFactoryRegistry[encoderType]
	if !ok {
		return nil, fmt.Errorf("unsupported encoder type: %s", encoderType)
	}
	return fn(encoderCfg), nil
}

// ------------------------------------------
//	encoder 构建函数
// ------------------------------------------

// DefaultEncoder 默认encoder
func DefaultEncoder(encoderType string) (zapcore.Encoder, error) {
	return MakeEncoder(encoderType, DefaultEncoderConfig())
}

//DefaultEncoderConfig 默认配置
func DefaultEncoderConfig() zapcore.EncoderConfig {
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = "ts"
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
	encCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	return encCfg
}
