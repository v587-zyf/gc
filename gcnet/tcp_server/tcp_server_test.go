package tcp_server

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/v587-zyf/gc/gcnet/tcp_session_mgr"
)

func TestTcpServerInitInvalidAddr(t *testing.T) {
	s := NewTcpServer()
	if err := s.Init(nil, WithListenAddr("bad addr")); err == nil {
		t.Fatal("expected listen error")
	}
	s.Stop()
}

func TestTcpServerLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	s := NewTcpServer()
	if err := s.Init(context.Background(), WithListenAddr(addr)); err != nil {
		t.Fatalf("Init: %v", err)
	}
	done := make(chan struct{})
	go func() {
		s.Start()
		close(done)
	}()

	deadline := time.Now().Add(2 * time.Second)
	var conn net.Conn
	for time.Now().Before(deadline) {
		conn, err = net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	mgr := tcp_session_mgr.GetSessionMgr()
	for time.Now().Before(deadline) && mgr.AllLength() == 0 {
		time.Sleep(10 * time.Millisecond)
	}
	if mgr.AllLength() == 0 {
		t.Fatal("session not registered")
	}
	_ = conn.Close()

	s.Stop()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Start did not return after Stop")
	}
	s.Stop()
}
