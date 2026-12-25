package worker_pool

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type funcTask struct{ fn func() }

func (t *funcTask) Do() { t.fn() }

func TestWorkerPoolExecutesTasks(t *testing.T) {
	p := NewWorkerPool()
	if err := p.Init(context.Background(), WithMaxCount(4)); err != nil {
		t.Fatalf("init: %v", err)
	}
	p.Start()
	defer p.Stop()

	var wg sync.WaitGroup
	var count int32
	const n = 1000
	wg.Add(n)
	for i := 0; i < n; i++ {
		task := &funcTask{fn: func() {
			atomic.AddInt32(&count, 1)
			wg.Done()
		}}
		// 池满时 Assign 立即返回错误，这里重试模拟调用方背压。
		for {
			err := p.Assign(task)
			if err == nil {
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	wg.Wait()
	if got := atomic.LoadInt32(&count); got != n {
		t.Fatalf("count = %d, want %d", got, n)
	}
}

func TestWorkerPoolReceiverUsedPerInstance(t *testing.T) {
	p1 := NewWorkerPool()
	if err := p1.Init(context.Background(), WithMaxCount(1)); err != nil {
		t.Fatalf("init p1: %v", err)
	}
	p2 := NewWorkerPool()
	if err := p2.Init(context.Background(), WithMaxCount(1)); err != nil {
		t.Fatalf("init p2: %v", err)
	}
	defer p1.Stop()
	defer p2.Stop()

	block := make(chan struct{})
	started := make(chan struct{})
	if err := p1.Assign(&funcTask{fn: func() {
		close(started)
		<-block
	}}); err != nil {
		t.Fatalf("p1 assign: %v", err)
	}
	<-started

	// p1's only worker is busy; p2 must still accept work independently.
	var ran int32
	if err := p2.Assign(&funcTask{fn: func() { atomic.AddInt32(&ran, 1) }}); err != nil {
		t.Fatalf("p2 assign: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && atomic.LoadInt32(&ran) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadInt32(&ran) != 1 {
		t.Fatal("p2 task did not run")
	}
	// p1 should reject when at max worker count.
	if err := p1.Assign(&funcTask{fn: func() {}}); err == nil {
		t.Fatal("p1 should reject task when max workers reached")
	}
	close(block)
}

func TestWorkerPoolPanicTaskKeepsWorkerAlive(t *testing.T) {
	p := NewWorkerPool()
	var handled int32
	if err := p.Init(context.Background(), WithMaxCount(1), WithErrHandler(func(args ...any) {
		atomic.AddInt32(&handled, 1)
	})); err != nil {
		t.Fatalf("init: %v", err)
	}
	p.Start()
	defer p.Stop()

	if err := p.Assign(&funcTask{fn: func() { panic("boom") }}); err != nil {
		t.Fatalf("assign panic task: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && atomic.LoadInt32(&handled) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadInt32(&handled) != 1 {
		t.Fatalf("errHandler calls = %d, want 1", handled)
	}

	var ran int32
	if err := p.Assign(&funcTask{fn: func() { atomic.AddInt32(&ran, 1) }}); err != nil {
		t.Fatalf("assign after panic: %v", err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && atomic.LoadInt32(&ran) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadInt32(&ran) != 1 {
		t.Fatal("worker did not survive task panic")
	}
}

func TestWorkerPoolStopRejectsAssign(t *testing.T) {
	p := NewWorkerPool()
	if err := p.Init(context.Background(), WithMaxCount(2)); err != nil {
		t.Fatalf("init: %v", err)
	}
	p.Start()
	p.Stop()
	if err := p.Assign(&funcTask{fn: func() {}}); err == nil {
		t.Fatal("Assign after Stop should fail")
	}
	p.Stop()
}

func TestWorkerPoolDelaySendDoesNotBlockWorker(t *testing.T) {
	p := NewWorkerPool()
	if err := p.Init(context.Background(), WithMaxCount(1)); err != nil {
		t.Fatalf("init: %v", err)
	}
	p.Start()
	defer p.Stop()

	var ran int32
	if err := p.AssignDelaySendTask(time.Hour, nil, nil, nil); err != nil {
		t.Fatalf("delay assign: %v", err)
	}
	// Worker slot must remain available for immediate tasks.
	done := make(chan struct{})
	if err := p.Assign(&funcTask{fn: func() {
		atomic.AddInt32(&ran, 1)
		close(done)
	}}); err != nil {
		t.Fatalf("immediate assign: %v", err)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("immediate task blocked by delayed task")
	}
}

func TestWorkerPoolCleanRespectsMinCount(t *testing.T) {
	p := NewWorkerPool()
	if err := p.Init(context.Background(), WithMaxCount(10), WithMinCount(3)); err != nil {
		t.Fatalf("init: %v", err)
	}
	p.idleCleanTime = 0
	var wg sync.WaitGroup
	wg.Add(6)
	for i := 0; i < 6; i++ {
		_ = p.Assign(&funcTask{fn: func() { wg.Done() }})
	}
	wg.Wait()
	// Wait for workers to be released back to ready list.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		p.mu.Lock()
		n := len(p.ready)
		p.mu.Unlock()
		if n >= 6 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	var scratch []*worker
	p.clean(&scratch)
	p.mu.Lock()
	remaining := len(p.ready)
	p.mu.Unlock()
	if remaining < 3 {
		t.Fatalf("ready workers = %d, must be >= minWorkerCnt 3", remaining)
	}
	if remaining >= 6 {
		t.Fatalf("clean did not remove any idle worker, ready=%d", remaining)
	}
	_ = scratch
}
