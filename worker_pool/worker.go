package worker_pool

import (
	"runtime"
	"time"

	"github.com/v587-zyf/gc/iface"
)

type worker struct {
	task        chan iface.ITask
	lastUseTime time.Time
}

func (w *worker) exec(p *WorkerPool, task iface.ITask) {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			p.handleErr("worker task panic", r, buf[:n])
		}
	}()
	task.Do()
}

func (w *worker) run(p *WorkerPool) {
	for {
		data, ok := <-w.task
		if !ok || data == nil {
			return
		}
		w.exec(p, data)

		if !p.release(w) {
			return
		}
	}
}
