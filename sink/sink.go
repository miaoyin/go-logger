package sink

import (
	"errors"
	"fmt"
	"io"
)

var ErrUnknownOutputType = errors.New("unknown output type")

type Sinker interface {
	io.Writer
	io.Closer
	Sync() error
}

// MakeWriteSyncer 根据类型创建sinker
// 解码放在外面, 避免耦合解码
func MakeWriteSyncer(param any) (Sinker, error) {
	switch p := param.(type) {
	case *ConsoleParam:
		//校验
		if err := p.Validate(); err != nil {
			return nil, err
		}
		ws := NewConsoleSink(*p)
		return ws, nil
	case *FileParam:
		//校验
		if err := p.Validate(); err != nil {
			return nil, err
		}
		ws := NewFileSink(*p)
		return ws, nil
	case *HttpRemoteParam:
		//校验
		if err := p.Validate(); err != nil {
			return nil, err
		}
		ws := NewHttpBatchSink(*p)
		aw := NewAsyncWriteSyncer(ws, p.QueueLen) //异步处理
		return aw, nil
	default:
		return nil, fmt.Errorf("unknown output type %T, %w", param, ErrUnknownOutputType)
	}
}
