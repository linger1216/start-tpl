package datasystem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
)

const (
	maxDBConditions = 10
	// maxDBFetchRows 是单次同步从业务库拉取的行数上限,防止一个源把进程内存吃满。
	maxDBFetchRows   = 50000
	defaultDBLimit   = 20000
	maxHTTPBodyBytes = 32 << 20
	maxHTTPRows      = 50000
	maxHTTPHeaderKey = 20
	defaultTimeout   = 30 * time.Second
)

var (
	identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	orderByPattern    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\s+(?i:asc|desc))?(\s*,\s*[A-Za-z_][A-Za-z0-9_]*(\s+(?i:asc|desc))?)*$`)
)

// databaseOperators 是筛选条件允许的运算符白名单。
// 结构化条件只做「列 运算符 值」,不拼裸 SQL:条件可校验、可推导,也构造不出注入。
var databaseOperators = map[string]string{
	"=":           "eq",
	"!=":          "ne",
	">":           "gt",
	">=":          "gte",
	"<":           "lt",
	"<=":          "lte",
	"in":          "in",
	"not_in":      "notIn",
	"like":        "like",
	"is_null":     "null",
	"is_not_null": "notNull",
}

func operandFreeOperator(operator string) bool {
	return operator == "is_null" || operator == "is_not_null"
}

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

// FetchSourceRows 按数据源类型取数,返回「业务键 → 文本」的行。
// 单行问题只记为 issue,不中断整批。
func FetchSourceRows(ctx context.Context, source Source) ([]map[string]string, []Issue, error) {
	switch source.SourceType {
	case SourceTypeHTTP:
		return fetchHTTPRows(ctx, source)
	case SourceTypeDatabase:
		return fetchDatabaseRows(ctx, source)
	default:
		return nil, nil, configError(fmt.Errorf("Excel 数据源请通过导入文件写入原始数据"))
	}
}

func fetchHTTPRows(ctx context.Context, source Source) ([]map[string]string, []Issue, error) {
	config := source.Config.HTTP
	if err := validateHTTPSource(config); err != nil {
		return nil, nil, configError(err)
	}
	method := strings.ToUpper(strings.TrimSpace(config.Method))
	if method == "" {
		method = http.MethodGet
	}
	timeout := defaultTimeout
	if config.TimeoutSeconds > 0 {
		timeout = time.Duration(config.TimeoutSeconds) * time.Second
	}
	request, err := http.NewRequestWithContext(ctx, method, strings.TrimSpace(config.URL), nil)
	if err != nil {
		return nil, nil, configError(err)
	}
	for key, value := range config.Headers {
		request.Header.Set(strings.TrimSpace(key), value)
	}
	if config.Token != "" && request.Header.Get("Authorization") == "" {
		request.Header.Set("Authorization", "Bearer "+config.Token)
	}
	client := &http.Client{Timeout: timeout}
	response, err := client.Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("请求接口失败: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxHTTPBodyBytes+1))
	if err != nil {
		return nil, nil, fmt.Errorf("读取接口响应失败: %w", err)
	}
	if int64(len(body)) > maxHTTPBodyBytes {
		return nil, nil, fmt.Errorf("接口响应超过 %d MB", maxHTTPBodyBytes>>20)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("接口返回 HTTP %d", response.StatusCode)
	}
	var payload any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err = decoder.Decode(&payload); err != nil {
		return nil, nil, fmt.Errorf("接口响应不是合法 JSON: %w", err)
	}
	records, err := locateRows(payload, config.RowsPath)
	if err != nil {
		return nil, nil, err
	}
	rows := make([]map[string]string, 0, len(records))
	issues := make([]Issue, 0)
	for index, record := range records {
		if len(rows) >= maxHTTPRows {
			issues = append(issues, Issue{Code: "row_limit", Message: fmt.Sprintf("单次最多取 %d 行,其余已忽略", maxHTTPRows)})
			break
		}
		row, problem := projectRecord(record, source.Config.Fields)
		if problem != "" {
			issues = append(issues, Issue{Code: "invalid_row", Message: problem, Row: index + 1})
			continue
		}
		rows = append(rows, row)
	}
	return rows, issues, nil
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
		value, found := lookupPath(object, field.Header)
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

func fetchDatabaseRows(ctx context.Context, source Source) ([]map[string]string, []Issue, error) {
	config := source.Config.Database
	if err := validateDatabaseSource(config); err != nil {
		return nil, nil, configError(err)
	}
	// 临时连接:业务库不进全局连接池,用完即弃。
	db, err := gdb.New(gdb.ConfigNode{
		Type: "mysql", Host: config.Host, Port: strconv.Itoa(config.Port), Name: config.Name,
		User: config.User, Pass: config.Password,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	defer db.Close(ctx)

	columns := make([]any, 0, len(source.Config.Fields))
	for _, field := range source.Config.Fields {
		columns = append(columns, strings.TrimSpace(field.Header))
	}
	model := db.Model(strings.TrimSpace(config.Table)).Ctx(ctx).Fields(columns...)
	for _, condition := range config.Conditions {
		model = applyCondition(model, condition)
	}
	if strings.TrimSpace(config.OrderBy) != "" {
		model = model.Order(strings.TrimSpace(config.OrderBy))
	}
	limit := config.Limit
	if limit <= 0 {
		limit = defaultDBLimit
	}
	records, err := model.Limit(min(limit, maxDBFetchRows)).All()
	if err != nil {
		return nil, nil, fmt.Errorf("查询数据库失败: %w", err)
	}
	rows := make([]map[string]string, 0, len(records))
	for _, record := range records {
		row := make(map[string]string, len(source.Config.Fields))
		for _, field := range source.Config.Fields {
			text := strings.TrimSpace(record[strings.TrimSpace(field.Header)].String())
			if text == "" {
				continue
			}
			row[field.Key] = text
		}
		rows = append(rows, row)
	}
	return rows, nil, nil
}

func applyCondition(model *gdb.Model, condition DatabaseCondition) *gdb.Model {
	column := strings.TrimSpace(condition.Column)
	value := strings.TrimSpace(condition.Value)
	switch databaseOperators[condition.Operator] {
	case "eq":
		return model.Where(column, value)
	case "ne":
		return model.WhereNot(column, value)
	case "gt":
		return model.WhereGT(column, value)
	case "gte":
		return model.WhereGTE(column, value)
	case "lt":
		return model.WhereLT(column, value)
	case "lte":
		return model.WhereLTE(column, value)
	case "in":
		return model.WhereIn(column, splitValues(value))
	case "notIn":
		return model.WhereNotIn(column, splitValues(value))
	case "like":
		return model.WhereLike(column, "%"+value+"%")
	case "null":
		return model.WhereNull(column)
	case "notNull":
		return model.WhereNotNull(column)
	default:
		return model
	}
}

func splitValues(value string) []string {
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
