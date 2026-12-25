package state

import (
	"strings"
	"testing"
	"time"

	"github.com/v587-zyf/gc/iface"
)

type recordState struct {
	name   string
	events *[]string
}

func (s *recordState) Enter()         { *s.events = append(*s.events, s.name+":enter") }
func (s *recordState) ExecuteBefore() { *s.events = append(*s.events, s.name+":before") }
func (s *recordState) Execute()       { *s.events = append(*s.events, s.name+":execute") }
func (s *recordState) ExecuteAfter()  { *s.events = append(*s.events, s.name+":after") }
func (s *recordState) End()           { *s.events = append(*s.events, s.name+":end") }

func TestFsmStartEnablesRun(t *testing.T) {
	var events []string
	a := &recordState{name: "a", events: &events}
	f := NewFsm()
	f.Start(a)
	if !f.GetRunState() {
		t.Fatal("Start should set fsm to running")
	}
	f.Run()
	want := []string{"a:enter", "a:before", "a:execute", "a:after"}
	if len(events) != len(want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("events = %v, want %v", events, want)
		}
	}
}

func TestFsmPauseRecover(t *testing.T) {
	var events []string
	a := &recordState{name: "a", events: &events}
	f := NewFsm()
	f.Start(a)
	f.Pause()
	f.Run()
	if len(events) != 1 {
		t.Fatalf("paused fsm should not execute, events=%v", events)
	}
	f.Recover()
	f.Run()
	if len(events) != 4 {
		t.Fatalf("recovered fsm should execute, events=%v", events)
	}
}

func TestFsmSleepTime(t *testing.T) {
	var events []string
	a := &recordState{name: "a", events: &events}
	f := NewFsm()
	f.Start(a)
	f.SetSleepTime(5000)
	f.Run()
	if len(events) != 1 {
		t.Fatalf("sleeping fsm should not execute, events=%v", events)
	}
}

func TestFsmEventTransition(t *testing.T) {
	var events []string
	a := &recordState{name: "a", events: &events}
	b := &recordState{name: "b", events: &events}
	f := NewFsm()
	f.Start(a)
	f.Register(1, []iface.IState{a}, b)
	if err := f.Event(1); err != nil {
		t.Fatalf("Event: %v", err)
	}
	f.Run()
	if len(events) < 4 || events[1] != "a:end" || events[2] != "b:enter" {
		t.Fatalf("unexpected events: %v", events)
	}
	// a -> b is not registered; a -> b was consumed; no reverse transition.
	if err := f.Event(2); err == nil {
		t.Fatal("expected error for unknown trigger")
	}
}

func TestFsmEventWithoutStart(t *testing.T) {
	f := NewFsm()
	if err := f.Event(1); err == nil {
		t.Fatal("expected error when fsm not started")
	}
}

type callbackState struct {
	name      string
	events    *[]string
	onEnter   func()
	onExecute func()
	onEnd     func()
}

func (s *callbackState) Enter() {
	*s.events = append(*s.events, s.name+":enter")
	if s.onEnter != nil {
		s.onEnter()
	}
}
func (s *callbackState) ExecuteBefore() { *s.events = append(*s.events, s.name+":before") }
func (s *callbackState) Execute() {
	*s.events = append(*s.events, s.name+":execute")
	if s.onExecute != nil {
		s.onExecute()
	}
}
func (s *callbackState) ExecuteAfter() { *s.events = append(*s.events, s.name+":after") }
func (s *callbackState) End() {
	*s.events = append(*s.events, s.name+":end")
	if s.onEnd != nil {
		s.onEnd()
	}
}

func TestFsmReentrantCallbacksDoNotDeadlock(t *testing.T) {
	var events []string
	f := NewFsm()
	a := &callbackState{name: "a", events: &events}
	b := &callbackState{name: "b", events: &events}
	c := &callbackState{name: "c", events: &events}
	d := &callbackState{name: "d", events: &events}
	a.onEnter = func() {
		// Enter 回调内重入 Event 不应死锁。
		if err := f.Event(1); err != nil {
			t.Errorf("Event in Enter: %v", err)
		}
	}
	a.onExecute = func() {
		f.Pause()
	}
	b.onEnd = func() {
		// End 回调内重入 Event 将 c 再切到 d，外层不应再对 c 重复 Enter。
		if err := f.Event(3); err != nil {
			t.Errorf("Event in End: %v", err)
		}
	}
	f.Register(1, []iface.IState{a}, b)
	f.Register(2, []iface.IState{b}, c)
	f.Register(3, []iface.IState{c}, d)

	done := make(chan struct{})
	go func() {
		defer close(done)
		f.Start(a)
		f.Run()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("fsm callback reentry deadlocked")
	}

	evDone := make(chan error, 1)
	go func() { evDone <- f.Event(2) }()
	select {
	case err := <-evDone:
		if err != nil {
			t.Fatalf("Event(2): %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("fsm Event callback reentry deadlocked")
	}

	// Start Enter 内 Event(1): a.End -> b.Enter；随后 Run 执行 b，b.Execute 调 Pause。
	// 再触发 Event(2): 当前切到 c，b.End 内 Event(3) 把 c 切到 d；外层看到当前已非 c，不再调用 c.Enter。
	joined := strings.Join(events, ",")
	if !strings.Contains(joined, "a:enter") || !strings.Contains(joined, "a:end") ||
		!strings.Contains(joined, "b:enter") || !strings.Contains(joined, "b:execute") ||
		!strings.Contains(joined, "b:end") || !strings.Contains(joined, "c:end") ||
		!strings.Contains(joined, "d:enter") {
		t.Fatalf("unexpected events: %s", joined)
	}
	if strings.Count(joined, "d:enter") != 1 || strings.Contains(joined, "c:enter") {
		t.Fatalf("unexpected state entries: %s", joined)
	}
}
