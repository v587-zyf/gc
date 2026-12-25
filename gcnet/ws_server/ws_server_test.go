package ws_server

import (
	"net"
	"net/http"
	"testing"
	"time"
)

func TestWsServerLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	s := NewWsServer()
	if err := s.Init(nil, WithAddr(addr), func(o *WsOption) {}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	done := make(chan struct{})
	go func() {
		s.Start()
		close(done)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, reqErr := http.Get("http://" + addr + "/api/test")
		if reqErr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status=%d", resp.StatusCode)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("request failed: %v", reqErr)
		}
		time.Sleep(10 * time.Millisecond)
	}

	s.Stop()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Start did not return after Stop")
	}
	s.Stop()
}
