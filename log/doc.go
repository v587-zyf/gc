package log

import (
	"context"
	"fmt"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	defMu  sync.RWMutex
	defLog *Logger
)

func GetDefaultLogger() *Logger {
	defMu.RLock()
	defer defMu.RUnlock()
	return defLog
}

func Init(ctx context.Context, opts ...OptionFn) (err error) {
	l := NewLogger()
	if err = l.Init(ctx, opts...); err != nil {
		return err
	}
	defMu.Lock()
	old := defLog
	defLog = l
	defMu.Unlock()
	if old != nil {
		old.Close()
	}
	return nil
}

// Close 关闭默认日志器。
func Close() {
	defMu.Lock()
	old := defLog
	defLog = nil
	defMu.Unlock()
	if old != nil {
		old.Close()
	}
}

func Info(msg string, fields ...zapcore.Field) {
	if l := GetDefaultLogger(); l != nil {
		l.Info(msg, fields...)
	}
}

func Debug(msg string, fields ...zapcore.Field) {
	if l := GetDefaultLogger(); l != nil {
		l.Debug(msg, fields...)
	}
}

func Warn(msg string, fields ...zapcore.Field) {
	if l := GetDefaultLogger(); l != nil {
		l.Warn(msg, fields...)
	}
}

func Error(msg string, fields ...zapcore.Field) {
	if l := GetDefaultLogger(); l != nil {
		l.Error(msg, fields...)
	} else {
		fmt.Println("log not initialized:", msg)
	}
}

// With 返回带附加字段的默认日志器副本；默认日志器未初始化时返回 nil。
func With(fields ...zap.Field) *Logger {
	if l := GetDefaultLogger(); l != nil {
		return l.With(fields...)
	}
	return nil
}
