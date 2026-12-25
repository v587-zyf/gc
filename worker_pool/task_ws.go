package worker_pool

import (
	"github.com/v587-zyf/gc/gcnet/ws_session"
	"github.com/v587-zyf/gc/iface"
)

func (p *WorkerPool) AssignWsTask(fn ws_session.Recv, ss iface.IWsSession, data any) error {
	return p.Assign(&WsTask{
		Func:    fn,
		Session: ss,
		Data:    data,
		pool:    p,
	})
}

type WsTask struct {
	Func    ws_session.Recv
	Session iface.IWsSession
	Data    any

	pool *WorkerPool
}

func (t *WsTask) Do() {
	if t.Func == nil {
		if t.pool != nil && t.pool.options.errHandler != nil {
			t.pool.options.errHandler(t.Data)
		} else if defaultWorkPoll != nil && defaultWorkPoll != t.pool && defaultWorkPoll.options.errHandler != nil {
			defaultWorkPoll.options.errHandler(t.Data)
		}
		return
	}
	t.Func(t.Session, t.Data)
}
