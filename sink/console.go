package sink

import (
    "io"
    "os"
)

//---------------------------------------
//  控制台参数
//---------------------------------------

// ConsoleParam 控制台参数
type ConsoleParam struct {
    //输出到stderr, 默认stdout
    Stderr bool
}

func (p *ConsoleParam) SetDefault() {}

func (p *ConsoleParam) Validate() error { return nil }


var _ Sinker = (*ConsoleSink)(nil)

type ConsoleSink struct {
    inner io.Writer
}

func NewConsoleSink(p ConsoleParam) *ConsoleSink {
    w := os.Stdout
    if p.Stderr {
        w = os.Stderr
    }
    return &ConsoleSink{inner: w}
}


func (s *ConsoleSink) Write(p []byte) (n int, err error) {
    return s.inner.Write(p)
}

func (s *ConsoleSink) Sync() error {
    return nil
}

//Close 禁止关闭os.stdout, 会导致程序停止
func (s *ConsoleSink) Close() error {
    return nil
}