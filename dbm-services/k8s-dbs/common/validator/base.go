package validator

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/pkg/errors"
)

// GetNestedField 获取嵌套字段
func GetNestedField(t reflect.Type, path []string) (reflect.StructField, bool) {
	if len(path) == 0 {
		return reflect.StructField{}, false
	}

	name := path[0]
	if strings.Contains(name, "[") {
		name = strings.Split(name, "[")[0]
	}
	field, ok := t.FieldByName(name)
	if !ok {
		return reflect.StructField{}, false
	}

	if len(path) == 1 {
		return field, true
	}

	fieldType := field.Type
	if fieldType.Kind() == reflect.Ptr {
		fieldType = fieldType.Elem()
	}
	if fieldType.Kind() == reflect.Slice {
		fieldType = fieldType.Elem()
	}
	return GetNestedField(fieldType, path[1:])
}

// ValidateError 检查是否是字段校验失败
func ValidateError(err error, request any) (bool, string) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			filedName := fe.StructNamespace()
			path := strings.Split(filedName, ".")[1:]
			field, ok := GetNestedField(reflect.TypeOf(request), path)
			if ok {
				msg := field.Tag.Get("msg")
				if msg == "" {
					msg = fe.Error()
				}
				return true, msg
			}
		}
	}
	return false, err.Error()
}
