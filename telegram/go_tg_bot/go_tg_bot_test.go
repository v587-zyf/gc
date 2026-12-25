package go_tg_bot

import (
	"testing"
)

func TestGoTgBotNilSafe(t *testing.T) {
	if Get() != nil || GetCtx() != nil {
		t.Fatal("nil-safe accessors expected before Init")
	}
	AddHandle(nil)
	Start()
	StartWebHook()
	if err := ProcessUpdate(nil); err != nil {
		t.Fatalf("ProcessUpdate before init should be nil, got %v", err)
	}
}

func TestGoTgBotOptions(t *testing.T) {
	o := NewGrpcOption()
	WithToken("tok")(o)
	WithWebHookHost("host")(o)
	WithWebHookDir("/tmp")(o)
	if o.token != "tok" || o.webHookHost != "host" || o.webHookDir != "/tmp" {
		t.Fatalf("options=%+v", o)
	}

	b := NewTgBot()
	b.options = o
	b.AddHandle(nil)
	b.Start()
	b.StartWebHook()
	if err := b.ProcessUpdate(nil); err != nil {
		t.Fatalf("ProcessUpdate without dispatcher should be nil, got %v", err)
	}
}
