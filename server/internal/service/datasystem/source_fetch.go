package datasystem

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	maxHTTPBodyBytes = 32 << 20
	maxHTTPRows      = 50000
	maxHTTPHeaderKey = 20
	defaultTimeout   = 30 * time.Second
	// 接口分页与时间窗口的默认值。
	defaultHTTPPageSize = 200
	defaultHTTPMaxPages = 50
	minWindowMinutes    = 5
	maxWindowMinutes    = 30 * 24 * 60
)

var (
	identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	orderByPattern    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\s+(?i:asc|desc))?(\s*,\s*[A-Za-z_][A-Za-z0-9_]*(\s+(?i:asc|desc))?)*$`)
)

func validateFetchURL(raw string) error {
	text := strings.TrimSpace(raw)
	if text == "" {
		return fmt.Errorf("请填写接口地址")
	}
	parsed, err := url.Parse(text)
	if err != nil {
		return fmt.Errorf("请填写有效的接口地址")
	}
	// 只放行 http/https:file:// 之类的 scheme 会让服务端读本地文件。
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("接口地址只支持 http 或 https")
	}
	if parsed.Host == "" {
		return fmt.Errorf("请填写有效的接口地址")
	}
	return nil
}

func validateHeaderMap(headers map[string]string) error {
	if len(headers) > maxHTTPHeaderKey {
		return fmt.Errorf("请求头最多 %d 个", maxHTTPHeaderKey)
	}
	for key, value := range headers {
		name := strings.TrimSpace(key)
		if name == "" {
			return fmt.Errorf("请求头名称不能为空")
		}
		if strings.ContainsAny(name+value, "\r\n") {
			return fmt.Errorf("请求头「%s」不能包含换行", name)
		}
	}
	return nil
}

// locateRows 按点路径把响应里的数据段取出来;路径为空时响应本身应是数组。
func locateRows(payload any, path string) ([]any, error) {
	current := payload
	for _, segment := range strings.Split(strings.TrimSpace(path), ".") {
		if segment == "" {
			continue
		}
		object, ok := current.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("响应里找不到数据路径「%s」", path)
		}
		current, ok = object[segment]
		if !ok {
			return nil, fmt.Errorf("响应里找不到数据路径「%s」", path)
		}
	}
	records, ok := current.([]any)
	if !ok {
		return nil, fmt.Errorf("接口数据应为数组,可在数据路径里指定所在字段")
	}
	return records, nil
}

// projectRecord 按有效列从一行 JSON 里取文本值。字段名支持 a.b 点路径。
func projectRecord(record any, fields []SourceField) (map[string]string, string) {
	object, ok := record.(map[string]any)
	if !ok {
		return nil, "这一行不是对象"
	}
	row := make(map[string]string, len(fields))
	for _, field := range fields {
		value, found := lookupPath(object, field.Label)
		if !found {
			continue
		}
		text := valueText(value)
		if strings.TrimSpace(text) == "" {
			continue
		}
		row[field.Key] = text
	}
	return row, ""
}

func lookupPath(object map[string]any, path string) (any, bool) {
	current := any(object)
	for _, segment := range strings.Split(strings.TrimSpace(path), ".") {
		if segment == "" {
			continue
		}
		next, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = next[segment]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func valueText(value any) string {
	switch item := value.(type) {
	case nil:
		return ""
	case string:
		return item
	case json.Number:
		return item.String()
	case bool:
		return strconv.FormatBool(item)
	default:
		encoded, err := json.Marshal(item)
		if err != nil {
			return ""
		}
		return string(encoded)
	}
}
