package event

import (
	"reflect"

	"github.com/v587-zyf/gc/errcode"
)

type ListenerFn func(...any)

const (
	MAX_LISTENER_CNT = 100
)

func NewEventEmitter(maxListeners int) *EventEmitter {
	if maxListeners <= 0 {
		maxListeners = MAX_LISTENER_CNT
	}
	return &EventEmitter{
		events: make(map[string][]*listenerEntry),
		max:    maxListeners,
	}
}

func NewPool() *Pool {
	return &Pool{}
}

// GenListener 将任意函数适配为 ListenerFn，调用时校验参数个数与类型。
func GenListener(fn interface{}) (ListenerFn, error) {
	refValue := reflect.ValueOf(fn)
	if !refValue.IsValid() || refValue.Kind() != reflect.Func || refValue.IsNil() {
		return nil, errcode.ERR_EVENT_PARAM_INVALID
	}

	fnType := refValue.Type()
	isVariadic := fnType.IsVariadic()
	fixedArgs := fnType.NumIn()
	if isVariadic {
		fixedArgs--
	}

	lfn := func(params ...interface{}) {
		if isVariadic {
			if len(params) < fixedArgs {
				return
			}
		} else if len(params) != fnType.NumIn() {
			return
		}

		paramRefs := make([]reflect.Value, len(params))
		for k, v := range params {
			var expected reflect.Type
			if isVariadic && k >= fixedArgs {
				expected = fnType.In(fnType.NumIn() - 1).Elem()
			} else {
				expected = fnType.In(k)
			}
			if v == nil {
				paramRefs[k] = reflect.Zero(expected)
				continue
			}
			rv := reflect.ValueOf(v)
			if !rv.Type().AssignableTo(expected) {
				if rv.Type().ConvertibleTo(expected) {
					rv = rv.Convert(expected)
				} else {
					return
				}
			}
			paramRefs[k] = rv
		}

		refValue.Call(paramRefs)
	}

	return lfn, nil
}
