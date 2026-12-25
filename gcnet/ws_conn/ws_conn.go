package ws_conn

import (
	"context"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/v587-zyf/gc/buffer_pool"
	"github.com/v587-zyf/gc/enums"
	"github.com/v587-zyf/gc/errcode"
	"github.com/v587-zyf/gc/gcnet/ws_session_mgr"
	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type Conn struct {
	id   atomic.Uint64
	conn iface.IConn

	ctx    context.Context
	cancel context.CancelFunc

	hooks *Hooks
	cache sync.Map

	outChan   chan []byte
	closed    atomic.Bool
	closeOnce sync.Once

	heartbeatTime atomic.Int64
}

func NewConn(ctx context.Context, conn iface.IConn) *Conn {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &Conn{
		ctx:    ctx,
		cancel: cancel,

		outChan: make(chan []byte, 1024),

		hooks: NewHooks(),
	}
	s.conn = conn
	s.heartbeatTime.Store(time.Now().UnixNano())

	return s
}

func (s *Conn) Start() {
	s.hooks.ExecuteStart(s)

	utils.GoSafe("ws_conn read pump", func() {
		s.readPump()
	})
	utils.GoSafe("ws_conn io pump", func() {
		s.IOPump()
	})
}

func (s *Conn) Hooks() *Hooks {
	return s.hooks
}

func (s *Conn) Set(key string, value any) {
	s.cache.Store(key, value)
}
func (s *Conn) Get(key string) (any, bool) {
	return s.cache.Load(key)
}
func (s *Conn) Remove(key string) {
	s.cache.Delete(key)
}

func (s *Conn) GetID() uint64 {
	return s.id.Load()
}
func (s *Conn) SetID(id uint64) {
	if id <= 0 {
		id = 0
	}
	s.id.Store(id)
}

func (s *Conn) Close() error {
	s.closeOnce.Do(func() {
		s.closed.Store(true)

		s.hooks.ExecuteStop(s)

		s.cancel()
		if s.conn != nil {
			_ = s.conn.Close()
		}

		select {
		case ws_session_mgr.GetSessionMgr().UnRegisterCh <- s:
		default:
		}
	})

	return nil
}

func (s *Conn) GetConn() iface.IConn {
	return s.conn
}

func (s *Conn) GetCtx() context.Context {
	return s.ctx
}

func (s *Conn) Login() {
	select {
	case ws_session_mgr.GetSessionMgr().LoginCh <- s:
	default:
		log.Warn("ws_conn login channel full", zap.Uint64("id", s.GetID()))
	}
}

func (s *Conn) DoSomething(fn func(args ...any) bool) bool {
	return fn()
}
func (s *Conn) CheckSomething(fn func(args ...any) bool) bool {
	return fn()
}
func (s *Conn) Heartbeat() {
	s.heartbeatTime.Store(time.Now().UnixNano())
}

func (s *Conn) IsHeartbeatTimeout(now time.Time) bool {
	last := time.Unix(0, s.heartbeatTime.Load())
	return now.After(last.Add(enums.HEARTBEAT_TIMEOUT))
}

func (s *Conn) SendMsg(fn func(args ...any) ([]byte, error), args ...any) error {
	if s.closed.Load() {
		return nil
	}
	if fn == nil {
		return errcode.ERR_PARAM
	}
	sendBytes, err := fn(args...)
	if err != nil {
		return err
	}

	for i := 0; i < 3; i++ {
		if s.closed.Load() {
			return nil
		}
		select {
		case s.outChan <- sendBytes:
			return nil
		default:
			backoff := time.Duration(100) * time.Millisecond * time.Duration(2^i)
			time.Sleep(backoff)
		}
	}

	return errcode.ERR_NET_SEND_TIMEOUT
}

func (s *Conn) readPump() {
LOOP:
	for {
		_, message, err := s.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseNoStatusReceived,
				websocket.CloseAbnormalClosure) {
				//log.Info("ws_server read err", zap.Error(err))
			}
			break LOOP
		}
		if len(message) > enums.MAX_MSG_SIZE {
			log.Warn("消息超过最大长度，忽略", zap.Int("length", len(message)))
			continue
		}

		if len(message) > 0 {
			buf := buffer_pool.GetBuffer()
			if buf == nil {
				dataCopy := make([]byte, len(message))
				copy(dataCopy, message)
				s.hooks.ExecuteRecv(s, dataCopy)
				continue
			}

			buf.Data = ensureCapacity(buf.Data, len(message))
			copy(buf.Data, message)

			s.hooks.ExecuteRecv(s, buf.Data)
			buffer_pool.Put(buf)
		}
	}

	s.cancel()
}

func ensureCapacity(slice []byte, size int) []byte {
	if cap(slice) >= size {
		return slice[:size]
	}
	newSlice := make([]byte, size)
	if len(slice) < size {
		copy(newSlice, slice)
	}
	return newSlice
}

func (s *Conn) IOPump() {
	defer func() {
		if r := recover(); r != nil {
			log.Error("ws_conn io pump panic", zap.Uint64("id", s.GetID()), zap.Any("panic", r))
		}
		s.Close()
	}()

LOOP:
	for {
		select {
		case data := <-s.outChan:
			if s.conn == nil {
				break LOOP
			}
			var err error
			for i := 0; i < 3; i++ {
				if err = s.conn.WriteMessage(websocket.BinaryMessage, data); err == nil {
					break
				}
				time.Sleep(calculateBackoff(i))
			}
			if err != nil {
				break LOOP
			}
		case <-s.ctx.Done():
			for len(s.outChan) > 0 {
				select {
				case data := <-s.outChan:
					if s.conn == nil {
						break LOOP
					}
					if err := s.conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
						break LOOP
					}
				case <-time.After(time.Second):
					log.Warn("timeout waiting for messages to send")
					break LOOP
				}
			}
			break LOOP
		}
	}

	s.Close()
}

func calculateBackoff(attempt int) time.Duration {
	return time.Duration(100) * time.Millisecond * time.Duration(math.Min(math.Pow(2, float64(attempt)), float64(time.Second/time.Millisecond)))
}
