package sink

import (
    "io"
    "sync"
)

var _ Sinker = (*AsyncWriteSyncer)(nil)

//AsyncWriteSyncer 异步写
type AsyncWriteSyncer struct {
    inner Sinker
    ch    chan []byte
    wg    sync.WaitGroup
    once  sync.Once
    closed bool
    mu    sync.Mutex
}

func NewAsyncWriteSyncer(inner Sinker, queueSize int) *AsyncWriteSyncer {
    aws := &AsyncWriteSyncer{
        inner: inner,
        ch:    make(chan []byte, queueSize),
    }
    aws.wg.Add(1)
    go aws.worker()
    return aws
}

func (a *AsyncWriteSyncer) worker() {
    defer a.wg.Done()
    for b := range a.ch {
        _, _ = a.inner.Write(b)
    }
}

func (a *AsyncWriteSyncer) Write(p []byte) (int, error) {
    a.mu.Lock()
    defer a.mu.Unlock()
    if a.closed {
        return 0, io.EOF
    }
    // 队列满直接丢弃，不阻塞业务
    select {
    case a.ch <- append([]byte(nil), p...):
        return len(p), nil
    default:
        return len(p), nil
    }
}

func (a *AsyncWriteSyncer) Sync() error {
    return a.inner.Sync()
}

func (a *AsyncWriteSyncer) Close() error {
    var err error
    a.once.Do(func() {
        a.mu.Lock()
        a.closed = true
        close(a.ch)
        a.mu.Unlock()
        a.wg.Wait()
        if c, ok := a.inner.(io.Closer); ok {
            err = c.Close()
        }
    })
    return err
}

