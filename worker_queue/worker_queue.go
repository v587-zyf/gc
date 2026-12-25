package worker_queue

import (
	"context"
	"runtime"
	"sync"

	"github.com/v587-zyf/gc/internal"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type (
	WorkerQueue struct {
		mu sync.Mutex

		ctx     context.Context
		cancel  context.CancelFunc
		options *WorkerQueueOption

		// double-ended queue to store asynchronous jobs
		q internal.Deque[asyncJob]

		// maximum concurrency
		maxConcurrency int

		// current concurrency
		curConcurrency int
	}

	// Asynchronous job
	asyncJob func()
)

func NewWorkerQueue() *WorkerQueue {
	c := &WorkerQueue{
		maxConcurrency: 256,
		curConcurrency: 0,
		options:        NewWorkerQueueOption(),
	}
	return c
}

func (c *WorkerQueue) Init(ctx context.Context, opts ...any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	c.ctx, c.cancel = context.WithCancel(ctx)
	if len(opts) > 0 {
		for _, opt := range opts {
			switch o := opt.(type) {
			case Option:
				o(c.options)
			case func(*WorkerQueueOption):
				o(c.options)
			}
		}
	}

	if c.options.maxCount > 0 {
		c.maxConcurrency = c.options.maxCount
	}
	if c.maxConcurrency <= 0 {
		c.maxConcurrency = 1
	}

	return nil
}

func (c *WorkerQueue) runJob(job asyncJob) {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			if c.options != nil && c.options.errHandler != nil {
				c.options.errHandler(r, string(buf[:n]))
			} else {
				log.Error("worker_queue job panic", zap.Any("panic", r), zap.ByteString("stack", buf[:n]))
			}
		}
	}()
	job()
}

// do 循环消费队列直到队列为空，结束时释放并发槽位。
func (c *WorkerQueue) do() {
	for {
		c.mu.Lock()
		if c.q.Len() == 0 {
			c.curConcurrency--
			c.mu.Unlock()
			return
		}
		job := c.q.PopFront()
		c.mu.Unlock()

		c.runJob(job)
	}
}

func (c *WorkerQueue) Push(job asyncJob) {
	if job == nil {
		return
	}
	c.mu.Lock()
	if c.ctx != nil && c.ctx.Err() != nil {
		c.mu.Unlock()
		return
	}
	c.q.PushBack(job)
	if c.curConcurrency >= c.maxConcurrency {
		c.mu.Unlock()
		return
	}
	c.curConcurrency++
	c.mu.Unlock()

	utils.GoSafe("work_queue do", c.do)
}

func (c *WorkerQueue) GetCtx() context.Context {
	return c.ctx
}

// Pending 返回当前队列中等待执行的任务数，主要用于测试和监控。
func (c *WorkerQueue) Pending() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.q.Len()
}
