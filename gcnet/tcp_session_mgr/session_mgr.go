package tcp_session_mgr

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/v587-zyf/gc/iface"
)

var sessionMgr *SessionMgr

func init() {
	sessionMgr = NewSessionMgr()
}

type SessionMgr struct {
	allClients sync.Map // iface.ITcpSession:struct{}
	allClientN int64

	onlineClients sync.Map // uint64:iface.ITcpSession
	onlineClientN int64

	RegisterCh   chan iface.ITcpSession
	LoginCh      chan iface.ITcpSession
	UnRegisterCh chan iface.ITcpSession

	started atomic.Bool
}

func GetSessionMgr() *SessionMgr {
	return sessionMgr
}

func NewSessionMgr() *SessionMgr {
	return &SessionMgr{
		RegisterCh:   make(chan iface.ITcpSession, 512),
		LoginCh:      make(chan iface.ITcpSession, 512),
		UnRegisterCh: make(chan iface.ITcpSession, 512),
	}
}

func (s *SessionMgr) AllLength() int {
	return int(atomic.LoadInt64(&s.allClientN))
}

func (s *SessionMgr) IsConn(ss iface.ITcpSession) (ok bool) {
	if ss == nil {
		return false
	}
	_, ok = s.allClients.Load(ss)

	return
}

func (s *SessionMgr) GetAll() (allSS map[iface.ITcpSession]struct{}) {
	allSS = make(map[iface.ITcpSession]struct{})

	s.AllRange(func(ss iface.ITcpSession) (result bool) {
		allSS[ss] = struct{}{}
		return true
	})

	return
}

func (s *SessionMgr) AllRange(fn func(ss iface.ITcpSession) (result bool)) {
	if fn == nil {
		return
	}
	s.allClients.Range(func(key, value any) bool {
		ss, ok := key.(iface.ITcpSession)
		if !ok || ss == nil {
			ss, ok = value.(iface.ITcpSession)
		}
		if !ok || ss == nil {
			return true
		}
		return fn(ss)
	})
}

func (s *SessionMgr) AllAdd(ss iface.ITcpSession) {
	if ss == nil {
		return
	}
	if _, loaded := s.allClients.LoadOrStore(ss, struct{}{}); !loaded {
		atomic.AddInt64(&s.allClientN, 1)
	}
}

func (s *SessionMgr) AllDel(ss iface.ITcpSession) {
	if ss == nil {
		return
	}
	if _, loaded := s.allClients.LoadAndDelete(ss); loaded {
		atomic.AddInt64(&s.allClientN, -1)
	}
}

func (s *SessionMgr) OnlineLen() int {
	return int(atomic.LoadInt64(&s.onlineClientN))
}

func (s *SessionMgr) OnlineAdd(userID uint64, ss iface.ITcpSession) {
	if ss == nil {
		return
	}
	if _, loaded := s.onlineClients.Swap(userID, ss); !loaded {
		atomic.AddInt64(&s.onlineClientN, 1)
	}
}

func (s *SessionMgr) OnlineDel(userID uint64) {
	if _, loaded := s.onlineClients.LoadAndDelete(userID); loaded {
		atomic.AddInt64(&s.onlineClientN, -1)
	}
}

func (s *SessionMgr) OnlineGetOne(userID uint64) (ss iface.ITcpSession) {
	if v, ok := s.onlineClients.Load(userID); ok {
		if cur, ok := v.(iface.ITcpSession); ok {
			ss = cur
		}
	}

	return
}

func (s *SessionMgr) OnlineOnce(userID uint64, fn func(ss iface.ITcpSession)) {
	if fn == nil {
		return
	}
	cli := s.OnlineGetOne(userID)
	if cli == nil {
		return
	}

	fn(cli)
}

func (s *SessionMgr) OnlineRange(fn func(userID uint64, ss iface.ITcpSession)) {
	if fn == nil {
		return
	}
	s.onlineClients.Range(func(key, value any) bool {
		userID, ok := key.(uint64)
		if !ok {
			return true
		}
		ss, ok := value.(iface.ITcpSession)
		if !ok || ss == nil {
			return true
		}
		fn(userID, ss)
		return true
	})
}

func (s *SessionMgr) IsOnline(userID uint64) (ss iface.ITcpSession, ok bool) {
	if val, loaded := s.onlineClients.Load(userID); loaded {
		if cur, ok := val.(iface.ITcpSession); ok && cur != nil {
			return cur, true
		}
	}
	return
}

func (s *SessionMgr) Login(ss iface.ITcpSession) {
	if ss == nil {
		return
	}
	if s.IsConn(ss) {
		s.OnlineAdd(ss.GetID(), ss)
	}
}

func (s *SessionMgr) Disconnect(ss iface.ITcpSession) {
	if ss == nil {
		return
	}
	if id := ss.GetID(); id != 0 {
		// 仅当在线表里仍是当前会话时才移除，避免旧会话断开误删新登录会话。
		if cur := s.OnlineGetOne(id); cur == ss {
			s.OnlineDel(id)
		}
	}

	s.AllDel(ss)
}

func (s *SessionMgr) Start() {
	if !s.started.CompareAndSwap(false, true) {
		return
	}
	for {
		select {
		case ss := <-s.RegisterCh:
			s.AllAdd(ss)
		case ss := <-s.LoginCh:
			s.Login(ss)
		case ss := <-s.UnRegisterCh:
			s.Disconnect(ss)
		}
	}
}

func (s *SessionMgr) ClearTimeout() {
	currentTime := time.Now()

	allClients := s.GetAll()
	for session := range allClients {
		if session == nil {
			continue
		}
		if session.IsHeartbeatTimeout(currentTime) {
			_ = session.Close()
		}
	}
}
