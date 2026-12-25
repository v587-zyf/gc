package ws_handler

import (
	"context"
	"sync"
	"testing"

	"github.com/v587-zyf/gc/iface"
)

func TestWsHandlerRegisterAndCallbacks(t *testing.T) {
	h := NewWsHandler()
	var startN, recvN, stopN int
	if err := h.Init(nil,
		WithName("h"),
		WithStartFn(func(s iface.IWsSession) { startN++ }),
		WithRecvFn(func(s iface.IWsSession, data any) { recvN++ }),
		WithStopFn(func(s iface.IWsSession) { stopN++ }),
	); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if h.Name() != "h" {
		t.Fatalf("Name=%q", h.Name())
	}
	if h.HasHandler(1) || h.GetHandler(1) != nil {
		t.Fatal("unexpected handler")
	}
	var called int
	h.Register(1, func(ss iface.IWsSession, data any) { called++ })
	if !h.HasHandler(1) {
		t.Fatal("HasHandler should be true")
	}
	fn := h.GetHandler(1)
	if fn == nil {
		t.Fatal("GetHandler nil")
	}
	fn(nil, nil)
	h.Start(nil)
	h.Recv(nil, nil)
	h.Stop(nil)
	if called != 1 || startN != 1 || recvN != 1 || stopN != 1 {
		t.Fatalf("called=%d start=%d recv=%d stop=%d", called, startN, recvN, stopN)
	}
}

func TestWsHandlerConcurrent(t *testing.T) {
	h := NewWsHandler()
	_ = h.Init(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				h.Register(uint32(i*50+j), func(iface.IWsSession, any) {})
			}
		}(i)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = h.HasHandler(uint32(i*50 + j))
				_ = h.GetHandler(uint32(i*50 + j))
			}
		}(i)
	}
	wg.Wait()
}
