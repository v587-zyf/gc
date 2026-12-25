package tcp_handler

import (
	"context"
	"sync"
	"testing"

	"github.com/v587-zyf/gc/gcnet/tcp_session"
	"github.com/v587-zyf/gc/iface"
)

func TestTcpHandlerRegisterAndCallbacks(t *testing.T) {
	h := NewTcpHandler()
	var startN, recvN, stopN int
	if err := h.Init(nil,
		WithName("h"),
		WithStartFn(func(s iface.ITcpSession) { startN++ }),
		WithRecvFn(func(s iface.ITcpSession, data any) { recvN++ }),
		WithStopFn(func(s iface.ITcpSession) { stopN++ }),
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
	h.Register(1, func(ss iface.ITcpSession, data any) { called++ })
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
	var _ tcp_session.Recv = fn
}

func TestTcpHandlerConcurrent(t *testing.T) {
	h := NewTcpHandler()
	_ = h.Init(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				h.Register(uint32(i*50+j), func(iface.ITcpSession, any) {})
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
