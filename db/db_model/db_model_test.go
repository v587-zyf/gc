package db_model

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/v587-zyf/gc/iface"
	"gopkg.in/gorp.v1"
)

type fakeModel struct {
	dbMap *gorp.DbMap
	db    *sql.DB
}

func (f *fakeModel) SetDbMap(dbMap *gorp.DbMap) { f.dbMap = dbMap }
func (f *fakeModel) DbMap() *gorp.DbMap         { return f.dbMap }
func (f *fakeModel) SetDb(db *sql.DB)           { f.db = db }
func (f *fakeModel) Db() *sql.DB                { return f.db }

var _ iface.IDBModel = (*fakeModel)(nil)

func TestDBModelRegisterIdempotent(t *testing.T) {
	m := NewDBModelMap()
	m.Register("k", nil, nil) // nil model 忽略
	a := &fakeModel{}
	b := &fakeModel{}
	m.Register("k", a, nil)
	m.Register("k", a, nil)
	m.Register("k", b, nil)
	if len(m.modelMap["k"]) != 2 {
		t.Fatalf("len=%d want 2", len(m.modelMap["k"]))
	}
}

func TestDBModelInitOptionsNoPanic(t *testing.T) {
	m := NewDBModelMap()
	if err := m.Init(nil,
		WithDatabase("k", &DBModelOptionUnit{uri: ""}),
		func(o *DBModelOption) { o.enableDbTrace = true },
	); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if m.ctx == nil {
		t.Fatal("ctx should not be nil")
	}
	if !m.options.enableDbTrace || m.options.databases["k"] == nil {
		t.Fatal("options not applied")
	}
	// 空 uri 被跳过，不尝试连接数据库
	if err := m.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
}

func TestDBModelStartInvalidURI(t *testing.T) {
	m := NewDBModelMap()
	_ = m.Init(context.Background(), WithDatabase("k", &DBModelOptionUnit{uri: "bad-dsn"}))
	m.Register("k", &fakeModel{}, func(*gorp.DbMap) {})
	if err := m.Start(); err == nil {
		t.Fatal("expected error for invalid dsn")
	}
}

func TestDBModelConcurrentRegister(t *testing.T) {
	m := NewDBModelMap()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			m.Register("k", &fakeModel{}, nil)
		}()
		go func() {
			defer wg.Done()
			_ = m.Init(context.Background())
		}()
	}
	wg.Wait()
	if len(m.modelMap["k"]) == 0 {
		t.Fatal("models not registered")
	}
}

func TestPackageRegisterBeforeInit(t *testing.T) {
	// 包级 defDb 已初始化，init 阶段 Register 不应 panic
	Register("pkg_test", &fakeModel{}, nil)
	if err := Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	_ = Init(context.Background())
}
