package worker_pool

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"time"

	"github.com/v587-zyf/gc/errcode"
	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type WorkerPool struct {
	ctx     context.Context
	cancel  context.CancelFunc
	options *WorkerPoolOption

	maxWorkerCnt int
	minWorkerCnt int
	curWorkerCnt int

	once     sync.Once
	mu       sync.Mutex
	pool     sync.Pool
	stopCh   chan struct{}
	mustStop bool

	ready         []*worker
	idleCleanTime time.Duration
}

func NewWorkerPool() *WorkerPool {
	return &WorkerPool{
		maxWorkerCnt:  256 * 1024,
		minWorkerCnt:  10,
		idleCleanTime: 5 * 60 * time.Second,
		options:       NewWorkerPoolOption(),

		pool: sync.Pool{
			New: func() interface{} {
				return &worker{
					task: make(chan iface.ITask, workerCap),
				}
			},
		},

		ready: make([]*worker, 0),
	}
}

func (p *WorkerPool) Init(ctx context.Context, opts ...any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	p.ctx, p.cancel = context.WithCancel(ctx)
	if len(opts) > 0 {
		for _, opt := range opts {
			switch o := opt.(type) {
			case Option:
				o(p.options)
			case func(*WorkerPoolOption):
				o(p.options)
			}
		}
	}

	if p.options.maxCount > 0 {
		p.maxWorkerCnt = p.options.maxCount
	}
	if p.options.minCount > 0 && p.options.minCount <= p.maxWorkerCnt {
		p.minWorkerCnt = p.options.minCount
	}
	if p.maxWorkerCnt <= 0 {
		p.maxWorkerCnt = 1
	}
	if p.minWorkerCnt > p.maxWorkerCnt {
		p.minWorkerCnt = p.maxWorkerCnt
	}

	return nil
}

var workerCap = func() int {
	if runtime.GOMAXPROCS(0) == 1 {
		return 0
	}
	return 1
}()

func (p *WorkerPool) Start() {
	p.once.Do(func() {
		p.mu.Lock()
		p.stopCh = make(chan struct{})
		p.mustStop = false
		stopCh := p.stopCh
		p.mu.Unlock()

		utils.GoSafe("work_pool loop", func() {
			timer := time.NewTicker(10 * time.Second)
			defer timer.Stop()

			var scratch []*worker
		LOOP:
			for {
				select {
				case <-stopCh:
					break LOOP
				case <-timer.C:
					p.clean(&scratch)
				}
			}
		})
	})
}

func (p *WorkerPool) Stop() {
	if p.cancel != nil {
		p.cancel()
	}

	p.mu.Lock()
	if p.stopCh == nil {
		p.mu.Unlock()
		return
	}
	close(p.stopCh)
	p.stopCh = nil
	p.mustStop = true
	ready := p.ready
	p.ready = nil
	p.mu.Unlock()

	for _, w := range ready {
		select {
		case w.task <- nil:
		default:
		}
	}
}

func (p *WorkerPool) GetCtx() context.Context {
	return p.ctx
}

func (p *WorkerPool) contextOrBackground() context.Context {
	if p.ctx != nil {
		return p.ctx
	}
	return context.Background()
}

func (p *WorkerPool) Assign(task iface.ITask) error {
	if task == nil {
		return errors.New("work_pool nil task")
	}
	ctx := p.contextOrBackground()
	select {
	case <-ctx.Done():
		log.Warn("WorkPool Assign failed due to context done", zap.Any("task", task))
		return errors.New("work_pool stopped")
	default:
	}

	w := p.getWorker()
	if w == nil {
		log.Error("WorkPool Assign Failed", zap.Int("maxWorkerCnt", p.maxWorkerCnt),
			zap.Int("curWorkerCnt", p.curWorkerCnt), zap.Any("task", task))
		return errcode.ERR_WP_TOO_MANY_WORKER
	}

	select {
	case w.task <- task:
		return nil
	case <-ctx.Done():
		select {
		case w.task <- nil:
		default:
		}
		log.Warn("WorkPool Assign failed during send", zap.Any("task", task))
		return errors.New("work_pool stopped")
	}
}

func (p *WorkerPool) clean(scratch *[]*worker) {
	criticalTime := time.Now().Add(-p.idleCleanTime)

	p.mu.Lock()
	ready := p.ready
	n := len(ready)
	if n <= p.minWorkerCnt {
		p.mu.Unlock()
		return
	}

	l, r, mid := 0, n-1, 0
	for l <= r {
		mid = (l + r) / 2
		if !p.ready[mid].lastUseTime.After(criticalTime) {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	i := r
	if i == -1 {
		p.mu.Unlock()
		return
	}
	// 最多清理到 minWorkerCnt。
	if maxClean := n - p.minWorkerCnt; i+1 > maxClean {
		i = maxClean - 1
	}
	if i < 0 {
		p.mu.Unlock()
		return
	}

	*scratch = append((*scratch)[:0], ready[:i+1]...)
	m := copy(ready, ready[i+1:])
	for i = m; i < n; i++ {
		ready[i] = nil
	}
	p.ready = ready[:m]
	p.mu.Unlock()

	tmp := *scratch
	for i := range tmp {
		tmp[i].task <- nil
		tmp[i] = nil
	}
}

func (p *WorkerPool) getWorker() *worker {
	p.mu.Lock()
	defer p.mu.Unlock()

	if n := len(p.ready) - 1; n >= 0 {
		w := p.ready[n]
		p.ready[n] = nil
		p.ready = p.ready[:n]
		return w
	}

	if p.curWorkerCnt >= p.maxWorkerCnt {
		return nil
	}

	p.curWorkerCnt++
	v := p.pool.Get()
	w, ok := v.(*worker)
	if !ok {
		p.curWorkerCnt--
		log.Error("invalid worker type from pool")
		return nil
	}

	utils.GoSafe("work_pool get work", func() {
		defer func() {
			p.mu.Lock()
			p.curWorkerCnt--
			p.mu.Unlock()
			p.pool.Put(v)
		}()
		w.run(p)
	})

	return w
}

func (p *WorkerPool) release(w *worker) bool {
	w.lastUseTime = time.Now()
	p.mu.Lock()
	if p.mustStop {
		p.mu.Unlock()
		return false
	}
	p.ready = append(p.ready, w)
	p.mu.Unlock()
	return true
}

func (p *WorkerPool) handleErr(scope string, r any, stack []byte) {
	if p.options.errHandler != nil {
		p.options.errHandler(scope, r, string(stack))
		return
	}
	log.Error(scope, zap.Any("panic", r), zap.ByteString("stack", stack))
}
