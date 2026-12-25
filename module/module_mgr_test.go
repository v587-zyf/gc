package module

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/v587-zyf/gc/iface"
)

type fakeModule struct {
	name     string
	initErr  error
	startErr error

	mu     sync.Mutex
	events []string
}

func (m *fakeModule) Name() string { return m.name }
func (m *fakeModule) Init(ctx context.Context, opts ...iface.Option) error {
	m.mu.Lock()
	m.events = append(m.events, "init")
	m.mu.Unlock()
	return m.initErr
}
func (m *fakeModule) Start() error {
	m.mu.Lock()
	m.events = append(m.events, "start")
	m.mu.Unlock()
	return m.startErr
}
func (m *fakeModule) Run() {}
func (m *fakeModule) Stop() {
	m.mu.Lock()
	m.events = append(m.events, "stop")
	m.mu.Unlock()
}

func TestModuleMgrAddDuplicatePanics(t *testing.T) {
	mm := NewModuleMgr()
	mm.Add(&fakeModule{name: "a"})
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate Add should panic")
		}
	}()
	mm.Add(&fakeModule{name: "a"})
}

func TestModuleMgrAddNilPanics(t *testing.T) {
	mm := NewModuleMgr()
	defer func() {
		if recover() == nil {
			t.Fatal("nil Add should panic")
		}
	}()
	mm.Add(nil)
}

func TestModuleMgrDelAndLength(t *testing.T) {
	mm := NewModuleMgr()
	a := &fakeModule{name: "a"}
	mm.Add(a)
	if mm.Length() != 1 {
		t.Fatalf("Length = %d, want 1", mm.Length())
	}
	if mm.Get("a") != a {
		t.Fatal("Get returned wrong module")
	}
	mm.Del("a")
	if mm.Length() != 0 || mm.Get("a") != nil {
		t.Fatal("module not deleted")
	}
}

func TestModuleMgrInitCollectsErrors(t *testing.T) {
	mm := NewModuleMgr()
	mm.Add(&fakeModule{name: "ok"})
	mm.Add(&fakeModule{name: "bad", initErr: errors.New("boom")})

	err := mm.Init(context.Background())
	if err == nil {
		t.Fatal("expected joined error")
	}
	if got := err.Error(); !strings.Contains(got, "bad init: boom") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestModuleMgrStartCollectsErrors(t *testing.T) {
	mm := NewModuleMgr()
	mm.Add(&fakeModule{name: "bad", startErr: errors.New("nope")})
	if err := mm.Start(); err == nil {
		t.Fatal("expected error from Start")
	}
}

func TestModuleMgrEmptyErrors(t *testing.T) {
	mm := NewModuleMgr()
	if err := mm.Init(context.Background()); err == nil {
		t.Fatal("expected error when no module")
	}
	if err := mm.Start(); err == nil {
		t.Fatal("expected error when no module")
	}
}

func TestModuleMgrStopReverseOrder(t *testing.T) {
	mm := NewModuleMgr()
	a := &fakeModule{name: "a"}
	b := &fakeModule{name: "b"}
	mm.Add(a)
	mm.Add(b)
	mm.Stop()
	if len(a.events) != 1 || a.events[0] != "stop" || len(b.events) != 1 || b.events[0] != "stop" {
		t.Fatalf("unexpected events: a=%v b=%v", a.events, b.events)
	}
}

func TestDefModuleNilContext(t *testing.T) {
	var m DefModule
	if err := m.Init(nil); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if m.GetCtx() == nil {
		t.Fatal("GetCtx should not return nil after Init(nil)")
	}
	var zero DefModule
	if zero.GetCtx() == nil {
		t.Fatal("GetCtx before Init should fall back to Background")
	}
}
