package buffer_pool

import (
	"context"
	"sync"
	"time"
)

// Buffer 缓冲池中的字节缓冲。
type Buffer struct {
	Data []byte
}

// BufferPool 字节缓冲池。
type BufferPool struct {
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc

	options *BufferPoolOptions
	Pool    chan *Buffer

	MaxSize     int64
	currentSize int64

	stats  map[string]int
	ticker *time.Ticker
}

func NewBufferPool() *BufferPool {
	opts := DefaultBufferPoolOptions()
	bp := &BufferPool{
		Pool:    make(chan *Buffer, opts.maxSize),
		MaxSize: opts.maxSize,
		stats:   make(map[string]int),
		options: opts,
	}
	return bp
}

func (bp *BufferPool) Init(ctx context.Context, opts ...any) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	bp.ctx, bp.cancel = context.WithCancel(ctx)
	for _, opt := range opts {
		switch o := opt.(type) {
		case BufferPoolOption:
			o(bp.options)
		case func(*BufferPoolOptions):
			o(bp.options)
		}
	}

	if bp.options.size < 0 {
		bp.options.size = 0
	}
	if bp.options.bufferSize < 0 {
		bp.options.bufferSize = 0
	}
	if bp.options.maxSize <= 0 {
		bp.options.maxSize = bp.options.size
	}
	if bp.options.size > bp.options.maxSize {
		bp.options.maxSize = bp.options.size
	}
	if bp.options.maxSize <= 0 {
		bp.options.maxSize = 1
	}
	bp.MaxSize = bp.options.maxSize

	capacity := int(bp.options.maxSize)
	bp.Pool = make(chan *Buffer, capacity)
	for i := 0; i < int(bp.options.size); i++ {
		bp.Pool <- &Buffer{Data: make([]byte, bp.options.bufferSize)}
	}
	bp.currentSize = int64(len(bp.Pool))

	if bp.options.autoCleanup {
		period := bp.options.cleanupPeriod
		if period <= 0 {
			period = time.Second
		}
		bp.ticker = time.NewTicker(period)
		go bp.cleanupLoop()
	}

	return nil
}

func (bp *BufferPool) GetCtx() context.Context {
	return bp.ctx
}

// Close 停止清理协程并取消池的上下文。
func (bp *BufferPool) Close() {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	if bp.cancel != nil {
		bp.cancel()
	}
	if bp.ticker != nil {
		bp.ticker.Stop()
	}
}

// Get 获取一个缓冲；池已关闭时返回 nil。
func (bp *BufferPool) Get() *Buffer {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	if bp.ctx == nil || bp.ctx.Err() != nil {
		return nil
	}

	bp.stats["get"]++
	select {
	case buf := <-bp.Pool:
		if buf == nil {
			buf = &Buffer{Data: make([]byte, bp.options.bufferSize)}
		}
		if bp.currentSize > 0 {
			bp.currentSize--
		}
		bp.stats["hit"]++
		return buf
	default:
		bp.stats["miss"]++
		return &Buffer{Data: make([]byte, bp.options.bufferSize)}
	}
}

// Put 归还一个缓冲；池已满或已关闭时直接丢弃。
func (bp *BufferPool) Put(buf *Buffer) {
	if buf == nil {
		return
	}
	buf.Data = buf.Data[:0]

	bp.mu.Lock()
	defer bp.mu.Unlock()

	if bp.ctx == nil || bp.ctx.Err() != nil {
		return
	}
	bp.stats["put"]++
	select {
	case bp.Pool <- buf:
		bp.currentSize++
	default:
	}
}

// GetStats 返回统计信息副本。
func (bp *BufferPool) GetStats() map[string]int {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	stats := make(map[string]int, len(bp.stats))
	for k, v := range bp.stats {
		stats[k] = v
	}
	return stats
}

func (bp *BufferPool) cleanupLoop() {
	for {
		select {
		case <-bp.ticker.C:
			bp.cleanup()
		case <-bp.ctx.Done():
			return
		}
	}
}

// cleanup 将空闲缓冲收缩到 MaxSize 的一半。
func (bp *BufferPool) cleanup() {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	target := int(bp.MaxSize / 2)
	if target < 1 {
		target = 1
	}
	if len(bp.Pool) <= target {
		return
	}

	newPool := make(chan *Buffer, int(bp.MaxSize))
	moved := 0
	for moved < target {
		select {
		case buf := <-bp.Pool:
			newPool <- buf
			moved++
			continue
		default:
		}
		break
	}
	bp.Pool = newPool
	bp.currentSize = int64(moved)
}
