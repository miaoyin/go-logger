package sink

import (
    "errors"
    "fmt"
    "io"

    "github.com/miaoyin/go-logger"
)

var ErrUnknownOutputType = errors.New("unknown output type")


type Sinker interface{
    io.Writer
    io.Closer
    Sync() error
}

func MakeWriteSyncer(typ string, params map[string]any) (Sinker, error) {
    switch typ {
    case "console":
        var p ConsoleParam
        if err := logger.DecodeParam(params, &p); err != nil {
            return nil, err
        }
        ws := NewConsoleSink(p)
        //允许close
        return ws, nil
    case "file":
        var p FileParam
        if err := logger.DecodeParam(params, &p); err != nil {
            return nil, err
        }
        ws := NewFileSink(p)
        return ws, nil
    case "http":
        var p HttpRemoteParam
        if err := logger.DecodeParam(params, &p); err != nil {
            return nil, err
        }
        ws := NewHttpBatchSink(p)
        aw := NewAsyncWriteSyncer(ws, p.QueueLen) //异步处理
        return aw, nil
    default:
        return nil, fmt.Errorf("unknown output type %s, %w", typ, ErrUnknownOutputType)
    }
}
