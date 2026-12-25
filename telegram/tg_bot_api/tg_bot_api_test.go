package tg_bot_api

import (
	"testing"
)

func TestTgBotAPINilSafe(t *testing.T) {
	if Get() != nil || GetCtx() != nil {
		t.Fatal("nil-safe accessors expected before Init")
	}
	tb := NewTgBot()
	if tb.Get() != nil {
		t.Fatal("Get should be nil before Init")
	}
}

func TestTgBotAPIOptions(t *testing.T) {
	o := NewGrpcOption()
	WithToken("tok")(o)
	if o.token != "tok" {
		t.Fatalf("token=%q", o.token)
	}
}
