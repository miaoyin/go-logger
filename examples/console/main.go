package main

import (
    "github.com/miaoyin/go-logger/sink"
    loggerzap "github.com/miaoyin/go-logger/zap"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

type LogOutput struct {
    Name  string
    //类型file,console
    Type  string
    Level string
    //编码
    Encoder string
    //专用参数
    Params map[string]any
}

//NewConsoleLogger 创建控制太日志
func NewConsoleLogger() (*zap.Logger, error) {
    cfg := LogOutput{
        Level: "info",
        Type:  "console",
        Encoder: "console",
    }
    zapLevel, err := zap.ParseAtomicLevel(cfg.Level)
    if err != nil {
        return nil, err
    }

    //1. 创建writer
    consoleSink := sink.NewConsoleSink(sink.ConsoleParam{})
    //2. 创建encoder
    enc, err  := loggerzap.MakeEncoder(cfg.Encoder, loggerzap.DefaultEncoderConfig())
    if err != nil {
        return nil, err
    }
    //3. 创建core
    core := zapcore.NewCore(enc, consoleSink, zapLevel)
    //4. 创建logger
    log := zap.New(core)
    return log, nil
}

func main(){
    log, err := NewConsoleLogger()
    if err != nil {
        log.Panic(err.Error())
    }
    log.Info("hello world")
}