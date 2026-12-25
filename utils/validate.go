package utils

import (
	"reflect"
	"strings"
)

// ValidateColumn 校验结构体中指定字段（按 validate tag 匹配）是否存在零值；
// 需要传入结构体指针，非指针或 nil 返回 false。
func ValidateColumn(src any, fields []string) (res bool) {
	if len(fields) < 1 || src == nil {
		return false
	}

	rv := reflect.ValueOf(src)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return false
	}

	fieldMap := make(map[string]struct{})
	for _, v := range fields {
		fieldMap[strings.ToLower(v)] = struct{}{}
	}

	structValue := rv.Elem()
	structType := structValue.Type()
	if structType.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < structType.NumField(); i++ {
		n := strings.ToLower(structType.Field(i).Tag.Get("validate"))
		if _, ok := fieldMap[n]; !ok {
			continue
		}
		if structValue.Field(i).IsZero() {
			return true
		}
	}
	return false
}
