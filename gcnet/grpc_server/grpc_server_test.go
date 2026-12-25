package grpc_server

import (
	"context"
	"net"
	"testing"
)

func TestGrpcServerInitInvalidAddr(t *testing.T) {
	s := NewGrpcServer()
	if err := s.Init(nil, WithListenAddr("bad addr")); err == nil {
		t.Fatal("expected listen error for bad addr")
	}
	s.Stop() // 未初始化完成时 Stop 不应 panic
}

func TestGrpcServerLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	s := NewGrpcServer()
	if err := s.Init(context.Background(), WithListenAddr(addr)); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if s.GetServer() == nil || s.GetCtx() == nil {
		t.Fatal("server/ctx should be initialized")
	}
	go s.Start()
	s.Stop()
	s.Stop()
}
