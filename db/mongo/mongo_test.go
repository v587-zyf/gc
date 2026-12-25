package mongo

import (
	"context"
	"testing"
)

func TestMongoNilSafe(t *testing.T) {
	m := NewMongo()
	if m.DB("x") != nil || m.Collection("x") != nil {
		t.Fatal("nil client/db should return nil")
	}
	m.Close()
	if DB("x") != nil || Collection("x") != nil {
		t.Fatal("package funcs should be nil-safe before Init")
	}
	if Get() != nil {
		t.Fatal("Get should be nil before Init")
	}
}

func TestMongoInitInvalidURI(t *testing.T) {
	m := NewMongo()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// 非法 URI 应尽快返回错误且不 panic
	if err := m.Init(ctx, WithUri("://bad-uri"), WithDb("test"), func(o *MongoOption) {}); err == nil {
		t.Fatal("expected error for invalid uri")
	}
	m.Close()
}
