package http_server

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func TestHttpServerInitInvalidAddr(t *testing.T) {
	s := NewHttpServer()
	if err := s.Init(nil, WithListenAddr("bad addr")); err == nil {
		t.Fatal("expected listen error")
	}
}

func TestHttpServerStartServeStop(t *testing.T) {
	addr := freeAddr(t)
	s := NewHttpServer()
	if err := s.Init(context.Background(), WithListenAddr(addr), func(o *HttpOption) {}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s.Get("/ping", func(c *Ctx) (any, error) {
		return map[string]string{"pong": "1"}, nil
	})
	s.Get("/err", func(c *Ctx) (any, error) {
		return nil, context.DeadlineExceeded
	})
	s.Get("/panic", func(c *Ctx) (any, error) {
		panic("boom")
	})

	s.Start()

	url := "http://" + addr
	deadline := time.Now().Add(2 * time.Second)
	var resp *http.Response
	var err error
	for time.Now().Before(deadline) {
		resp, err = http.Get(url + "/ping")
		if err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var r Response
	if err = json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal %q: %v", body, err)
	}
	if !r.Success || r.Code != 0 {
		t.Fatalf("response=%+v", r)
	}

	// 普通错误
	resp, err = http.Get(url + "/err")
	if err != nil {
		t.Fatalf("err request: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	r = Response{}
	_ = json.Unmarshal(body, &r)
	if r.Success || r.Msg == "" {
		t.Fatalf("err response=%+v", r)
	}

	// panic 被 recover 并返回错误码
	resp, err = http.Get(url + "/panic")
	if err != nil {
		t.Fatalf("panic request: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	r = Response{}
	_ = json.Unmarshal(body, &r)
	if r.Success || r.Code == 0 {
		t.Fatalf("panic response=%+v", r)
	}

	done := make(chan struct{})
	go func() {
		s.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop blocked")
	}
	// Stop 后再调用也应安全
	s.Stop()
}
