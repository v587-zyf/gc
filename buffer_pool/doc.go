package buffer_pool

import (
	"context"
	"sync"
)

var (
	defaultPoolMu   sync.Mutex
	defaultBufferPool *BufferPool
)

// ensureDefault 返回已初始化的默认缓冲池；未显式 Init 时按默认配置懒加载。
func ensureDefault() *BufferPool {
	defaultPoolMu.Lock()
	defer defaultPoolMu.Unlock()
	if defaultBufferPool == nil {
		p := NewBufferPool()
		_ = p.Init(context.Background())
		defaultBufferPool = p
	}
	return defaultBufferPool
}

func Init(ctx context.Context, opts ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	p := NewBufferPool()
	if err = p.Init(ctx, opts...); err != nil {
		return err
	}

	defaultPoolMu.Lock()
	old := defaultBufferPool
	defaultBufferPool = p
	defaultPoolMu.Unlock()
	if old != nil {
		old.Close()
	}

	return
}

func GetCtx() context.Context {
	return ensureDefault().GetCtx()
}

func GetBufferPool() *BufferPool {
	return ensureDefault()
}

func GetBuffer() *Buffer {
	return ensureDefault().Get()
}

func Put(buf *Buffer) {
	ensureDefault().Put(buf)
}

func GetStats() map[string]int {
	return ensureDefault().GetStats()
}
