package zap

import (
	"context"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

//---------------------------------------------
//	core
//---------------------------------------------

var _ zapcore.Core = (*HubCore)(nil)

// HubCore 分发日志
type HubCore struct {
	hub          *Hub
	levelEnabler zapcore.LevelEnabler
	base         []zapcore.Field
}

func NewHubCore(h *Hub, lvl zapcore.LevelEnabler) *HubCore {
	return &HubCore{
		hub:          h,
		levelEnabler: lvl,
	}
}

func (c *HubCore) Enabled(lvl zapcore.Level) bool {
	//无订阅者
	if c.hub.SubscriberCount() <= 0 {
		return false
	}
	return c.levelEnabler.Enabled(lvl)
}

func (c *HubCore) With(fields []zapcore.Field) zapcore.Core {
	nf := make([]zapcore.Field, 0, len(c.base)+len(fields))
	nf = append(nf, c.base...)
	nf = append(nf, fields...)
	return &HubCore{hub: c.hub, levelEnabler: c.levelEnabler, base: nf}
}

func (c *HubCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *HubCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	c.hub.publish(Record{Entry: ent, Fields: fields, base: c.base})
	return nil
}

func (c *HubCore) Sync() error { return nil }

//---------------------------------------------
//	分发器
//---------------------------------------------

type Record struct {
	Seq    uint64
	Entry  zapcore.Entry
	Fields []zapcore.Field
	base   []zapcore.Field
}

// All 使用时合并field
func (r Record) All() []zapcore.Field {
	if len(r.base) == 0 {
		return r.Fields
	}
	out := make([]zapcore.Field, 0, len(r.base)+len(r.Fields))
	out = append(out, r.base...)
	return append(out, r.Fields...)
}

// Hub 日志分发
type Hub struct {
	mu       sync.RWMutex
	subs     map[uint64]chan Record
	subCount atomic.Int64 //订阅者数量

	seq  atomic.Uint64
	id   atomic.Uint64
	drop atomic.Uint64 //丢弃的数量

	log *zap.Logger //避免形成循环写
}

// NewHub 创建
// log只写stderr
func NewHub(log *zap.Logger) *Hub {
	return &Hub{
		subs: make(map[uint64]chan Record),
		log:  log,
	}
}

func (h *Hub) publish(r Record) {
	r.Seq = h.seq.Add(1)

	var dropped uint64
	h.mu.RLock()
	for _, ch := range h.subs {
		select {
		case ch <- r:
		default:
			dropped++ // 慢消费者：丢新，绝不阻塞业务 goroutine
		}
	}
	h.mu.RUnlock()

	if dropped > 0 {
		if total := h.drop.Add(dropped); total%1024 < dropped {
			h.log.Warn("log records dropped", zap.Uint64("total", total))
		}
	}
}

// SubscriberCount 返回当前订阅者数量
func (h *Hub) SubscriberCount() int {
	return int(h.subCount.Load())
}

func (h *Hub) Subscribe(ctx context.Context, name string, buf int) <-chan Record {
	id := h.id.Add(1)
	ch := make(chan Record, buf)
	h.mu.Lock()
	h.subs[id] = ch
	h.mu.Unlock()
	h.subCount.Add(1)
	h.log.Info("log subscriber attached", zap.Uint64("sub_id", id), zap.String("name", name))

	go func() {
		<-ctx.Done()
		h.subCount.Add(-1)
		h.mu.Lock()
		delete(h.subs, id)
		close(ch)
		h.mu.Unlock()
		h.log.Info("log subscriber detached", zap.Uint64("sub_id", id))
	}()
	return ch
}
