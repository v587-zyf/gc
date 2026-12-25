package ws_conn

import (
	"runtime/debug"
	"sync"

	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

type Recv func(conn iface.IWsSession, data any)

type Call func(ss iface.IWsSession)

type Hooks struct {
	mu sync.RWMutex

	startMethods map[string]Call
	recvMethods  map[string]Recv
	stopMethods  map[string]Call
}

func NewHooks() *Hooks {
	return &Hooks{
		startMethods: make(map[string]Call),
		recvMethods:  make(map[string]Recv),
		stopMethods:  make(map[string]Call),
	}
}

func (h *Hooks) OnStart(key string, fn Call) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if key == "" || fn == nil {
		return
	}
	h.startMethods[key] = fn
}

func (h *Hooks) OnRecv(key string, fn Recv) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if key == "" || fn == nil {
		return
	}
	h.recvMethods[key] = fn
}

func (h *Hooks) OnStop(key string, fn Call) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if key == "" || fn == nil {
		return
	}
	h.stopMethods[key] = fn
}

func (h *Hooks) OnMethod(method iface.IWsSessionMethod) {
	if method == nil {
		return
	}
	key := method.Name()
	if key == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.startMethods[key] = method.Start
	h.recvMethods[key] = method.Recv
	h.stopMethods[key] = method.Stop
}

func (h *Hooks) OnHooks(hooks *Hooks) {
	if hooks == nil {
		return
	}
	s, r, e := hooks.snapshot()
	h.mu.Lock()
	defer h.mu.Unlock()

	for key, fn := range s {
		if key != "" && fn != nil {
			h.startMethods[key] = fn
		}
	}
	for key, fn := range r {
		if key != "" && fn != nil {
			h.recvMethods[key] = fn
		}
	}
	for key, fn := range e {
		if key != "" && fn != nil {
			h.stopMethods[key] = fn
		}
	}
}

func (h *Hooks) snapshot() (start map[string]Call, recv map[string]Recv, stop map[string]Call) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	start = make(map[string]Call, len(h.startMethods))
	recv = make(map[string]Recv, len(h.recvMethods))
	stop = make(map[string]Call, len(h.stopMethods))
	for k, v := range h.startMethods {
		start[k] = v
	}
	for k, v := range h.recvMethods {
		recv[k] = v
	}
	for k, v := range h.stopMethods {
		stop[k] = v
	}
	return
}

func safeCall(fn Call, ss iface.IWsSession, name string) {
	defer func() {
		if r := recover(); r != nil {
			log.Error(name+" panic", zap.Any("r", r), zap.String("stack", string(debug.Stack())))
		}
	}()
	fn(ss)
}

func safeRecv(fn Recv, ss iface.IWsSession, data any) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("ExecuteRecv panic", zap.Any("r", r), zap.String("stack", string(debug.Stack())))
		}
	}()
	fn(ss, data)
}

// ExecuteStart 同步执行所有启动钩子；单个钩子 panic 不会影响其他钩子。
func (h *Hooks) ExecuteStart(ss iface.IWsSession) {
	start, _, _ := h.snapshot()
	for _, v := range start {
		safeCall(v, ss, "ExecuteStart")
	}
}

// ExecuteRecv 同步执行所有收包钩子，避免缓冲池内存被异步复用。
func (h *Hooks) ExecuteRecv(ss iface.IWsSession, data []byte) {
	_, recv, _ := h.snapshot()
	for _, v := range recv {
		safeRecv(v, ss, data)
	}
}

func (h *Hooks) ExecuteStop(ss iface.IWsSession) {
	_, _, stop := h.snapshot()
	for _, v := range stop {
		safeCall(v, ss, "ExecuteStop")
	}
}
