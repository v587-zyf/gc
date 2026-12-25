package grpc_client

import (
	"testing"
)

func TestGrpcClientInitStop(t *testing.T) {
	c := NewGrpcClient()
	if err := c.Init(nil, WithListenAddr("127.0.0.1:1"), func(o *GrpcOption) {}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if c.GetCtx() == nil {
		t.Fatal("ctx should not be nil")
	}
	if c.GetClient() == nil {
		t.Fatal("client should not be nil")
	}
	c.Stop()
	c.Stop() // 幂等，不 panic
}
