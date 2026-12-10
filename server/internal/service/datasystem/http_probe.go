package datasystem

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
)

const (
	probeBodyChars = 4000 // 回显的响应原文长度(按字符)
	probeRowLimit  = 3    // 面板里展示的前几行
	probeFieldsMax = 60
	probeDepthMax  = 4
)

// 数据路径末端是这些名字的数组优先当作数据行;否则按层级最浅的对象数组兜底。
var probeRowNames = map[string]bool{
	"rows": true, "list": true, "records": true, "items": true,
	"data": true, "result": true, "content": true,
}

// 时间列的偏好顺序:先更新类,再创建类,最后是通用时间名。
var probeTimeColumns = []string{
	"updated_at", "update_time", "updatetime", "updated_time", "updatedtime",
	"modify_time", "modified_at", "modified_time", "gmt_modified", "last_modified", "last_update",
	"create_time", "created_at", "datetime", "timestamp", "time", "date",
}

// ProbeHTTPSource 按当前配置真实请求一次接口,并把地址与响应里能推断的参数一起返回。
// 请求或解析失败只写 Error,不当作调用失败:界面要把对方的原始响应直接摆出来。
func ProbeHTTPSource(ctx context.Context, config *HTTPSource) (HTTPProbe, error) {
	if err := validateHTTPSource(config); err != nil {
		return HTTPProbe{}, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	result := HTTPProbe{Fields: []string{}, Rows: []map[string]string{}}
	result.PageParam, result.PageSizeParam, result.StartTimeParam, result.EndTimeParam = detectQueryParams(config.URL)
	// 表单还空着时按地址里认出来的参数名试第一页:粘进来的地址常带示例页码,照抄会取不到数。
	effective := *config
	if strings.TrimSpace(effective.PageParam) == "" {
		effective.PageParam = result.PageParam
	}
	if strings.TrimSpace(effective.PageSizeParam) == "" {
		effective.PageSizeParam = result.PageSizeParam
	}
	pageSize := effective.PageSize
	if pageSize <= 0 {
		pageSize = defaultHTTPPageSize
	}
	page := 0
	if strings.TrimSpace(effective.PageParam) != "" {
		page = effective.PageStart
		if page < 1 {
			page = 1
		}
	}
	var win *timeWindow
	if effective.WindowMinutes > 0 {
		now := time.Now()
		win = &timeWindow{From: now.Add(-time.Duration(effective.WindowMinutes) * time.Minute), To: now}
	}
	result.URL = requestURL(&effective, page, pageSize, win)
	status, body, elapsed, records, rowsPath, found, err := probeFetch(ctx, &effective, page, pageSize, win)
	result.Status = status
	result.ElapsedMS = elapsed.Milliseconds()
	result.Body = truncateRunes(string(body), probeBodyChars)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}
	// 地址里自带的时间参数可能把范围收窄到 0 行;去掉它们再取第一页,只为把结构认出来。
	if (!found || len(records) == 0) && (result.StartTimeParam != "" || result.EndTimeParam != "") {
		retry := effective
		retry.URL = stripQueryParams(effective.URL, result.StartTimeParam, result.EndTimeParam)
		retry.StartTimeParam, retry.EndTimeParam = "", ""
		retryPage := 0
		if strings.TrimSpace(retry.PageParam) != "" {
			retryPage = 1
		}
		status, body, elapsed, retryRecords, retryPath, retryFound, retryErr := probeFetch(ctx, &retry, retryPage, pageSize, nil)
		if retryErr == nil && retryFound && len(retryRecords) > 0 {
			records, rowsPath, found = retryRecords, retryPath, true
			result.URL = requestURL(&retry, retryPage, pageSize, nil)
			result.Status, result.ElapsedMS = status, elapsed.Milliseconds()
			result.Body = truncateRunes(string(body), probeBodyChars)
		}
	}
	if !found {
		result.Error = "响应里找不到数据行,请填写数据路径"
		return result, nil
	}
	result.RowsPath = rowsPath
	result.RowCount = len(records)
	result.Fields = probeFields(records)
	result.Rows = probeSampleRows(records)
	result.WindowColumn = detectWindowColumn(result.Fields)
	result.KeyColumn = detectKeyColumn(result.Fields)
	return result, nil
}

// probeFetch 请求一次并解析出数据行;status/body 始终回填,方便直接把对方响应摆出来。
func probeFetch(ctx context.Context, config *HTTPSource, page, pageSize int, win *timeWindow) (int, []byte, time.Duration, []any, string, bool, error) {
	status, body, elapsed, err := doHTTP(ctx, config, requestURL(config, page, pageSize, win))
	if err != nil {
		return status, body, elapsed, nil, "", false, err
	}
	if status < 200 || status >= 300 {
		return status, body, elapsed, nil, "", false, fmt.Errorf("接口返回 HTTP %d", status)
	}
	var payload any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err = decoder.Decode(&payload); err != nil {
		return status, body, elapsed, nil, "", false, errProbeJSON
	}
	records, rowsPath, found := probeRecords(payload, config.RowsPath)
	return status, body, elapsed, records, rowsPath, found, nil
}

// stripQueryParams 去掉地址里的指定查询参数;参数名可能为空,忽略即可。
func stripQueryParams(rawURL string, keys ...string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return rawURL
	}
	query := parsed.Query()
	for _, key := range keys {
		if key != "" {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

var errProbeJSON = errors.New("响应不是合法 JSON")

// probeRecords 先按用户给的数据路径取;没给或取不到时在响应里自己找。
func probeRecords(payload any, rowsPath string) ([]any, string, bool) {
	if path := strings.TrimSpace(rowsPath); path != "" {
		if records, err := locateRows(payload, path); err == nil {
			return records, path, true
		}
	}
	if records, ok := payload.([]any); ok {
		return records, "", true
	}
	path, records, ok := detectRows(payload)
	return records, path, ok
}

// detectRows 广度优先找第一个对象数组:名字像数据行的加分,同分取层级更浅的。
func detectRows(payload any) (string, []any, bool) {
	bestPath, bestScore, bestDepth := "", 0, 0
	var best []any
	var walk func(value any, path string, depth int)
	walk = func(value any, path string, depth int) {
		if records, ok := value.([]any); ok {
			if len(records) == 0 {
				return
			}
			if _, ok := records[0].(map[string]any); !ok {
				return
			}
			score := 1
			if probeRowNames[strings.ToLower(lastSegment(path))] {
				score = 10
			}
			if score > bestScore || (score == bestScore && (best == nil || depth < bestDepth)) {
				bestPath, bestScore, bestDepth, best = path, score, depth, records
			}
			return
		}
		if depth >= probeDepthMax {
			return
		}
		object, ok := value.(map[string]any)
		if !ok {
			return
		}
		keys := make([]string, 0, len(object))
		for key := range object {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			next := key
			if path != "" {
				next = path + "." + key
			}
			walk(object[key], next, depth+1)
		}
	}
	walk(payload, "", 0)
	return bestPath, best, best != nil
}

// probeFields 取前几行的字段名集合;嵌套对象展开成 a.b 点路径,与取数时的字段写法一致。
func probeFields(records []any) []string {
	seen := map[string]bool{}
	for _, record := range records {
		if len(seen) >= probeFieldsMax {
			break
		}
		if object, ok := record.(map[string]any); ok {
			flattenFields(object, "", seen)
		}
	}
	fields := make([]string, 0, len(seen))
	for key := range seen {
		fields = append(fields, key)
	}
	sort.Strings(fields)
	return fields
}

func flattenFields(object map[string]any, prefix string, seen map[string]bool) {
	for key, value := range object {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if nested, ok := value.(map[string]any); ok {
			flattenFields(nested, path, seen)
			continue
		}
		seen[path] = true
	}
}

func probeSampleRows(records []any) []map[string]string {
	rows := make([]map[string]string, 0, probeRowLimit)
	for _, record := range records {
		if len(rows) >= probeRowLimit {
			break
		}
		object, ok := record.(map[string]any)
		if !ok {
			continue
		}
		row := map[string]string{}
		flattenValues(object, "", row)
		rows = append(rows, row)
	}
	return rows
}

func flattenValues(object map[string]any, prefix string, row map[string]string) {
	for key, value := range object {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		if nested, ok := value.(map[string]any); ok {
			flattenValues(nested, path, row)
			continue
		}
		row[path] = valueText(value)
	}
}

// detectQueryParams 从用户粘进来的地址里认出分页与时间窗口参数名。
// 先判每页条数再判页码,否则 pageSize 会被当成 page。
func detectQueryParams(rawURL string) (pageParam, pageSizeParam, startParam, endParam string) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", "", "", ""
	}
	values := parsed.Query()
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		lower := strings.ToLower(key)
		switch {
		case pageSizeParam == "" && looksPageSize(lower):
			pageSizeParam = key
		case pageParam == "" && looksPage(lower):
			pageParam = key
		}
		if startParam == "" && looksStart(lower) {
			startParam = key
		}
		if endParam == "" && looksEnd(lower) {
			endParam = key
		}
	}
	return pageParam, pageSizeParam, startParam, endParam
}

func looksPageSize(lower string) bool {
	switch lower {
	case "size", "pagesize", "page_size", "per_page", "perpage", "limit", "count":
		return true
	}
	return strings.Contains(lower, "pagesize") || strings.Contains(lower, "page_size")
}

func looksPage(lower string) bool {
	switch lower {
	case "page", "pagenum", "page_no", "pageno", "pageindex", "current", "curpage", "currentpage":
		return true
	}
	return strings.Contains(lower, "page")
}

func looksStart(lower string) bool {
	switch lower {
	case "start", "begin", "from", "st", "startts":
		return true
	}
	return hasTimeWord(lower) && (strings.Contains(lower, "start") || strings.Contains(lower, "begin") || strings.Contains(lower, "from"))
}

func looksEnd(lower string) bool {
	switch lower {
	case "end", "finish", "to", "et", "endts":
		return true
	}
	return hasTimeWord(lower) && (strings.Contains(lower, "end") || strings.Contains(lower, "finish") || strings.Contains(lower, "to"))
}

func hasTimeWord(lower string) bool {
	return strings.Contains(lower, "time") || strings.Contains(lower, "date") || strings.Contains(lower, "stamp")
}

func detectWindowColumn(fields []string) string {
	for _, name := range probeTimeColumns {
		for _, field := range fields {
			if strings.EqualFold(lastSegment(field), name) {
				return field
			}
		}
	}
	for _, field := range fields {
		leaf := strings.ToLower(lastSegment(field))
		if strings.Contains(leaf, "update") || strings.Contains(leaf, "modify") {
			return field
		}
	}
	return ""
}

func detectKeyColumn(fields []string) string {
	for _, field := range fields {
		if strings.EqualFold(lastSegment(field), "id") {
			return field
		}
	}
	for _, field := range fields {
		leaf := strings.ToLower(lastSegment(field))
		switch {
		case leaf == "uuid", strings.HasSuffix(leaf, "_id"), strings.HasSuffix(leaf, "id") && !strings.HasSuffix(leaf, "valid"),
			strings.HasSuffix(leaf, "code"), strings.HasSuffix(leaf, "_no"), leaf == "no", strings.HasSuffix(leaf, "number"):
			return field
		}
	}
	return ""
}

// lastSegment 取点路径的末段;本身就是末段时原样返回。
func lastSegment(path string) string {
	if index := strings.LastIndex(path, "."); index >= 0 {
		return path[index+1:]
	}
	return path
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
