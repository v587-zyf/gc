package utils

import (
	"sync"
	"time"
)

type _Work struct {
	mu        sync.Mutex
	interval  time.Duration
	fn        func()
	stopCh    chan struct{}
	resetCh   chan time.Duration
	closeOnce sync.Once
}

func (w *_Work) getInterval() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.interval <= 0 {
		return time.Millisecond
	}
	return w.interval
}

// Stop 停止该定时任务，可重复调用且不阻塞。
func (w *_Work) Stop() {
	w.closeOnce.Do(func() { close(w.stopCh) })
}

// Reset 更新下一次触发间隔。
func (w *_Work) Reset(ti time.Duration) {
	w.mu.Lock()
	w.interval = ti
	w.mu.Unlock()
	select {
	case w.resetCh <- ti:
	default:
		// 已有待处理的 reset，丢弃旧的。
		select {
		case <-w.resetCh:
		default:
		}
		select {
		case w.resetCh <- ti:
		default:
		}
	}
}

func (w *_Work) run() {
	timer := time.NewTimer(w.getInterval())
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			w.mu.Lock()
			fn := w.fn
			interval := w.interval
			w.mu.Unlock()
			if fn != nil {
				fn()
			}
			if interval <= 0 {
				interval = time.Millisecond
			}
			timer.Reset(interval)
		case d := <-w.resetCh:
			if d <= 0 {
				d = time.Millisecond
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(d)
		case <-w.stopCh:
			return
		}
	}
}

// TimeWork 定时器容器。
type TimeWork struct {
	mWorks   map[int32]*_Work
	mWorksCS sync.Mutex
}

func NewTimeWork() *TimeWork {
	return &TimeWork{
		mWorks: make(map[int32]*_Work),
	}
}

// Start 启动定时任务，同 id 已存在则替换。
func (t *TimeWork) Start(id int32, fun func(), ti time.Duration) {
	t.mWorksCS.Lock()
	if old, ok := t.mWorks[id]; ok {
		old.Stop()
	}

	work := &_Work{
		interval: ti,
		fn:       fun,
		stopCh:   make(chan struct{}),
		resetCh:  make(chan time.Duration, 1),
	}
	t.mWorks[id] = work
	t.mWorksCS.Unlock()

	go work.run()
}

// Stop 关闭某个 id 的定时任务。
func (t *TimeWork) Stop(id int32) {
	t.mWorksCS.Lock()
	defer t.mWorksCS.Unlock()

	work, ok := t.mWorks[id]
	if !ok {
		return
	}
	work.Stop()
	delete(t.mWorks, id)
}

// Close 关闭全部定时任务。
func (t *TimeWork) Close() {
	t.mWorksCS.Lock()
	defer t.mWorksCS.Unlock()

	for _, work := range t.mWorks {
		work.Stop()
	}
	t.mWorks = make(map[int32]*_Work)
}

// Reset 重置某 id 的触发间隔。
func (t *TimeWork) Reset(id int32, ti time.Duration) {
	t.mWorksCS.Lock()
	work, ok := t.mWorks[id]
	t.mWorksCS.Unlock()
	if !ok {
		return
	}
	work.Reset(ti)
}
