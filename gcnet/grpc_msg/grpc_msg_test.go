package grpc_msg

import (
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
)

func TestGrpcMsgInitSendAndCancel(t *testing.T) {
	g := NewGrpcMsg()
	if err := g.Init(nil, WithSize(2), func(o *GrpcOption) { o.size = 2 }); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if g.ctx == nil {
		t.Fatal("ctx should not be nil")
	}
	msg := &emptypb.Empty{}
	g.SendToMsg(msg)
	select {
	case got := <-g.GetMsg():
		if got != msg {
			t.Fatal("received wrong msg")
		}
	case <-time.After(time.Second):
		t.Fatal("msg not received")
	}

	// ctx 取消后，满队列发送不阻塞。
	g.SendToMsg(msg)
	g.SendToMsg(msg)
	g.cancel()
	done := make(chan struct{})
	go func() {
		g.SendToMsg(msg)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("SendToMsg blocked after ctx cancel")
	}
}

func TestGrpcMsgNilSafe(t *testing.T) {
	g := NewGrpcMsg()
	g.SendToMsg(nil) // msgCh 未初始化不应 panic
	if g.GetMsg() != nil {
		t.Fatal("GetMsg before Init should be nil")
	}
	// 包级函数在未初始化时也应安全。
	SendToMsg(nil)
	if GetMsg() != nil {
		t.Fatal("package GetMsg before InitGrpcMsg should be nil")
	}
}

func TestGrpcMsgWithNonPositiveSizeUsesDefault(t *testing.T) {
	g := NewGrpcMsg()
	if err := g.Init(nil, WithSize(-1)); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if got := cap(g.GetMsg()); got != DEF_SIZE {
		t.Fatalf("cap=%d want default %d", got, DEF_SIZE)
	}
	if DEF_SIZE > 1024*1024 {
		t.Fatalf("DEF_SIZE too large: %d", DEF_SIZE)
	}
}

func TestGrpcMsgReInitResetsSizeAndCancelsOldCtx(t *testing.T) {
	g := NewGrpcMsg()
	if err := g.Init(nil, WithSize(4)); err != nil {
		t.Fatalf("Init: %v", err)
	}
	oldCtx := g.ctx
	if err := g.Init(nil); err != nil {
		t.Fatalf("re-Init: %v", err)
	}
	select {
	case <-oldCtx.Done():
	default:
		t.Fatal("old ctx should be cancelled on re-Init")
	}
	if got := cap(g.GetMsg()); got != DEF_SIZE {
		t.Fatalf("cap after re-Init=%d want %d", got, DEF_SIZE)
	}
}
