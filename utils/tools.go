package utils

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"

	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

// WaitExit 等待退出信号（仅阻塞 main 函数使用）。
func WaitExit() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer signal.Stop(c)

	fmt.Println("press ctrl+c exit app")
	select {
	case sig := <-c:
		fmt.Println(sig, "exit app")
	}
}

var bufferPool = sync.Pool{
	New: func() any {
		return make([]byte, 4096)
	},
}

// GoSafe 启动一个 goroutine 执行 fn，发生 panic 时记录日志而不使进程崩溃。
func GoSafe(fnName string, fn func()) {
	goSafe(fnName, fn, nil)
}

// GoSafeWithCallback 同 GoSafe，但 panic 时额外回调 onPanic(panicValue, stack)。
func GoSafeWithCallback(fnName string, fn func(), onPanic func(r any, stack string)) {
	goSafe(fnName, fn, onPanic)
}

func goSafe(fnName string, fn func(), onPanic func(r any, stack string)) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				buf := bufferPool.Get().([]byte)
				n := runtime.Stack(buf, false)
				stackTrace := strings.TrimSuffix(string(buf[:n]), "\n")
				bufferPool.Put(buf)
				if onPanic != nil {
					onPanic(r, stackTrace)
					return
				}
				log.Error(fmt.Sprintf("Recovered from panic in %s", fnName),
					zap.String("panic", fmt.Sprint(r)),
					zap.String("stack", stackTrace),
				)
			}
		}()

		fn()
	}()
}
