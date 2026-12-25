package ws_conn

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/v587-zyf/gc/enums"
	"github.com/v587-zyf/gc/iface"
)

type fakeMethod struct {
	starts, recvs, stops int32
}

func (m *fakeMethod) Name() string                         { return "fake" }
func (m *fakeMethod) Start(ss iface.IWsSession)            { atomic.AddInt32(&m.starts, 1) }
func (m *fakeMethod) Recv(conn iface.IWsSession, data any) { atomic.AddInt32(&m.recvs, 1) }
func (m *fakeMethod) Stop(ss iface.IWsSession)             { atomic.AddInt32(&m.stops, 1) }

func TestExecuteRecvSynchronousDataSafe(t *testing.T) {
	c := NewConn(context.Background(), nil)
	var got []byte
	c.Hooks().OnRecv("r", func(ss iface.IWsSession, data any) {
		if b, ok := data.([]byte); ok {
			got = append(got, b...)
		}
	})
	buf := []byte("abc")
	c.Hooks().ExecuteRecv(c, buf)
	buf[0] = 'z' // 若回调异步执行，这里会破坏数据
	if string(got) != "abc" {
		t.Fatalf("got %q, want abc", got)
	}
}

func TestHooksConcurrentRegisterAndExecute(t *testing.T) {
	h := NewHooks()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			h.OnStart("k", func(ss iface.IWsSession) {})
			h.OnRecv("k", func(ss iface.IWsSession, data any) {})
			h.OnStop("k", func(ss iface.IWsSession) {})
			h.OnMethod(&fakeMethod{})
		}()
		go func() {
			defer wg.Done()
			c := NewConn(context.Background(), nil)
			h.ExecuteStart(c)
			h.ExecuteRecv(c, []byte("x"))
			h.ExecuteStop(c)
		}()
	}
	wg.Wait()
}

func TestConnCloseAndSend(t *testing.T) {
	c := NewConn(context.Background(), nil)
	c.SetID(9)
	if c.GetID() != 9 {
		t.Fatalf("id=%d", c.GetID())
	}
	if err := c.SendMsg(func(args ...any) ([]byte, error) { return []byte("x"), nil }); err != nil {
		t.Fatalf("SendMsg: %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.Close()
		}()
	}
	wg.Wait()
	if err := c.SendMsg(func(args ...any) ([]byte, error) { return []byte("x"), nil }); err != nil {
		t.Fatalf("SendMsg after close: %v", err)
	}
}

func TestIsHeartbeatTimeoutUsesGivenNow(t *testing.T) {
	c := NewConn(context.Background(), nil)
	// 心跳时间设为很久以前，但传入的 now 也早于超时阈值，应返回 false。
	c.heartbeatTime.Store(time.Now().Add(-2 * enums.HEARTBEAT_TIMEOUT).UnixNano())
	past := time.Now().Add(-enums.HEARTBEAT_TIMEOUT - time.Minute)
	if c.IsHeartbeatTimeout(past) {
		t.Fatal("IsHeartbeatTimeout must use provided now")
	}
	if !c.IsHeartbeatTimeout(time.Now()) {
		t.Fatal("should timeout with current time")
	}
	c.Heartbeat()
	if c.IsHeartbeatTimeout(time.Now()) {
		t.Fatal("heartbeat should refresh")
	}
}
