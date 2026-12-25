package tcp_session

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/v587-zyf/gc/iface"
)

func TestSessionStartRecvSendClose(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()

	s := NewSession(context.Background(), server)

	var starts, stops int32
	recvCh := make(chan string, 4)
	s.Hooks().OnStart(func(ss iface.ITcpSession) { atomic.AddInt32(&starts, 1) })
	s.Hooks().OnStop(func(ss iface.ITcpSession) { atomic.AddInt32(&stops, 1) })
	s.Hooks().OnRecv(func(ss iface.ITcpSession, data any) {
		if b, ok := data.([]byte); ok {
			recvCh <- string(b)
		}
	})

	s.Start()
	if atomic.LoadInt32(&starts) != 1 {
		t.Fatalf("start hook called %d times, want 1", starts)
	}

	if _, err := client.Write([]byte("hello")); err != nil {
		t.Fatalf("client write: %v", err)
	}
	select {
	case got := <-recvCh:
		if got != "hello" {
			t.Fatalf("recv %q, want hello", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("recv hook not called")
	}

	if err := s.SendMsg(func(args ...any) ([]byte, error) {
		return []byte("world"), nil
	}); err != nil {
		t.Fatalf("SendMsg: %v", err)
	}
	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 16)
	n, err := client.Read(buf)
	if err != nil || string(buf[:n]) != "world" {
		t.Fatalf("client read %q err=%v", buf[:n], err)
	}

	// 并发 Close 只应触发一次 Stop 钩子。
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.Close()
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&stops); got != 1 {
		t.Fatalf("stop hook called %d times, want 1", got)
	}
	if err := s.SendMsg(func(args ...any) ([]byte, error) { return []byte("x"), nil }); err == nil {
		t.Fatal("SendMsg after Close should fail")
	}
}

func TestSessionNilCtxAndHeartbeat(t *testing.T) {
	s := NewSession(context.TODO(), nil)
	if s.GetCtx() == nil {
		t.Fatal("ctx should not be nil")
	}
	s.Heartbeat()
	if s.IsHeartbeatTimeout(time.Now()) {
		t.Fatal("fresh heartbeat should not timeout")
	}
	if !s.IsHeartbeatTimeout(time.Now().Add(24 * time.Hour)) {
		t.Fatal("old heartbeat should timeout")
	}
	// nil conn 下 Close 不应 panic。
	_ = s.Close()
	_ = s.Close()
}

func TestSessionHooksConcurrentRegisterAndExecute(t *testing.T) {
	s := NewSession(context.Background(), nil)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			s.Hooks().OnRecv(func(ss iface.ITcpSession, data any) {})
			s.Hooks().OnStart(func(ss iface.ITcpSession) {})
			s.Hooks().OnStop(func(ss iface.ITcpSession) {})
		}()
		go func() {
			defer wg.Done()
			s.Hooks().ExecuteStart(s)
			s.Hooks().ExecuteRecv(s, []byte("x"))
			s.Hooks().ExecuteStop(s)
		}()
	}
	wg.Wait()
}
