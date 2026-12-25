package worker_queue

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestWorkerQueue(t *testing.T) {
	var as = assert.New(t)

	t.Run("", func(t *testing.T) {
		var mu = &sync.Mutex{}
		var listA []int
		var listB []int

		var count = 10000
		var wg = &sync.WaitGroup{}
		wg.Add(count)
		if err := Init(context.Background(), WithMaxCount(100)); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < count; i++ {
			listA = append(listA, i)

			v := i
			Push(func() {
				defer wg.Done()
				mu.Lock()
				listB = append(listB, v)
				mu.Unlock()
			})
		}
		wg.Wait()
		as.ElementsMatch(listA, listB)
	})
}

func TestWorkerQueuePanicDoesNotLeakSlot(t *testing.T) {
	q := NewWorkerQueue()
	var handled int32
	if err := q.Init(context.Background(), WithMaxCount(1), WithErrHandler(func(args ...any) {
		atomic.AddInt32(&handled, 1)
	})); err != nil {
		t.Fatalf("init: %v", err)
	}

	var done int32
	q.Push(func() { panic("boom") })
	q.Push(func() { atomic.AddInt32(&done, 1) })

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && atomic.LoadInt32(&done) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if atomic.LoadInt32(&done) != 1 {
		t.Fatal("second job did not run after panic; concurrency slot leaked")
	}
	if atomic.LoadInt32(&handled) != 1 {
		t.Fatalf("errHandler called %d times, want 1", handled)
	}
}

func TestWorkerQueueMaxConcurrency(t *testing.T) {
	q := NewWorkerQueue()
	if err := q.Init(context.Background(), WithMaxCount(2)); err != nil {
		t.Fatalf("init: %v", err)
	}

	var cur, peak int32
	var wg sync.WaitGroup
	const jobs = 20
	wg.Add(jobs)
	for i := 0; i < jobs; i++ {
		q.Push(func() {
			defer wg.Done()
			n := atomic.AddInt32(&cur, 1)
			for {
				p := atomic.LoadInt32(&peak)
				if n <= p || atomic.CompareAndSwapInt32(&peak, p, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			atomic.AddInt32(&cur, -1)
		})
	}
	wg.Wait()

	if got := atomic.LoadInt32(&peak); got > 2 {
		t.Fatalf("peak concurrency = %d, want <= 2", got)
	}
}

func TestWorkerQueueIgnoresAfterCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	q := NewWorkerQueue()
	if err := q.Init(ctx, WithMaxCount(1)); err != nil {
		t.Fatalf("init: %v", err)
	}
	cancel()

	var ran int32
	q.Push(func() { atomic.AddInt32(&ran, 1) })
	time.Sleep(20 * time.Millisecond)
	if atomic.LoadInt32(&ran) != 0 {
		t.Fatal("job should not run after context cancel")
	}
}

func TestWorkerQueueNilJob(t *testing.T) {
	q := NewWorkerQueue()
	_ = q.Init(context.Background())
	q.Push(nil)
	if q.Pending() != 0 {
		t.Fatal("nil job should be ignored")
	}
}
