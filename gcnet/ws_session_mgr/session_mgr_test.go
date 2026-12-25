package ws_session_mgr

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/v587-zyf/gc/iface"
)

type fakeSession struct {
	id      uint64
	timeout atomic.Bool
	closed  atomic.Int32
}

func (f *fakeSession) Set(key string, value any)                               {}
func (f *fakeSession) Get(key string) (any, bool)                              { return nil, false }
func (f *fakeSession) Remove(key string)                                       {}
func (f *fakeSession) GetID() uint64                                           { return f.id }
func (f *fakeSession) SetID(id uint64)                                         { f.id = id }
func (f *fakeSession) Start()                                                  {}
func (f *fakeSession) Close() error                                            { f.closed.Add(1); return nil }
func (f *fakeSession) GetConn() iface.IConn                                    { return nil }
func (f *fakeSession) GetCtx() context.Context                                 { return context.Background() }
func (f *fakeSession) SendMsg(fn func(...any) ([]byte, error), a ...any) error { return nil }
func (f *fakeSession) DoSomething(fn func(...any) bool) bool                   { return fn() }
func (f *fakeSession) CheckSomething(fn func(...any) bool) bool                { return fn() }
func (f *fakeSession) IsHeartbeatTimeout(now time.Time) bool                   { return f.timeout.Load() }

var _ iface.IWsSession = (*fakeSession)(nil)

func TestWsSessionMgrChannelsInitialized(t *testing.T) {
	m := NewSessionMgr()
	if m.RegisterCh == nil || m.LoginCh == nil || m.UnRegisterCh == nil {
		t.Fatal("channels must be initialized")
	}
}

func TestWsSessionMgrAllAndOnlineCounts(t *testing.T) {
	m := NewSessionMgr()
	a := &fakeSession{id: 1}
	b := &fakeSession{id: 2}

	m.AllAdd(a)
	m.AllAdd(a)
	if m.AllLength() != 1 || !m.IsConn(a) {
		t.Fatalf("AllLength=%d IsConn=%v", m.AllLength(), m.IsConn(a))
	}
	m.AllAdd(nil)
	m.AllDel(nil)
	m.AllDel(a)
	m.AllDel(a)
	if m.AllLength() != 0 {
		t.Fatalf("AllLength=%d want 0", m.AllLength())
	}

	m.OnlineAdd(1, a)
	m.OnlineAdd(1, b)
	if m.OnlineLen() != 1 {
		t.Fatalf("OnlineLen=%d want 1", m.OnlineLen())
	}
	if got, ok := m.IsOnline(1); !ok || got != b {
		t.Fatalf("IsOnline got=%v ok=%v", got, ok)
	}
	m.OnlineDel(1)
	m.OnlineDel(1)
	if m.OnlineLen() != 0 {
		t.Fatalf("OnlineLen=%d want 0", m.OnlineLen())
	}
}

func TestWsSessionMgrAllRangeSkipsBadValues(t *testing.T) {
	m := NewSessionMgr()
	m.AllAdd(&fakeSession{id: 1})
	m.allClients.Store("bad", "not-a-session")
	count := 0
	m.AllRange(func(ss iface.IWsSession) bool {
		count++
		return true
	})
	if count != 1 {
		t.Fatalf("count=%d want 1", count)
	}
	m.OnlineRange(func(userID uint64, ss iface.IWsSession) {})
	// GetAll 返回快照，后续修改不影响已返回结果
	all := m.GetAll()
	if len(all) != 1 {
		t.Fatalf("len(GetAll)=%d want 1", len(all))
	}
}

func TestWsSessionMgrDisconnectOnlyRemovesMatchingSession(t *testing.T) {
	m := NewSessionMgr()
	oldS := &fakeSession{id: 7}
	newS := &fakeSession{id: 7}
	m.AllAdd(oldS)
	m.AllAdd(newS)
	m.Login(oldS)
	m.Login(newS)
	if got, _ := m.IsOnline(7); got != newS {
		t.Fatal("new session should be online")
	}
	m.Disconnect(oldS)
	if got, ok := m.IsOnline(7); !ok || got != newS {
		t.Fatal("disconnect old session must not remove new session")
	}
	if m.IsConn(oldS) || !m.IsConn(newS) || m.AllLength() != 1 {
		t.Fatalf("all clients wrong after disconnect: len=%d old=%v new=%v", m.AllLength(), m.IsConn(oldS), m.IsConn(newS))
	}
	m.Disconnect(newS)
	if m.OnlineLen() != 0 || m.AllLength() != 0 {
		t.Fatalf("online=%d all=%d", m.OnlineLen(), m.AllLength())
	}
}

func TestWsSessionMgrStartConsumesChannels(t *testing.T) {
	m := NewSessionMgr()
	go m.Start()
	a := &fakeSession{id: 10}
	m.RegisterCh <- a
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && m.AllLength() != 1 {
		time.Sleep(5 * time.Millisecond)
	}
	if !m.IsConn(a) {
		t.Fatal("RegisterCh not consumed")
	}
	m.LoginCh <- a
	for time.Now().Before(deadline) && m.OnlineLen() != 1 {
		time.Sleep(5 * time.Millisecond)
	}
	if got, ok := m.IsOnline(10); !ok || got != a {
		t.Fatal("LoginCh not consumed")
	}
	m.UnRegisterCh <- a
	for time.Now().Before(deadline) && (m.AllLength() != 0 || m.OnlineLen() != 0) {
		time.Sleep(5 * time.Millisecond)
	}
	if m.AllLength() != 0 || m.OnlineLen() != 0 {
		t.Fatalf("UnRegisterCh not consumed: all=%d online=%d", m.AllLength(), m.OnlineLen())
	}
}

func TestWsSessionMgrClearTimeout(t *testing.T) {
	m := NewSessionMgr()
	a := &fakeSession{id: 1}
	a.timeout.Store(true)
	b := &fakeSession{id: 2}
	m.AllAdd(a)
	m.AllAdd(b)
	m.ClearTimeout()
	if a.closed.Load() != 1 || b.closed.Load() != 0 {
		t.Fatalf("closed a=%d b=%d", a.closed.Load(), b.closed.Load())
	}
}

func TestWsSessionMgrStartIdempotent(t *testing.T) {
	m := NewSessionMgr()
	go m.Start()
	a := &fakeSession{id: 1}
	m.RegisterCh <- a
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && m.AllLength() != 1 {
		time.Sleep(5 * time.Millisecond)
	}
	if m.AllLength() != 1 {
		t.Fatal("first Start did not consume register")
	}
	done := make(chan struct{})
	go func() {
		m.Start()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("second Start blocked, expected idempotent start")
	}
}
