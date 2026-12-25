package log

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func testLogDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		dir = filepath.ToSlash(dir)
	}
	return dir
}

func TestLoggerWritesToFile(t *testing.T) {
	dir := testLogDir(t)
	l := NewLogger()
	if err := l.Init(context.Background(),
		WithInfoPath(dir),
		WithErrPath(dir),
		WithIsStdout(false),
	); err != nil {
		t.Fatalf("init: %v", err)
	}
	defer l.Close()

	l.Info("hello info")
	l.Error("hello error")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var infoFile, errFile string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "info-") {
			infoFile = filepath.Join(dir, e.Name())
		}
		if strings.HasPrefix(e.Name(), "error-") {
			errFile = filepath.Join(dir, e.Name())
		}
	}
	if infoFile == "" || errFile == "" {
		t.Fatalf("expected info and error log files, got %v", entries)
	}

	infoBody, _ := os.ReadFile(infoFile)
	errBody, _ := os.ReadFile(errFile)
	if !strings.Contains(string(infoBody), "hello info") {
		t.Fatalf("info file missing message: %s", infoBody)
	}
	if !strings.Contains(string(errBody), "hello error") {
		t.Fatalf("error file missing message: %s", errBody)
	}
	if strings.Contains(string(errBody), "hello info") {
		t.Fatalf("error file should not contain info message: %s", errBody)
	}
}

func TestLoggerCloseIdempotentAndSafeAfterClose(t *testing.T) {
	dir := testLogDir(t)
	l := NewLogger()
	if err := l.Init(context.Background(), WithInfoPath(dir), WithErrPath(dir), WithIsStdout(false)); err != nil {
		t.Fatalf("init: %v", err)
	}
	l.Close()
	l.Close()
	l.Info("after close")
	l.Error("after close")
}

func TestLoggerRotateKeepsWriting(t *testing.T) {
	dir := testLogDir(t)
	l := NewLogger()
	if err := l.Init(context.Background(), WithInfoPath(dir), WithErrPath(dir), WithIsStdout(false)); err != nil {
		t.Fatalf("init: %v", err)
	}
	defer l.Close()

	l.rotateLog()
	l.Info("after rotate")
	l.Error("err after rotate")

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		body, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		if strings.Contains(string(body), "after rotate") {
			return
		}
	}
	t.Fatal("rotated log file did not receive new entries")
}

func TestLoggerWithReturnsDerivedLogger(t *testing.T) {
	dir := testLogDir(t)
	l := NewLogger()
	if err := l.Init(context.Background(), WithInfoPath(dir), WithErrPath(dir), WithIsStdout(false)); err != nil {
		t.Fatalf("init: %v", err)
	}
	defer l.Close()

	child := l.With(zap.String("uid", "42"))
	if child == nil {
		t.Fatal("With returned nil")
	}
	child.Info("from child")

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		body, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		if strings.Contains(string(body), "from child") && strings.Contains(string(body), "42") {
			return
		}
	}
	t.Fatal("derived logger did not emit fields")
}

func TestPackageFuncsSafeWithoutInit(t *testing.T) {
	old := defLog
	defLog = nil
	defer func() { defLog = old }()

	Info("x")
	Debug("x")
	Warn("x")
	Error("x")
	if got := With(zap.String("a", "b")); got != nil {
		t.Fatal("With without default logger should return nil")
	}
}

func TestEncodeLevelUnknownLevelNoConcurrentMapWrite(t *testing.T) {
	enc := zapcore.NewJSONEncoder(DefaultConsoleEncoderConfig)
	var wg sync.WaitGroup
	wg.Add(4)
	for i := 0; i < 4; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_, _ = enc.EncodeEntry(zapcore.Entry{Level: zapcore.Level(10), Message: "x"}, nil)
			}
		}()
	}
	wg.Wait()
}

func TestDefaultLoggerInitAndClose(t *testing.T) {
	dir := testLogDir(t)
	if err := Init(context.Background(), WithInfoPath(dir), WithErrPath(dir), WithIsStdout(false)); err != nil {
		t.Fatalf("init: %v", err)
	}
	if GetDefaultLogger() == nil {
		t.Fatal("default logger not set")
	}
	Info("default info")
	Error("default error")
	time.Sleep(10 * time.Millisecond)
	Close()
	if GetDefaultLogger() != nil {
		t.Fatal("default logger should be nil after Close")
	}
}
