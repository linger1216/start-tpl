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

// NonNilStrings nil 切片 → 空切片,保证 JSON 输出 [] 而不是 null。
func NonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

// TimeString 时间 → RFC3339(UTC)字符串;nil 或零值返回 nil。
func TimeString(value *gtime.Time) *string {
	if value == nil || value.IsZero() {
		return nil
	}
	text := value.Time.UTC().Format(time.RFC3339)
	return &text
}

// ParseTime 依次按 RFC3339、2006-01-02 15:04:05、2006-01-02 解析,统一使用本地时区。
func ParseTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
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

// SplitIDs 按逗号拆分 ID 列表：去除首尾空白、丢弃空项并按首次出现顺序去重。
func SplitIDs(value string) []string {
	out := make([]string, 0)
	seen := make(map[string]bool)
	for _, part := range strings.Split(value, ",") {
		item := strings.TrimSpace(part)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// EscapeLike 按 MySQL ESCAPE '!' 约定转义 LIKE 通配符(%、_)与转义符(!)。
func EscapeLike(value string) string {
	value = strings.ReplaceAll(value, "!", "!!")
	value = strings.ReplaceAll(value, "%", "!%")
	return strings.ReplaceAll(value, "_", "!_")
}
