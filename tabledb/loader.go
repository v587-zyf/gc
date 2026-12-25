package tabledb

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/v587-zyf/gc/iface"
)

func MapLoader(fieldName string, keyFieldName string) func(iface.ITableDb, []interface{}) error {
	return func(TableDb iface.ITableDb, objs []interface{}) error {
		if TableDb == nil {
			return errors.New("tabledb is nil")
		}
		tv := reflect.ValueOf(TableDb)
		if tv.Kind() != reflect.Ptr || tv.IsNil() || tv.Elem().Kind() != reflect.Struct {
			return errors.New("tabledb must be a non-nil struct pointer")
		}
		fieldV := tv.Elem().FieldByName(fieldName)
		if !fieldV.IsValid() || fieldV.Kind() != reflect.Map {
			return fmt.Errorf("field %s is not a map", fieldName)
		}

		if fieldV.IsNil() {
			fieldV.Set(reflect.MakeMap(fieldV.Type()))
		}
		for _, obj := range objs {
			objV := reflect.ValueOf(obj)
			if !objV.IsValid() || objV.Kind() != reflect.Ptr || objV.IsNil() || objV.Elem().Kind() != reflect.Struct {
				return fmt.Errorf("obj must be a non-nil struct pointer, when setting %s", fieldName)
			}
			keyFieldV := objV.Elem().FieldByName(keyFieldName)
			if !keyFieldV.IsValid() {
				return fmt.Errorf("key field %s wrong filedV:%v, when setting %s\n", keyFieldName, fieldName, keyFieldV)
			}
			if keyFieldV.Kind() != reflect.Int {
				fmt.Printf("key field %s wrong filedV:%v, when setting %s\n", keyFieldName, fieldName, keyFieldV)
				continue
			}
			if !keyFieldV.Type().AssignableTo(fieldV.Type().Key()) {
				return fmt.Errorf("key field %s type %v is not assignable to map key %v", keyFieldName, keyFieldV.Type(), fieldV.Type().Key())
			}
			if !objV.Type().AssignableTo(fieldV.Type().Elem()) {
				return fmt.Errorf("obj type %v is not assignable to map value %v", objV.Type(), fieldV.Type().Elem())
			}
			if fieldV.MapIndex(keyFieldV).IsValid() {
				return fmt.Errorf("field %s key %s value %v is duplicate", fieldName, keyFieldName, keyFieldV)
			}
			fieldV.SetMapIndex(keyFieldV, objV)
		}
		return nil
	}
}
