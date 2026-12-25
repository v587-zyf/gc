package tcp_session

import (
	"sync"

	"github.com/v587-zyf/gc/iface"
)

type Hooks struct {
	mu sync.RWMutex

	onStartFns []Call
	onRecvFns  []Recv
	onStopFns  []Call
}

func NewHooks() *Hooks {
	return &Hooks{
		onStartFns: make([]Call, 0, 2),
		onRecvFns:  make([]Recv, 0, 2),
		onStopFns:  make([]Call, 0, 2),
	}
}

func (h *Hooks) OnStart(fns ...Call) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.onStartFns = append(h.onStartFns, fns...)
}

func (h *Hooks) OnRecv(fns ...Recv) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.onRecvFns = append(h.onRecvFns, fns...)
}

func (h *Hooks) OnStop(fns ...Call) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.onStopFns = append(h.onStopFns, fns...)
}

func (h *Hooks) OnMethod(method iface.ITcpSessionMethod) {
	if method == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	h.onStartFns = append(h.onStartFns, method.Start)
	h.onRecvFns = append(h.onRecvFns, method.Recv)
	h.onStopFns = append(h.onStopFns, method.Stop)
}

func (h *Hooks) OnHooks(hooks *Hooks) {
	if hooks == nil {
		return
	}
	snap := hooks.snapshot()
	h.mu.Lock()
	h.onStartFns = append(h.onStartFns, snap.onStartFns...)
	h.onRecvFns = append(h.onRecvFns, snap.onRecvFns...)
	h.onStopFns = append(h.onStopFns, snap.onStopFns...)
	h.mu.Unlock()
}

func (h *Hooks) snapshot() *Hooks {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return &Hooks{
		onStartFns: append([]Call(nil), h.onStartFns...),
		onRecvFns:  append([]Recv(nil), h.onRecvFns...),
		onStopFns:  append([]Call(nil), h.onStopFns...),
	}
}

func (h *Hooks) ExecuteStart(ss iface.ITcpSession) {
	for _, v := range h.snapshot().onStartFns {
		v(ss)
	}
}

func (h *Hooks) ExecuteRecv(ss iface.ITcpSession, data []byte) {
	for _, v := range h.snapshot().onRecvFns {
		v(ss, data)
	}
}

func (h *Hooks) ExecuteStop(ss iface.ITcpSession) {
	for _, v := range h.snapshot().onStopFns {
		v(ss)
	}
}
