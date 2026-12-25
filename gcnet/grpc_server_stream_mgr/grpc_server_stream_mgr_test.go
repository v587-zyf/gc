package grpc_server_stream_mgr

import (
	"sync"
	"testing"

	"google.golang.org/grpc"
)

func TestStreamMgrAddGetDel(t *testing.T) {
	g := NewGrpcClientStream()
	if err := g.Init(Option(func(o *GrpcOption) {}), func(o *GrpcOption) {}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	var s1, s2 grpc.ServerStream = nil, nil
	g.Add(1, 10, s1)
	g.Add(1, 11, s2)
	g.Add(2, 20, s1)

	got := g.GetStreamByType(1)
	if len(got) != 2 {
		t.Fatalf("len=%d want 2", len(got))
	}
	// 返回副本
	got[99] = s1
	if len(g.GetStreamByType(1)) != 2 {
		t.Fatal("GetStreamByType must return a copy")
	}
	if g.RandStreamByType(2) != s1 {
		t.Fatal("RandStreamByType mismatch")
	}
	g.Del(1, 10)
	g.Del(1, 10)
	if g.GetStreamByType(1)[10] != nil || len(g.GetStreamByType(1)) != 1 {
		t.Fatal("Del failed")
	}
	g.Del(1, 11)
	if g.GetStreamByType(1) != nil {
		t.Fatal("empty type map should be deleted")
	}
	if g.RandStreamByType(999) != nil {
		t.Fatal("unknown type should return nil")
	}
}

func TestStreamMgrConcurrent(t *testing.T) {
	g := NewGrpcClientStream()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				id := uint64(i*100 + j)
				g.Add(int32(i%3), id, nil)
				g.Del(int32(i%3), id)
			}
		}(i)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = g.GetStreamByType(int32(j % 3))
				_ = g.RandStreamByType(int32(j % 3))
			}
		}()
	}
	wg.Wait()
}
