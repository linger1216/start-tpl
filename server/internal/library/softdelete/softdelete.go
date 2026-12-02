// Package softdelete 统一软删口径:删除写 deleted_at,唯一业务键写墓碑让位。
package softdelete

import "strings"

// Suffix 是墓碑标记。
const Suffix = "#d#"

const idTail = 24

// Tombstone 把唯一业务键改成墓碑值,保证不超过列宽。
func Tombstone(key, id string, maxLength int) string {
	suffix := Suffix + tail(id, idTail)
	if len(suffix) >= maxLength {
		return suffix[:maxLength]
	}
	return head(key, maxLength-len(suffix)) + suffix
}

// FromTombstone 还原墓碑前缀(有损,只用于救数据)。
func FromTombstone(key string) string {
	if at := strings.LastIndex(key, Suffix); at >= 0 {
		return key[:at]
	}
	return key
}

func tail(value string, n int) string {
	if len(value) <= n {
		return value
	}
	return value[len(value)-n:]
}

func head(value string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= n {
		return value
	}
	return string(runes[:n])
}
