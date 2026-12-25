package log

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	mu      sync.RWMutex
	options *Option

	fields     []zap.Field
	infoLogger *zap.Logger
	errLogger  *zap.Logger
	hooks      []*lumberjack.Logger

	ctx    context.Context
	cancel context.CancelFunc
	closed bool
}

func NewLogger() *Logger {
	return &Logger{
		options: NewOption(),
		fields:  make([]zap.Field, 0),
	}
}

func (l *Logger) Init(ctx context.Context, opts ...OptionFn) (err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.closed {
		return fmt.Errorf("log: logger already closed")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	l.ctx, l.cancel = context.WithCancel(ctx)
	if len(opts) > 0 {
		for _, opt := range opts {
			if opt != nil {
				opt(l.options)
			}
		}
	}
	l.fields = make([]zap.Field, 0, 2)
	if l.options.serName != "" {
		l.fields = append(l.fields, zap.String("serName", l.options.serName))
	}
	if l.options.serID != 0 {
		l.fields = append(l.fields, zap.Int64("serID", l.options.serID))
	}

	l.initInfoLocked()

	go l.startLogCleaner()
	go l.startDailyLogRotate()

	return nil
}

func (l *Logger) initInfoLocked() {
	now := time.Now()
	fileEncoder := zapcore.NewJSONEncoder(DefaultFileEncoderConfig)

	infoHook := &lumberjack.Logger{
		Filename:   fmt.Sprintf(DefaultInfoFileName, l.options.infoPath, now.Year(), now.Month(), now.Day()),
		MaxSize:    l.options.infoMaxSize,
		MaxBackups: DefaultMaxBackups,
		MaxAge:     l.options.infoMaxAge,
		Compress:   true,
	}
	errHook := &lumberjack.Logger{
		Filename:   fmt.Sprintf(DefaultErrorFileName, l.options.errPath, now.Year(), now.Month(), now.Day()),
		MaxSize:    l.options.errMaxSize,
		MaxBackups: DefaultMaxBackups,
		MaxAge:     l.options.errMaxAge,
		Compress:   true,
	}

	infoFileCore := zapcore.NewCore(fileEncoder, zapcore.AddSync(infoHook), l.options.level)
	errFileCore := zapcore.NewCore(fileEncoder, zapcore.AddSync(errHook), l.options.level)

	infoCores := []zapcore.Core{infoFileCore}
	errCores := []zapcore.Core{errFileCore, infoFileCore}
	if l.options.isStdout {
		consoleEncoder := zapcore.NewConsoleEncoder(DefaultConsoleEncoderConfig)
		consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), l.options.level)
		infoCores = append(infoCores, consoleCore)
		errCores = append(errCores, consoleCore)
	}

	zapOpts := []zap.Option{
		zap.AddCaller(),
		zap.AddCallerSkip(l.options.skipCaller),
		zap.Fields(l.fields...),
	}
	if l.options.isStackTrace {
		zapOpts = append(zapOpts, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	oldHooks := l.hooks
	l.hooks = []*lumberjack.Logger{infoHook, errHook}
	l.infoLogger = zap.New(zapcore.NewTee(infoCores...), zapOpts...)
	l.errLogger = zap.New(zapcore.NewTee(errCores...), zapOpts...)

	// 轮转后关闭旧的文件句柄。
	for _, h := range oldHooks {
		_ = h.Close()
	}
}

// Close 停止后台协程并关闭日志文件句柄，可重复调用。
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closeLocked()
}

func (l *Logger) closeLocked() {
	if l.closed {
		return
	}
	l.closed = true
	if l.cancel != nil {
		l.cancel()
	}
	if l.infoLogger != nil {
		_ = l.infoLogger.Sync()
	}
	if l.errLogger != nil {
		_ = l.errLogger.Sync()
	}
	for _, h := range l.hooks {
		_ = h.Close()
	}
	l.hooks = nil
	l.infoLogger = nil
	l.errLogger = nil
}

func (l *Logger) startLogCleaner() {
	l.cleanOldLogs()

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.cleanOldLogs()
		case <-l.ctx.Done():
			return
		}
	}
}

func (l *Logger) cleanOldLogs() {
	logDir := l.options.infoPath
	maxAge := l.options.infoMaxAge

	if maxAge <= 0 {
		return
	}

	err := filepath.Walk(logDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		if strings.HasSuffix(info.Name(), ".log") || strings.HasSuffix(info.Name(), ".gz") {
			if time.Since(info.ModTime()) > time.Duration(maxAge)*24*time.Hour {
				if removeErr := os.Remove(path); removeErr != nil {
					l.Error("failed to remove old log file", zap.String("file", path), zap.Error(removeErr))
					return nil
				}
				l.Info("old log file removed", zap.String("file", path))
			}
		}
		return nil
	})

	if err != nil {
		l.Error("failed to clean old logs", zap.Error(err))
	}
}

func (l *Logger) startDailyLogRotate() {
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			l.Error("startDailyLogRotate panic",
				zap.Any("panic", r),
				zap.String("stack", string(buf[:n])),
			)
		}
	}()

	for {
		now := time.Now()
		nextDay := now.AddDate(0, 0, 1)
		nextMidnight := time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), 0, 0, 0, 0, nextDay.Location())

		timer := time.NewTimer(nextMidnight.Sub(now))
		select {
		case <-timer.C:
			l.rotateLog()
		case <-l.ctx.Done():
			timer.Stop()
			return
		}
	}
}

func (l *Logger) rotateLog() {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return
	}

	now := time.Now()
	if l.infoLogger != nil {
		_ = l.infoLogger.Sync()
	}
	if l.errLogger != nil {
		_ = l.errLogger.Sync()
	}
	l.initInfoLocked()
	lg := l.infoLogger
	l.mu.Unlock()

	if lg != nil {
		lg.Info("log file rotated to new day",
			zap.String("new_file", fmt.Sprintf(DefaultInfoFileName, l.options.infoPath, now.Year(), now.Month(), now.Day())))
	}
}

func (l *Logger) info() *zap.Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.infoLogger
}

func (l *Logger) err() *zap.Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.errLogger
}

func (l *Logger) Info(msg string, fields ...zap.Field) {
	if lg := l.info(); lg != nil {
		lg.Info(msg, fields...)
	}
}

func (l *Logger) Debug(msg string, fields ...zap.Field) {
	if lg := l.info(); lg != nil {
		lg.Debug(msg, fields...)
	}
}

func (l *Logger) Warn(msg string, fields ...zap.Field) {
	if lg := l.info(); lg != nil {
		lg.Warn(msg, fields...)
	}
}

func (l *Logger) Error(msg string, fields ...zap.Field) {
	if lg := l.err(); lg != nil {
		lg.Error(msg, fields...)
	}
}

// With 返回带附加字段的新 Logger，不修改原 Logger。
func (l *Logger) With(fields ...zap.Field) *Logger {
	l.mu.RLock()
	defer l.mu.RUnlock()

	nl := &Logger{
		options: l.options,
		fields:  append(append([]zap.Field{}, l.fields...), fields...),
		ctx:     l.ctx,
		closed:  l.closed,
	}
	if l.infoLogger != nil {
		nl.infoLogger = l.infoLogger.With(fields...)
	}
	if l.errLogger != nil {
		nl.errLogger = l.errLogger.With(fields...)
	}
	return nl
}
