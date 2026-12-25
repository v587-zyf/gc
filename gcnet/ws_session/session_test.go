package ws_session

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/v587-zyf/gc/iface"
)

type fakeMethod struct {
	starts, recvs, stops int32
}

func (m *fakeMethod) Name() string                                 { return "fake" }
func (m *fakeMethod) Start(ss iface.IWsSession)                    { atomic.AddInt32(&m.starts, 1) }
func (m *fakeMethod) Recv(conn iface.IWsSession, data any)         { atomic.AddInt32(&m.recvs, 1) }
func (m *fakeMethod) Stop(ss iface.IWsSession)                     { atomic.AddInt32(&m.stops, 1) }

func TestHooksOnMethodNoDeadlock(t *testing.T) {
	h := NewHooks()
	m := &fakeMethod{}
	done := make(chan struct{})
	go func() {
		h.OnMethod(m)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("OnMethod deadlocked")
	}
}

func TestHooksConcurrentRegisterAndExecute(t *testing.T) {
	h := NewHooks()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			h.OnStart("k", func(ss iface.IWsSession) {})
			h.OnRecv("k", func(ss iface.IWsSession, data any) {})
			h.OnStop("k", func(ss iface.IWsSession) {})
			h.OnMethod(&fakeMethod{})
		}(i)
		go func() {
			defer wg.Done()
			s := NewSession(context.Background(), nil)
			h.ExecuteStart(s)
			h.ExecuteRecv(s, []byte("x"))
			h.ExecuteStop(s)
		}()
	}
	wg.Wait()
}

func TestSessionCloseAndSend(t *testing.T) {
	s := NewSession(context.Background(), nil)
	if got := s.GetID(); got != 0 {
		t.Fatalf("id=%d", got)
	}
	s.SetID(5)
	if s.GetID() != 5 {
		t.Fatalf("id=%d want 5", s.GetID())
	}
	if err := s.SendMsg(func(args ...any) ([]byte, error) { return []byte("data"), nil }); err != nil {
		t.Fatalf("SendMsg: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.Close()
		}()
	}
	wg.Wait()
	if err := s.SendMsg(func(args ...any) ([]byte, error) { return []byte("x"), nil }); err != nil {
		t.Fatalf("SendMsg after close: %v", err)
	}
}

func TestSessionHeartbeat(t *testing.T) {
	s := NewSession(context.Background(), nil)
	if s.IsHeartbeatTimeout(time.Now()) {
		t.Fatal("fresh heartbeat should not timeout")
	}
	if !s.IsHeartbeatTimeout(time.Now().Add(24 * time.Hour)) {
		t.Fatal("should timeout in future")
	}
	s.Heartbeat()
	if s.IsHeartbeatTimeout(time.Now()) {
		t.Fatal("heartbeat should refresh")
	}
}
