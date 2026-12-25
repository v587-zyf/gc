package mysql

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestArrayScanValue(t *testing.T) {
	var a Array[int]
	v, err := (&a).Value()
	if err != nil || string(v.([]byte)) != "null" {
		t.Fatalf("nil array Value=%v err=%v", v, err)
	}
	var nilArr *Array[int]
	if v, err := nilArr.Value(); err != nil || v != nil {
		t.Fatalf("nil *Array Value=%v err=%v", v, err)
	}
	if err := a.Scan(nil); err != nil || a != nil {
		t.Fatalf("Scan(nil) a=%v err=%v", a, err)
	}
	if err := a.Scan([]byte("[1,2,3]")); err != nil || !reflect.DeepEqual([]int(a), []int{1, 2, 3}) {
		t.Fatalf("Scan []byte a=%v err=%v", a, err)
	}
	if err := a.Scan("[4]"); err != nil || !reflect.DeepEqual([]int(a), []int{4}) {
		t.Fatalf("Scan string a=%v err=%v", a, err)
	}
	if err := a.Scan(123); err == nil {
		t.Fatal("expected error for int input")
	}
}

func TestMapScanValue(t *testing.T) {
	m := Map[string, int]{"a": 1}
	v, err := m.Value()
	if err != nil || v == nil {
		t.Fatalf("Value=%v err=%v", v, err)
	}
	var got Map[string, int]
	if err = got.Scan([]byte(`{"b":2}`)); err != nil || got["b"] != 2 {
		t.Fatalf("got=%v err=%v", got, err)
	}
	if err = got.Scan(`{"c":3}`); err != nil || got["c"] != 3 {
		t.Fatalf("got=%v err=%v", got, err)
	}
	if err = got.Scan(nil); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("nil scan got=%v err=%v", got, err)
	}
	var nilMap *Map[string, int]
	if v, err := nilMap.Value(); err != nil || v != nil {
		t.Fatalf("nil map Value=%v err=%v", v, err)
	}
	if err := nilMap.Scan(nil); err == nil {
		t.Fatal("Scan on nil pointer should error")
	}
}

func TestModelFuncsWithoutInit(t *testing.T) {
	if GetDB() != nil {
		t.Skip("default db already initialized")
	}
	type m struct{ ID int }
	if err := CreateModel(&m{}, nil); err == nil {
		t.Fatal("CreateModel should fail without db")
	}
	if err := SaveModel(&m{}, nil); err == nil {
		t.Fatal("SaveModel should fail without db")
	}
	if err := LoadModel(&m{}); err == nil {
		t.Fatal("LoadModel should fail without db")
	}
	if err := SoftDeleteModel(&m{}, nil); err == nil {
		t.Fatal("SoftDeleteModel should fail without db")
	}
	if err := MustDeleteModel(&m{}, nil); err == nil {
		t.Fatal("MustDeleteModel should fail without db")
	}
	if err := UpdateModel(&m{}, nil); err == nil {
		t.Fatal("UpdateModel should fail without db")
	}
	if err := UpdateWhereModel(&m{}); err == nil {
		t.Fatal("UpdateWhereModel should fail without db")
	}
	if err := CreateManyModel(&[]m{}, nil); err == nil {
		t.Fatal("CreateManyModel should fail without db")
	}
}

func TestMysqlInitErrorAndBadOpt(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	db := NewMysql()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// 未知类型 option 不应 panic
	err := db.Init(ctx, struct{}{}, WithUri("root:root@tcp(127.0.0.1:1)/test?timeout=200ms&parseTime=true"))
	if err == nil {
		t.Skip("unexpectedly connected")
	}
}
