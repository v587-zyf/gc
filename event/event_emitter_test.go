package event

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/v587-zyf/gc/errcode"
)

func TestOnAndEmit(t *testing.T) {
	e := NewEventEmitter(10)
	var calls int
	fn, err := GenListener(func(a int, b string) { calls++ })
	if err != nil {
		t.Fatalf("GenListener: %v", err)
	}
	if err := e.On("abc", fn); err != nil {
		t.Fatalf("On: %v", err)
	}
	if err := e.Emit("abc", 10, "abc"); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestOnceRunsOnlyOnceConcurrently(t *testing.T) {
	e := NewEventEmitter(10)
	var calls int32
	fn := func(...any) { atomic.AddInt32(&calls, 1) }
	if err := e.Once("aa", fn); err != nil {
		t.Fatalf("Once: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = e.Emit("aa", 1)
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("once listener called %d times, want 1", got)
	}
}

func TestOffClosuresWithSameCodePointer(t *testing.T) {
	e := NewEventEmitter(10)
	var first, second int
	makeFn := func(counter *int) ListenerFn {
		return func(...any) { *counter++ }
	}
	fn1 := makeFn(&first)
	fn2 := makeFn(&second)
	if err := e.On("evt", fn1, fn2); err != nil {
		t.Fatalf("On: %v", err)
	}
	// Both closures share the same code pointer; Off must remove only fn2.
	if err := e.Off("evt", fn2); err != nil {
		t.Fatalf("Off: %v", err)
	}
	if err := e.Emit("evt"); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	if first != 1 || second != 0 {
		t.Fatalf("first=%d second=%d, want first=1 second=0", first, second)
	}
}

func TestOffUnknownReturnsError(t *testing.T) {
	e := NewEventEmitter(10)
	if err := e.Off("none", func(...any) {}); err != errcode.ERR_EVENT_LISTENER_EMPTY {
		t.Fatalf("got %v, want ERR_EVENT_LISTENER_EMPTY", err)
	}
	if err := e.On("evt", func(...any) {}); err != nil {
		t.Fatalf("On: %v", err)
	}
	if err := e.Off("evt", func(...any) {}); err != errcode.ERR_EVENT_LISTENER_NOT_FIND {
		t.Fatalf("got %v, want ERR_EVENT_LISTENER_NOT_FIND", err)
	}
}

func TestEmitPanicDoesNotStopOtherListeners(t *testing.T) {
	e := NewEventEmitter(10)
	var calls int
	_ = e.On("evt",
		func(...any) { panic("boom") },
		func(...any) { calls++ },
	)
	if err := e.Emit("evt"); err != nil {
		t.Fatalf("Emit: %v", err)
	}
	if calls != 1 {
		t.Fatalf("second listener called %d times, want 1", calls)
	}
}

func TestListenerLimit(t *testing.T) {
	e := NewEventEmitter(1)
	if err := e.On("evt", func(...any) {}); err != nil {
		t.Fatalf("On: %v", err)
	}
	if err := e.On("evt", func(...any) {}); err != errcode.ERR_EVENT_LISTENER_LIMIT {
		t.Fatalf("got %v, want ERR_EVENT_LISTENER_LIMIT", err)
	}
}

func TestGenListenerValidation(t *testing.T) {
	if _, err := GenListener(123); err != errcode.ERR_EVENT_PARAM_INVALID {
		t.Fatalf("non-func: got %v", err)
	}
	var nilFn func(int)
	if _, err := GenListener(nilFn); err != errcode.ERR_EVENT_PARAM_INVALID {
		t.Fatalf("nil func: got %v", err)
	}

	var got int
	fn, err := GenListener(func(a int) { got = a })
	if err != nil {
		t.Fatalf("GenListener: %v", err)
	}
	fn(42)
	if got != 42 {
		t.Fatalf("got %d, want 42", got)
	}
	// Wrong arg count/type must not panic.
	fn()
	fn("not-int", "extra")
	if got != 42 {
		t.Fatalf("invalid call changed value: %d", got)
	}

	// Variadic target.
	var sum int
	vfn, err := GenListener(func(base int, rest ...int) {
		sum = base
		for _, v := range rest {
			sum += v
		}
	})
	if err != nil {
		t.Fatalf("GenListener variadic: %v", err)
	}
	vfn(1, 2, 3)
	if sum != 6 {
		t.Fatalf("variadic sum = %d, want 6", sum)
	}
	vfn(1)
	if sum != 1 {
		t.Fatalf("variadic single sum = %d, want 1", sum)
	}
}

func TestPoolGetRemove(t *testing.T) {
	p := NewPool()
	e1, created := p.Get(1)
	if e1 == nil || !created {
		t.Fatal("first Get should create emitter")
	}
	e2, created := p.Get(1)
	if e2 != e1 || created {
		t.Fatal("second Get should return existing emitter")
	}
	p.Remove(1)
	if _, created := p.Get(1); !created {
		t.Fatal("Get after Remove should create a new emitter")
	}
}
