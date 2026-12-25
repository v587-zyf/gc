package grpc_server_stream_mgr

import (
	"sync"

	"google.golang.org/grpc"
)

type GrpcServerStreamMgr struct {
	options *GrpcOption

	mu      sync.Mutex
	streams map[int32]map[uint64]grpc.ServerStream // serverType:id:stream
}

func NewGrpcClientStream() *GrpcServerStreamMgr {
	return &GrpcServerStreamMgr{
		options: NewGrpcOption(),
		streams: make(map[int32]map[uint64]grpc.ServerStream),
	}
}

var _ GrpcServerStreamMgr

func (g *GrpcServerStreamMgr) Init(option ...any) (err error) {
	for _, opt := range option {
		switch o := opt.(type) {
		case Option:
			o(g.options)
		case func(*GrpcOption):
			o(g.options)
		}
	}

	return nil
}

func (g *GrpcServerStreamMgr) Add(st int32, id uint64, stream grpc.ServerStream) {
	g.mu.Lock()
	defer g.mu.Unlock()

	streamMap, ok := g.streams[st]
	if !ok {
		g.streams[st] = make(map[uint64]grpc.ServerStream)
		streamMap = g.streams[st]
	}
	streamMap[id] = stream
}

func (g *GrpcServerStreamMgr) Del(st int32, id uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if m, ok := g.streams[st]; ok {
		delete(m, id)
		if len(m) == 0 {
			delete(g.streams, st)
		}
	}
}

// GetStreamByType 返回该类型的副本快照，避免调用方遍历时与 Add/Del 竞态。
func (g *GrpcServerStreamMgr) GetStreamByType(st int32) map[uint64]grpc.ServerStream {
	g.mu.Lock()
	defer g.mu.Unlock()

	src, ok := g.streams[st]
	if !ok {
		return nil
	}
	out := make(map[uint64]grpc.ServerStream, len(src))
	for id, stream := range src {
		out[id] = stream
	}
	return out
}

func (g *GrpcServerStreamMgr) RandStreamByType(st int32) grpc.ServerStream {
	g.mu.Lock()
	defer g.mu.Unlock()

	for _, stream := range g.streams[st] {
		return stream
	}
	return nil
}
