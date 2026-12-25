package utils

import (
	"fmt"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

func LoadConf(fileName string, rawVal interface{}) error {
	pathName := path.Base(fileName)
	suffix := path.Ext(pathName)

	if len(suffix) <= 1 {
		return fmt.Errorf("err: filename invalid, %s", fileName)
	}

	v := viper.New()
	v.SetConfigType(suffix[1:])
	v.SetConfigFile(fileName)

	if err := v.ReadInConfig(); err != nil {
		return err
	}
	return v.Unmarshal(rawVal)
}

func Load(configVal interface{}, path string, fileName ...string) error {
	var configFileName string
	if len(fileName) > 0 {
		configFileName = fileName[0]
	}
	if configFileName == "" {
		configFileName = getDefaultFileName(path)
	}

	// load from config file
	if err := LoadConf(configFileName, configVal); err != nil {
		return err
	}

	// load from env
	reflectT := reflect.TypeOf(configVal)
	reflectV := reflect.ValueOf(configVal)

	if reflectT == nil || reflectV.Kind() != reflect.Ptr || reflectV.IsNil() {
		return nil
	}
	reflectT = reflectT.Elem()
	reflectV = reflectV.Elem()
	if reflectT.Kind() != reflect.Struct {
		return nil
	}

	for i := 0; i < reflectT.NumField(); i++ {
		t := reflectT.Field(i)
		v := reflectV.Field(i)
		envKey := t.Tag.Get("env")
		if envKey == "" || envKey == "-" {
			continue
		}
		envValue := os.Getenv(envKey)
		if envValue == "" {
			continue
		}
		if !v.CanSet() {
			continue
		}

		switch v.Kind() {
		case reflect.String:
			v.SetString(envValue)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if tmpV, err := strconv.ParseInt(envValue, 10, 64); err == nil {
				v.SetInt(tmpV)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if tmpV, err := strconv.ParseUint(envValue, 10, 64); err == nil {
				v.SetUint(tmpV)
			}
		case reflect.Bool:
			if tmpV, err := strconv.ParseBool(envValue); err == nil {
				v.SetBool(tmpV)
			}
		case reflect.Float32, reflect.Float64:
			if tmpV, err := strconv.ParseFloat(envValue, 64); err == nil {
				v.SetFloat(tmpV)
			}
		}
	}

	return nil
}

func getDefaultFileName(path ...string) string {
	configFileName := "./conf/config.yml"
	if len(path) > 0 && path[0] != "" {
		configFileName = path[0]
	}
	mode := os.Getenv("MODE")
	if mode != "" {
		idx := strings.LastIndex(configFileName, ".")
		if idx < 0 {
			return ""
		}
		configFileName = strings.Join([]string{configFileName[:idx+1], mode, configFileName[idx:]}, "")
	}

	return configFileName
}
