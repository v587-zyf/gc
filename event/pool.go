package event

import "sync"

type Pool struct {
	sync.Map
}

// Get 获取 userID 对应的 EventEmitter；第二个返回值表示该 Emitter 是否为本轮新建。
func (p *Pool) Get(userID int32) (*EventEmitter, bool) {
	v, ok := p.Load(userID)
	if ok {
		return v.(*EventEmitter), false
	}

	v, loaded := p.LoadOrStore(userID, NewEventEmitter(MAX_LISTENER_CNT))
	return v.(*EventEmitter), !loaded
}

// Remove 删除 userID 对应的 EventEmitter。
func (p *Pool) Remove(userID int32) {
	p.Delete(userID)
}
