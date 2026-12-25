package utils

import (
	"reflect"
	"runtime"
	"strings"
)

func GetFunctionName(i interface{}) string {
	if i == nil {
		return ""
	}
	v := reflect.ValueOf(i)
	if v.Kind() != reflect.Func || v.IsNil() {
		return ""
	}
	fn := runtime.FuncForPC(v.Pointer())
	if fn == nil {
		return ""
	}
	return fn.Name()
}

func GetFunNameByCaller(l int) (string, int) {
	pc, _, line, _ := runtime.Caller(l)
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return "", line
	}
	name := fn.Name()
	split := strings.Split(name, ".")
	return split[len(split)-1], line
}
