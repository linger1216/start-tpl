// Package convert 收敛各层重复的 DTO/DO 值转换。
package convert

import (
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
)

// Optional 空串 → nil,用于 DTO 的可空字符串。
func Optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// TimeString 时间 → RFC3339(UTC)字符串;nil 原样返回 nil。
func TimeString(value *gtime.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Time.UTC().Format(time.RFC3339)
	return &text
}

// Nullable 空串 → NULL,用于插入。
func Nullable(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

// NullableString 空串 → NULL,用于更新(DO 的 nil 会被忽略,必须显式 Raw)。
func NullableString(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return gdb.Raw("NULL")
	}
	return strings.TrimSpace(*value)
}

// NullableActor 操作人 id 为空 → NULL。
func NullableActor(id string) any {
	if id == "" {
		return nil
	}
	return id
}
