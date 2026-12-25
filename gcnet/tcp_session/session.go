package tcp_session

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"net"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/v587-zyf/gc/buffer_pool"
	"github.com/v587-zyf/gc/enums"
	"github.com/v587-zyf/gc/errcode"
	"github.com/v587-zyf/gc/gcnet/tcp_session_mgr"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type Session struct {
	id   atomic.Uint64
	conn net.Conn

	ctx    context.Context
	cancel context.CancelFunc

	hooks *Hooks
	cache sync.Map

	outChan   chan []byte
	closed    atomic.Bool
	closeOnce sync.Once

	heartbeatTime atomic.Int64 // 最近一次心跳的 UnixNano
}

func NewSession(ctx context.Context, conn net.Conn) *Session {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	s := &Session{
		ctx:    ctx,
		cancel: cancel,

		outChan: make(chan []byte, 1024),

		hooks: NewHooks(),
	}
	s.conn = conn
	s.heartbeatTime.Store(time.Now().UnixNano())

	return s
}

func (s *Session) Start() {
	s.hooks.ExecuteStart(s)

	utils.GoSafe("tcp_session read pump", func() {
		s.readPump()
	})

	utils.GoSafe("tcp_session io pump", func() {
		s.IOPump()
	})
}

func (s *Session) Hooks() *Hooks {
	return s.hooks
}

func (s *Session) Set(key string, value any) {
	s.cache.Store(key, value)
}
func (s *Session) Get(key string) (any, bool) {
	v, ok := s.cache.Load(key)
	if !ok {
		v = nil
	}
	return v, ok
}
func (s *Session) Remove(key string) {
	s.cache.Delete(key)
}

func (s *Session) GetID() uint64 {
	return s.id.Load()
}
func (s *Session) SetID(id uint64) {
	if id <= 0 {
		id = 0
	}
	s.id.Store(id)
}

// Close 关闭会话：只执行一次，取消上下文、关闭连接并通知会话管理器。
func (s *Session) Close() error {
	s.closeOnce.Do(func() {
		s.closed.Store(true)

		s.hooks.ExecuteStop(s)

		s.cancel()
		if s.conn != nil {
			_ = s.conn.Close()
		}

		// 管理器可能尚未启动，避免 Close 永久阻塞。
		select {
		case tcp_session_mgr.GetSessionMgr().UnRegisterCh <- s:
		default:
		}
	})

	return nil
}

func (s *Session) GetConn() net.Conn {
	return s.conn
}

func (s *Session) GetCtx() context.Context {
	return s.ctx
}

func (s *Session) Login() {
	select {
	case tcp_session_mgr.GetSessionMgr().LoginCh <- s:
	default:
		log.Warn("tcp_session login channel full", zap.Uint64("sessID", s.GetID()))
	}
}

func (s *Session) DoSomething(fn func(args ...any) bool) bool {
	return fn()
}
func (s *Session) CheckSomething(fn func(args ...any) bool) bool {
	return fn()
}
func (s *Session) Heartbeat() {
	s.heartbeatTime.Store(time.Now().UnixNano())
}

func (s *Session) IsHeartbeatTimeout(now time.Time) bool {
	last := time.Unix(0, s.heartbeatTime.Load())
	return now.After(last.Add(enums.HEARTBEAT_TIMEOUT))
}

func (s *Session) SendMsg(fn func(args ...any) ([]byte, error), args ...any) error {
	if s.closed.Load() {
		return errcode.ERR_NET_SEND_TIMEOUT
	}
	if fn == nil {
		return errcode.ERR_PARAM
	}
	sendBytes, err := fn(args...)
	if err != nil {
		return err
	}
	if s.closed.Load() {
		return errcode.ERR_NET_SEND_TIMEOUT
	}

	select {
	case s.outChan <- sendBytes:
		return nil
	default:
		return errcode.ERR_NET_SEND_TIMEOUT
	}
}

func (s *Session) readPump() {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 1<<10)
			n := runtime.Stack(buf, true)
			log.Error("core dump", zap.Uint64("sessID", s.GetID()),
				zap.Any("err", r), zap.ByteString("core", buf[:n]))
		}
		s.cancel()
	}()

	buffer := make([]byte, enums.READ_BUFF_SIZE_INIT)
LOOP:
	for {
		n, err := s.conn.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break LOOP
			}
			break LOOP
		}

		data := buffer[:n]
		if len(data) > 0 {
			buf := buffer_pool.GetBuffer()
			if buf == nil {
				dataCopy := make([]byte, len(data))
				copy(dataCopy, data)
				s.hooks.ExecuteRecv(s, dataCopy)
				continue
			}

			buf.Data = ensureCapacity(buf.Data, len(data))
			copy(buf.Data, data)

			s.hooks.ExecuteRecv(s, buf.Data)
			buffer_pool.Put(buf)
		}
	}

	s.Close()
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

func (s *Session) writePump() {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 1<<10)
			n := runtime.Stack(buf, true)
			log.Error("core dump", zap.Uint64("sessID", s.GetID()),
				zap.Any("err", r), zap.ByteString("core", buf[:n]))
		}
	}()

LOOP:
	for {
		select {
		case data := <-s.outChan:
			if s.conn == nil {
				break LOOP
			}
			_ = s.conn.SetWriteDeadline(time.Now().Add(enums.CONN_WRITE_WAIT_TIME))

			_, err := s.conn.Write(data)
			if err != nil {
				var msgID uint16
				if len(data) >= 2 {
					msgID = binary.BigEndian.Uint16(data[0:2])
				}
				log.Warn("conn write err", zap.Uint64("userID", s.GetID()),
					zap.Uint16("msgID", msgID), zap.Int("len", len(data)), zap.Error(err))
				break LOOP
			}
		case <-s.ctx.Done():
			break LOOP
		}
	}

	s.Close()
}

func (s *Session) IOPump() {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 1<<10)
			n := runtime.Stack(buf, true)
			log.Error("core dump", zap.Uint64("sessID", s.GetID()),
				zap.Any("err", r), zap.ByteString("core", buf[:n]))
		}
	}()

LOOP:
	for {
		select {
		case data := <-s.outChan:
			if s.conn == nil {
				break LOOP
			}
			var writeErr error
			for i := 0; i < 3; i++ {
				if _, writeErr = s.conn.Write(data); writeErr == nil {
					break
				}
				time.Sleep(calculateBackoff(i))
			}
			if writeErr != nil {
				log.Warn("conn write err", zap.Uint64("sessID", s.GetID()), zap.Error(writeErr))
				break LOOP
			}
		case <-s.ctx.Done():
			break LOOP
		}
	}

	s.Close()
}

func calculateBackoff(attempt int) time.Duration {
	return time.Duration(100) * time.Millisecond * time.Duration(math.Min(math.Pow(2, float64(attempt)), float64(time.Second/time.Millisecond)))
}

func (s *Session) split(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	dataLen := len(data)
	if dataLen < enums.MSG_HEADER_SIZE {
		return 0, nil, nil
	}

	// body len
	n := int(binary.LittleEndian.Uint32(data[0:4]))
	if dataLen < n+enums.MSG_HEADER_SIZE {
		return 0, nil, nil
	}

	return n + enums.MSG_HEADER_SIZE, data[:n+enums.MSG_HEADER_SIZE], nil
}
