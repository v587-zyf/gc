package worker_pool

import (
	"github.com/v587-zyf/gc/gcnet/tcp_session"
	"github.com/v587-zyf/gc/iface"
)

func (p *WorkerPool) AssignTcpTask(fn tcp_session.Recv, ss iface.ITcpSession, data any) error {
	return p.Assign(&TcpTask{
		Func:    fn,
		Session: ss,
		Data:    data,
		pool:    p,
	})
}

type TcpTask struct {
	Func    tcp_session.Recv
	Session iface.ITcpSession
	Data    any

	pool *WorkerPool
}

func (t *TcpTask) Do() {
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
