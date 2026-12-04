package convert

import (
	"reflect"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

// MapStruct 用 gconv 严格模式把同形结构转换为 API DTO。
// 只用于字段同名、类型兼容的机械映射;业务语义转换仍在 controller mapper 中显式完成。
func MapStruct[T any](src any) (T, error) {
	var dst T
	if src == nil {
		return dst, nil
	}
	if err := gconv.ScanWithOptions(src, &dst, gconv.ScanOption{ContinueOnError: false}); err != nil {
		return dst, gerror.Wrapf(err, "convert %T", src)
	}
	return dst, nil
}

// MapStructs 转换同形结构切片,空输入保持空切片而不是 nil。
func MapStructs[T any](src any) ([]T, error) {
	dst := make([]T, 0)
	if src == nil {
		return dst, nil
	}
	if err := gconv.ScanWithOptions(src, &dst, gconv.ScanOption{ContinueOnError: false}); err != nil {
		return nil, gerror.Wrapf(err, "convert %T", src)
	}
	if dst == nil {
		dst = make([]T, 0)
	}
	return dst, nil
}

// MapStructPtr 转换同形指针结构;nil 输入返回 nil。
func MapStructPtr[T any](src any) (*T, error) {
	if src == nil {
		return nil, nil
	}
	value := reflect.ValueOf(src)
	if value.Kind() == reflect.Pointer && value.IsNil() {
		return nil, nil
	}
	item, err := MapStruct[T](src)
	if err != nil {
		return nil, err
	}
	return &item, nil
}
