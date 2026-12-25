package event

import (
	"reflect"
	"runtime/debug"
	"sync"
	"unsafe"

	"github.com/v587-zyf/gc/errcode"
	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

type listenerEntry struct {
	id     uint64
	origin ListenerFn // 注册时传入的原始函数，用于 Off 匹配
	fn     ListenerFn // 实际调用的函数（Once 为包装后的函数）
}

type EventEmitter struct {
	events map[string][]*listenerEntry

	mu     sync.RWMutex
	nextID uint64

	max int
}

func funcvalPtr(fn ListenerFn) uintptr {
	return *(*uintptr)(unsafe.Pointer(&fn))
}

func (e *EventEmitter) On(eventName string, fns ...ListenerFn) error {
	if len(fns) == 0 {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.events == nil {
		e.events = make(map[string][]*listenerEntry)
	}
	v := e.events[eventName]
	if len(v)+len(fns) > e.max {
		return errcode.ERR_EVENT_LISTENER_LIMIT
	}

	for _, fn := range fns {
		if fn == nil {
			continue
		}
		e.nextID++
		v = append(v, &listenerEntry{id: e.nextID, origin: fn, fn: fn})
	}
	e.events[eventName] = v
	return nil
}

func (e *EventEmitter) Off(eventName string, fn ListenerFn) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	return e.offLocked(eventName, fn)
}

func (e *EventEmitter) offLocked(eventName string, fn ListenerFn) error {
	if fn == nil {
		return errcode.ERR_EVENT_LISTENER_NOT_FIND
	}
	entries, ok := e.events[eventName]
	if !ok || len(entries) == 0 {
		return errcode.ERR_EVENT_LISTENER_EMPTY
	}

	idx := -1
	for k, entry := range entries {
		if funcvalPtr(entry.origin) == funcvalPtr(fn) {
			idx = k
			break
		}
	}
	if idx < 0 {
		// 退化到代码指针匹配，仅在唯一匹配时删除，避免误删同代码指针的闭包。
		codePtr := reflect.ValueOf(fn).Pointer()
		matches := 0
		for k, entry := range entries {
			if reflect.ValueOf(entry.origin).Pointer() == codePtr {
				idx = k
				matches++
			}
		}
		if matches != 1 {
			idx = -1
		}
	}
	if idx < 0 {
		return errcode.ERR_EVENT_LISTENER_NOT_FIND
	}
	entries = append(entries[:idx], entries[idx+1:]...)
	if len(entries) == 0 {
		delete(e.events, eventName)
	} else {
		e.events[eventName] = entries
	}
	return nil
}

func (e *EventEmitter) offByID(eventName string, id uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()

	entries, ok := e.events[eventName]
	if !ok {
		return
	}
	for k, entry := range entries {
		if entry.id == id {
			entries = append(entries[:k], entries[k+1:]...)
			if len(entries) == 0 {
				delete(e.events, eventName)
			} else {
				e.events[eventName] = entries
			}
			return
		}
	}
}

func (e *EventEmitter) Once(eventName string, fns ...ListenerFn) error {
	if len(fns) == 0 {
		return nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.events == nil {
		e.events = make(map[string][]*listenerEntry)
	}
	v := e.events[eventName]
	valid := 0
	for _, fn := range fns {
		if fn != nil {
			valid++
		}
	}
	if len(v)+valid > e.max {
		return errcode.ERR_EVENT_LISTENER_LIMIT
	}

	for _, fn := range fns {
		if fn == nil {
			continue
		}
		e.nextID++
		entry := &listenerEntry{id: e.nextID, origin: fn}
		var once sync.Once
		id := entry.id
		entry.fn = func(params ...interface{}) {
			once.Do(func() {
				fn(params...)
				e.offByID(eventName, id)
			})
		}
		v = append(v, entry)
	}
	e.events[eventName] = v
	return nil
}

func (e *EventEmitter) Emit(eventName string, params ...interface{}) error {
	e.mu.RLock()
	entries, ok := e.events[eventName]
	if !ok || len(entries) == 0 {
		e.mu.RUnlock()
		return errcode.ERR_EVENT_LISTENER_EMPTY
	}
	listeners := make([]ListenerFn, len(entries))
	for i, entry := range entries {
		listeners[i] = entry.fn
	}
	e.mu.RUnlock()

	for _, fn := range listeners {
		e.callListener(eventName, fn, params...)
	}
	return nil
}

func (e *EventEmitter) callListener(eventName string, fn ListenerFn, params ...interface{}) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("event listener panic",
				zap.String("event", eventName),
				zap.Any("r", r),
				zap.String("stack", string(debug.Stack())),
			)
		}
	}()
	fn(params...)
}
