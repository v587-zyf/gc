package ws_server

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
	"github.com/PaulSonOfLars/gotgbot/v2"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/v587-zyf/gc/gcnet/ws_session"
	"github.com/v587-zyf/gc/gcnet/ws_session_mgr"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/telegram/go_tg_bot"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
	"io"
	"net/http"
)

type WsServer struct {
	options *WsOption

	ctx    context.Context
	cancel context.CancelFunc

	upGrader *websocket.Upgrader

	mu     sync.Mutex
	server *http.Server
}

func NewWsServer() *WsServer {
	s := &WsServer{
		options: NewWsOption(),
	}

	return s
}

func (s *WsServer) Init(ctx context.Context, option ...Option) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.ctx, s.cancel = context.WithCancel(ctx)

	for _, opt := range option {
		opt(s.options)
	}

	s.upGrader = &websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	return nil
}

func (s *WsServer) Start() {
	utils.GoSafe("ws_server start loop", func() {
		ws_session_mgr.GetSessionMgr().Start()
	})

	var err error

	if s.options.handler == nil {
		r := mux.NewRouter()
		r.HandleFunc("/api/test", s.test).Methods("GET")
		r.HandleFunc("/api/webHook", s.webHook).Methods("POST")
		r.HandleFunc("/ws", s.wsHandle).Methods("GET")
		s.options.handler = r
	}
	if len(s.options.handlerFuncs) > 0 {
		if router, ok := s.options.handler.(*mux.Router); ok {
			for _, v := range s.options.handlerFuncs {
				router.HandleFunc(v.path, v.fn).Methods(v.methods)
			}
		} else {
			log.Error("ws_server handlerFuncs requires default mux router")
		}
	}

	srv := &http.Server{Addr: s.options.addr, Handler: s.options.handler}
	s.mu.Lock()
	s.server = srv
	s.mu.Unlock()

	if s.options.https {
		err = srv.ListenAndServeTLS(s.options.pem, s.options.key)
	} else {
		err = srv.ListenAndServe()
	}
	if err != nil && err != http.ErrServerClosed {
		log.Error("ws_server listen err", zap.Error(err))
	}
}

func (s *WsServer) wsHandle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	wsConn, err := s.upGrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error("webSocket upgrade err:", zap.Error(err))
		return
	}

	ss := ws_session.NewSession(s.ctx, wsConn)
	ss.Hooks().OnMethod(s.options.method)
	if ip, err := utils.GetHttpIP(r); err == nil {
		ss.Set("ip", ip)
	} else {
		fmt.Println("get ip err:", err)
	}
	ws_session_mgr.GetSessionMgr().RegisterCh <- ss
	ss.Start()
}

func (s *WsServer) webHook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var update gotgbot.Update
	if err = json.Unmarshal(body, &update); err != nil {
		http.Error(w, "Error parsing JSON", http.StatusBadRequest)
		return
	}

	if err = go_tg_bot.ProcessUpdate(&update); err != nil {
		log.Error("tg bot process update err:", zap.Error(err))
		http.Error(w, "Error process update", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *WsServer) test(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// Stop 优雅关闭 HTTP 服务。
func (s *WsServer) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Lock()
	srv := s.server
	s.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}
