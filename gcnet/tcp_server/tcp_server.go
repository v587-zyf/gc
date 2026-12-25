package tcp_server

import (
	"context"
	"github.com/v587-zyf/gc/gcnet/tcp_session"
	"github.com/v587-zyf/gc/gcnet/tcp_session_mgr"
	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
	"github.com/v587-zyf/gc/utils"
	"net"
	"sync"
)

type TcpServer struct {
	options *TcpOption

	ctx    context.Context
	cancel context.CancelFunc

	listener net.Listener

	wg sync.WaitGroup
}

func NewTcpServer() *TcpServer {
	s := &TcpServer{
		options: NewTcpOption(),
	}

	return s
}

func (s *TcpServer) Init(ctx context.Context, option ...Option) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.ctx, s.cancel = context.WithCancel(ctx)

	for _, opt := range option {
		opt(s.options)
	}

	s.listener, err = net.Listen("tcp", s.options.listenAddr)
	if err != nil {
		log.Error("net listen err", zap.Error(err))
		return
	}

	return nil
}

func (s *TcpServer) Start() {
	if s.listener == nil {
		log.Error("tcp_server listener not initialized")
		return
	}
	utils.GoSafe("tcp_server session mgr", func() {
		tcp_session_mgr.GetSessionMgr().Start()
	})

	s.wg.Add(1)

	utils.GoSafe("tcp_server start listen", func() {
		defer s.wg.Done()

	LOOP:
		for {
			c, err := s.listener.Accept()
			if err != nil {
				//log.Error("tcp listen err", zap.Error(err))
				break LOOP
			}
			ss := tcp_session.NewSession(s.ctx, c)
			ss.Hooks().OnMethod(s.options.method)
			tcp_session_mgr.GetSessionMgr().RegisterCh <- ss
			ss.Start()
		}
	})

	s.Wait()
}

func (s *TcpServer) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.listener != nil {
		_ = s.listener.Close()
	}
}

func (s *TcpServer) Wait() {
	s.wg.Wait()
}
