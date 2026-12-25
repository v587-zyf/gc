package buffer_pool

import (
	"context"
	"sync"
	"testing"
	"time"
)

func initTestPool(t *testing.T, opts ...any) *BufferPool {
	t.Helper()
	bp := NewBufferPool()
	if err := bp.Init(context.Background(), opts...); err != nil {
		t.Fatalf("init buffer pool: %v", err)
	}
	t.Cleanup(bp.Close)
	return bp
}

func TestBasicFunctionality(t *testing.T) {
	err := Init(
		context.Background(),
		WithSize(100),
		WithBufferSize(1024),
		WithMaxSize(150),
		WithAutoCleanup(true),
		WithCleanupPeriod(1*time.Second),
	)
	if err != nil {
		t.Fatalf("init buffer pool: %v", err)
	}
	defer GetBufferPool().Close()

	buf := GetBuffer()
	if buf == nil {
		t.Fatal("expected non-nil buffer, got nil")
	}
	if cap(buf.Data) != 1024 {
		t.Fatalf("expected buffer cap 1024, got %d", cap(buf.Data))
	}
	buf.Data = append(buf.Data, "Hello, world!"...)
	Put(buf)

	stats := GetStats()
	expected := map[string]int{"get": 1, "hit": 1, "miss": 0, "put": 1}
	for k, v := range expected {
		if stats[k] != v {
			t.Errorf("stats[%s] = %d, want %d", k, stats[k], v)
		}
	}
}

func TestGetAfterContextCancelReturnsNil(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	bp := NewBufferPool()
	if err := bp.Init(ctx, WithSize(4), WithBufferSize(16), WithAutoCleanup(false)); err != nil {
		t.Fatalf("init: %v", err)
	}
	cancel()

	if buf := bp.Get(); buf != nil {
		t.Fatalf("expected nil buffer after cancel, got %v", buf)
	}
	// Put after cancel must not panic and must be ignored.
	bp.Put(&Buffer{Data: make([]byte, 8)})
}

func TestGetMissAllocatesNewBuffer(t *testing.T) {
	bp := initTestPool(t, WithSize(1), WithBufferSize(32), WithAutoCleanup(false))

	first := bp.Get()
	second := bp.Get()
	if first == nil || second == nil {
		t.Fatal("expected two buffers")
	}
	if cap(second.Data) != 32 {
		t.Fatalf("unexpected buffer cap: %d", cap(second.Data))
	}
	stats := bp.GetStats()
	if stats["get"] != 2 || stats["hit"] != 1 || stats["miss"] != 1 {
		t.Fatalf("unexpected stats: %v", stats)
	}
}

func TestGetStatsReturnsCopy(t *testing.T) {
	bp := initTestPool(t, WithSize(1), WithAutoCleanup(false))
	stats := bp.GetStats()
	stats["get"] = 999
	if bp.GetStats()["get"] != 0 {
		t.Fatal("GetStats must return a copy of internal stats")
	}
}

func TestPutNilIsSafe(t *testing.T) {
	bp := initTestPool(t, WithSize(1), WithAutoCleanup(false))
	bp.Put(nil)
}

func TestCleanupTrimsPool(t *testing.T) {
	bp := initTestPool(t, WithSize(10), WithMaxSize(10), WithBufferSize(8), WithAutoCleanup(false))
	for i := 0; i < 10; i++ {
		bp.Put(&Buffer{Data: make([]byte, 8)})
	}
	if got := len(bp.Pool); got != 10 {
		t.Fatalf("pool length = %d, want 10", got)
	}
	bp.cleanup()
	if got := len(bp.Pool); got > 5 {
		t.Fatalf("after cleanup pool length = %d, want <= 5", got)
	}
	// Cleanup must keep buffers usable.
	if buf := bp.Get(); buf == nil || cap(buf.Data) != 8 {
		t.Fatalf("unexpected buffer after cleanup: %v", buf)
	}
}

func TestConcurrency(t *testing.T) {
	bp := initTestPool(t, WithSize(64), WithMaxSize(256), WithBufferSize(64), WithAutoCleanup(false))

	const workers = 16
	const iterations = 500
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				buf := bp.Get()
				if buf == nil {
					t.Error("unexpected nil buffer")
					return
				}
				buf.Data = append(buf.Data, "abc"...)
				bp.Put(buf)
			}
		}()
	}
	wg.Wait()

	stats := bp.GetStats()
	wantGets := workers * iterations
	if stats["get"] != wantGets || stats["put"] != wantGets {
		t.Fatalf("unexpected stats: get=%d put=%d want=%d", stats["get"], stats["put"], wantGets)
	}
	if stats["hit"]+stats["miss"] != wantGets {
		t.Fatalf("hit+miss=%d, want %d", stats["hit"]+stats["miss"], wantGets)
	}
}
