package ws_session

import (
	"sync"

	"github.com/v587-zyf/gc/iface"
)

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
	if key == "" || fn == nil {
		return
	}
	h.mu.Lock()
	h.startMethods[key] = fn
	h.mu.Unlock()
}

func (h *Hooks) OnRecv(key string, fn Recv) {
	if key == "" || fn == nil {
		return
	}
	h.mu.Lock()
	h.recvMethods[key] = fn
	h.mu.Unlock()
}

func (h *Hooks) OnStop(key string, fn Call) {
	if key == "" || fn == nil {
		return
	}
	h.mu.Lock()
	h.stopMethods[key] = fn
	h.mu.Unlock()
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
	h.startMethods[key] = method.Start
	h.recvMethods[key] = method.Recv
	h.stopMethods[key] = method.Stop
	h.mu.Unlock()
}

func (h *Hooks) OnHooks(hooks *Hooks) {
	if hooks == nil {
		return
	}
	s, r, e := hooks.snapshot()
	h.mu.Lock()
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
	h.mu.Unlock()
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

func (h *Hooks) ExecuteStart(ss iface.IWsSession) {
	start, _, _ := h.snapshot()
	for _, v := range start {
		v(ss)
	}
}

func (h *Hooks) ExecuteRecv(ss iface.IWsSession, data []byte) {
	_, recv, _ := h.snapshot()
	for _, v := range recv {
		v(ss, data)
	}
}

func (h *Hooks) ExecuteStop(ss iface.IWsSession) {
	_, _, stop := h.snapshot()
	for _, v := range stop {
		v(ss)
	}
}
