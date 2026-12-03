package sink

import (
    "bytes"
    "encoding/json"
    "errors"
    "io"
    "net/http"
    "sync"
    "time"
)

//HttpRemoteParam 日志上报
type HttpRemoteParam struct {
    //地址
    Endpoint   string
    //超时
    TimeoutMs  int
    //一次的数量
    BatchSize  int
    //最大等待时间
    MaxWaitMs  int
    //队列大小
    QueueLen   int
    //头部信息(可选)
    Headers    map[string]string
}

func (p *HttpRemoteParam) SetDefault() {
    if p.TimeoutMs <= 0 {
        p.TimeoutMs = 3000
    }
    if p.BatchSize <= 0 {
        p.BatchSize = 50
    }
    if p.MaxWaitMs <= 0 {
        p.MaxWaitMs = 200
    }
    if p.QueueLen <= 0 {
        p.QueueLen = 1000
    }
}

func (p *HttpRemoteParam) Validate() error {
    if p.Endpoint == "" {
        return errors.New("http remote: endpoint required")
    }
    return nil
}

var _ Sinker = (*HttpBatchSink)(nil)

//HttpBatchSink 批量提交日志
//HttpBatchSink 支持zapcore.WriterSyncer接口
type HttpBatchSink struct {
    endpoint   string
    headers    map[string]string
    timeout    time.Duration
    batchSize  int
    maxWait    time.Duration

    mu       sync.Mutex
    buf      [][]byte
    client   *http.Client
    closed   bool
    sendChan chan struct{}
}

func NewHttpBatchSink(p HttpRemoteParam) *HttpBatchSink {
    cli := &http.Client{
        Timeout: time.Duration(p.TimeoutMs) * time.Millisecond,
    }
    s := &HttpBatchSink{
        endpoint:   p.Endpoint,
        headers:    p.Headers,
        timeout:    time.Duration(p.TimeoutMs) * time.Millisecond,
        batchSize:  p.BatchSize,
        maxWait:    time.Duration(p.MaxWaitMs) * time.Millisecond,
        client:     cli,
        sendChan:   make(chan struct{}, 1),
    }
    go s.worker()
    return s
}

func (s *HttpBatchSink) Write(p []byte) (int, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.closed {
        return 0, io.EOF
    }
    copyB := append([]byte(nil), p...)
    s.buf = append(s.buf, copyB)

    if len(s.buf) >= s.batchSize {
        s.triggerSend()
    }
    return len(p), nil
}

func (s *HttpBatchSink) triggerSend() {
    select {
    case s.sendChan <- struct{}{}:
    default:
    }
}

func (s *HttpBatchSink) worker() {
    ticker := time.NewTicker(s.maxWait)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            s.flush()
        case <-s.sendChan:
            s.flush()
        }
    }
}

func (s *HttpBatchSink) flush() {
    s.mu.Lock()
    if len(s.buf) == 0 {
        s.mu.Unlock()
        return
    }
    items := s.buf
    s.buf = nil
    s.mu.Unlock()

    // 打包成数组
    var strs []string
    for _, b := range items {
        strs = append(strs, string(b))
    }
    payload, err := json.Marshal(strs)
    if err != nil {
        return
    }

    req, err := http.NewRequest("POST", s.endpoint, bytes.NewBuffer(payload))
    if err != nil {
        return
    }
    req.Header.Set("Content-Type", "application/json")
    //添加header信息
    for k, v  := range s.headers {
        req.Header.Set(k, v)
    }

    resp, err := s.client.Do(req)
    if err != nil {
        //todo标记
        return
    }
    defer resp.Body.Close()
}

func (s *HttpBatchSink) Sync() error {
    s.flush()
    return nil
}

func (s *HttpBatchSink) Close() error {
    s.mu.Lock()
    if s.closed {
        s.mu.Unlock()
        return nil
    }
    s.closed = true
    s.mu.Unlock()

    s.flush()
    return nil
}