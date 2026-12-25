package middleware

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/v587-zyf/gc/errcode"
	"github.com/v587-zyf/gc/gcnet/http_server"
)

func TestErrHandler(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no free port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	s := http_server.NewHttpServer()
	if err = s.Init(context.Background(), http_server.WithListenAddr(addr)); err != nil {
		t.Fatalf("Init: %v", err)
	}
	s.Use(NewErrHandler())
	s.GetOrigin("/errcode", func(c *http_server.Ctx) error {
		return errcode.ERR_SERVER_INTERNAL
	})
	s.Start()
	defer s.Stop()

	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, reqErr := http.Get("http://" + addr + "/errcode")
		if reqErr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status=%d", resp.StatusCode)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("request failed: %v", reqErr)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
