package worker_pool

import (
	"errors"
	"time"

	"github.com/v587-zyf/gc/gcnet/ws_session"
	"github.com/v587-zyf/gc/iface"
)

type DelaySendTask struct {
	Delay   time.Duration
	Func    ws_session.Recv
	Session iface.IWsSession
	Data    any
}

func (t *DelaySendTask) Do() {
	timer := time.NewTimer(t.Delay)
	defer timer.Stop()
	<-timer.C
	if t.Func != nil {
		t.Func(t.Session, t.Data)
	}
}

// AssignDelaySendTask 延迟后将任务重新投递到 worker 池，不占用 worker 槽位。
func (p *WorkerPool) AssignDelaySendTask(delay time.Duration, fn ws_session.Recv, ss iface.IWsSession, data any) error {
	if p.contextOrBackground().Err() != nil {
		return errors.New("work_pool stopped")
	}
	time.AfterFunc(delay, func() {
		_ = p.Assign(&WsTask{Func: fn, Session: ss, Data: data, pool: p})
	})
	return nil
}
