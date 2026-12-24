package datasystem

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
)

// windowRow 是窗口增量取回的一行:唯一键、业务键 → 文本,以及该行在源侧时间列上的取值。
type windowRow struct {
	// ID 是这条行落在 data_raw 里的主键;入库后回填,用于写入入档结果。
	ID    string
	Key   string
	Cells map[string]string
	At    time.Time
}

// timeWindow 是一次窗口增量的取数范围,左闭右开。
type timeWindow struct {
	From time.Time
	To   time.Time
}

// sourceWindow 返回该数据源启用的窗口范围;没配窗口增量返回 nil。
func sourceWindow(source Source, now time.Time) *timeWindow {
	minutes := 0
	switch source.SourceType {
	case SourceTypeHTTP:
		if source.Config.HTTP != nil {
			minutes = source.Config.HTTP.WindowMinutes
		}
	case SourceTypeDatabase:
		if source.Config.Database != nil {
			minutes = source.Config.Database.WindowMinutes
		}
	}
	if minutes <= 0 {
		return nil
	}
	return &timeWindow{From: now.Add(-time.Duration(minutes) * time.Minute), To: now}
}

// FetchRows 按数据源类型取数;win 非空时只取时间窗口内的行。
// 第二个返回值表示本次取数被行数或页数上限截断 —— 截断时调用方不能删任何行,
// 否则会把没取完的当成「源里已删除」。
func FetchRows(ctx context.Context, source Source, win *timeWindow) ([]windowRow, bool, []Issue, error) {
	switch source.SourceType {
	case SourceTypeHTTP:
		return fetchHTTP(ctx, source, win)
	case SourceTypeDatabase:
		return fetchDatabase(ctx, source, win)
	default:
		return nil, false, nil, configError(fmt.Errorf("Excel 数据源请通过导入文件写入原始数据"))
	}
}

func fetchHTTP(ctx context.Context, source Source, win *timeWindow) ([]windowRow, bool, []Issue, error) {
	config := source.Config.HTTP
	if err := validateHTTPSource(config); err != nil {
		return nil, false, nil, configError(err)
	}
	pageSize := config.PageSize
	if pageSize <= 0 {
		pageSize = defaultHTTPPageSize
	}
	maxPages := 1
	start := 0
	if strings.TrimSpace(config.PageParam) != "" {
		maxPages = config.MaxPages
		if maxPages <= 0 {
			maxPages = defaultHTTPMaxPages
		}
		start = config.PageStart
		if start < 1 {
			start = 1
		}
	}
	rows := make([]windowRow, 0)
	issues := make([]Issue, 0)
	// 首轮全量时按配置的起点圈一段固定范围;没配就不带时间参数,由对方默认。
	requestWin := win
	if requestWin == nil {
		if from, ok := parseWindowTime(config.FullStart, config.TimeFormat); ok {
			requestWin = &timeWindow{From: from, To: time.Now()}
		}
	}
	for page := start; page < start+maxPages; page++ {
		records, err := requestHTTPPage(ctx, config, page, pageSize, requestWin)
		if err != nil {
			return nil, false, nil, err
		}
		for index, record := range records {
			if len(rows) >= maxHTTPRows {
				issues = append(issues, Issue{Code: "row_limit", Message: fmt.Sprintf("单次最多取 %d 行,其余已忽略", maxHTTPRows)})
				return rows, true, issues, nil
			}
			cells, problem := projectRecord(record, source.Config.Fields)
			if problem != "" {
				issues = append(issues, Issue{Code: "invalid_row", Message: problem, Row: index + 1})
				continue
			}
			item := windowRow{Cells: cells}
			// 配了窗口就带上时间和唯一列:首轮全量也要用它们记下窗口归属,下一轮增量才接得上。
			if win != nil || config.WindowMinutes > 0 {
				at, ok := recordWindowTime(record, config)
				if !ok && win != nil {
					issues = append(issues, Issue{Code: "invalid_row", Message: fmt.Sprintf("时间列「%s」无法解析,该行已跳过", config.WindowColumn), Row: index + 1})
					continue
				}
				key, keyOK := recordKey(record, config.KeyColumn)
				if !keyOK {
					issues = append(issues, Issue{Code: "invalid_row", Message: fmt.Sprintf("唯一列「%s」为空,该行已跳过", config.KeyColumn), Row: index + 1})
					continue
				}
				item.At, item.Key = at, key
			}
			rows = append(rows, item)
		}
		if start == 0 || len(records) < pageSize {
			return rows, false, issues, nil
		}
	}
	return rows, true, issues, nil
}

// dbFetchPageSize 是全量取库时的每页行数:分页只为把大表读完,不再限制总量。
const dbFetchPageSize = 2000

func fetchDatabase(ctx context.Context, source Source, win *timeWindow) ([]windowRow, bool, []Issue, error) {
	config := source.Config.Database
	if err := validateDatabaseSource(config); err != nil {
		return nil, false, nil, configError(err)
	}
	// 临时连接:业务库不进全局连接池,用完即弃。
	db, err := gdb.New(gdb.ConfigNode{
		Type: "mysql", Host: config.Host, Port: strconv.Itoa(config.Port), Name: config.Name,
		User: config.User, Pass: config.Password,
	})
	if err != nil {
		return nil, false, nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	defer db.Close(ctx)

	windowColumn := strings.TrimSpace(config.WindowColumn)
	keyColumn := strings.TrimSpace(config.KeyColumn)
	columns := make([]any, 0, len(source.Config.Fields)+2)
	seen := make(map[string]bool, len(source.Config.Fields)+2)
	// 列名就是业务键:Label 只是给人看的中文名,不能拿去查数据库列。
	for _, field := range source.Config.Fields {
		name := strings.TrimSpace(field.Key)
		columns = append(columns, name)
		seen[name] = true
	}
	// 配了窗口就带上时间列和唯一列:首轮全量也要用它们记下窗口归属,下一轮增量才接得上。
	if config.WindowMinutes > 0 {
		for _, column := range []string{windowColumn, keyColumn} {
			if column != "" && !seen[column] {
				columns = append(columns, column)
				seen[column] = true
			}
		}
	}
	build := func() (*gdb.Model, error) {
		model := db.Model(strings.TrimSpace(config.Table)).Ctx(ctx).Fields(columns...)
		if win != nil {
			// 传字符串而不是 time.Time:驱动按连接时区格式化 time.Time,会和库里的本地时间错位。
			model = model.WhereGTE(windowColumn, formatWindowTime(win.From, "datetime")).
				WhereLT(windowColumn, formatWindowTime(win.To, "datetime"))
		}
		return applyDatabaseConditions(model, config.Conditions)
	}
	order := strings.TrimSpace(config.OrderBy)
	if win != nil {
		if order == "" {
			order = windowColumn + " asc"
		}
	} else if order == "" && keyColumn != "" {
		// 首轮全量要分页读全表,按唯一列排序保证每页不重不漏。
		order = keyColumn + " asc"
	}
	records := make(gdb.Result, 0, dbFetchPageSize)
	if order == "" {
		// 没有唯一列也没有排序:只能一次读完。
		model, buildErr := build()
		if buildErr != nil {
			return nil, false, nil, configError(buildErr)
		}
		if records, err = model.All(); err != nil {
			return nil, false, nil, fmt.Errorf("查询数据库失败: %w", err)
		}
	} else {
		for offset := 0; ; {
			model, buildErr := build()
			if buildErr != nil {
				return nil, false, nil, configError(buildErr)
			}
			page, pageErr := model.Order(order).Limit(dbFetchPageSize).Offset(offset).All()
			if pageErr != nil {
				return nil, false, nil, fmt.Errorf("查询数据库失败: %w", pageErr)
			}
			records = append(records, page...)
			if len(page) < dbFetchPageSize {
				break
			}
			offset += len(page)
		}
	}
	rows := make([]windowRow, 0, len(records))
	issues := make([]Issue, 0)
	for index, record := range records {
		cells := make(map[string]string, len(source.Config.Fields))
		for _, field := range source.Config.Fields {
			text := strings.TrimSpace(record[strings.TrimSpace(field.Key)].String())
			if text == "" {
				continue
			}
			cells[field.Key] = text
		}
		item := windowRow{Cells: cells}
		if config.WindowMinutes > 0 {
			at := record[windowColumn].GTime()
			// 窗口里时间读不出来的行没法判断归属,跳过;首轮全量则保留时间,不能因此丢数据。
			if at == nil {
				if win != nil {
					issues = append(issues, Issue{Code: "invalid_row", Message: fmt.Sprintf("时间列「%s」无法解析,该行已跳过", windowColumn), Row: index + 1})
					continue
				}
			} else {
				item.At = at.Time
			}
			key := strings.TrimSpace(record[keyColumn].String())
			if key == "" {
				issues = append(issues, Issue{Code: "invalid_row", Message: fmt.Sprintf("唯一列「%s」为空,该行已跳过", keyColumn), Row: index + 1})
				continue
			}
			item.Key = key
		}
		rows = append(rows, item)
	}
	return rows, false, issues, nil
}

// applyDatabaseConditions 把结构化筛选条件安全地拼进查询;列名与操作符都在校验阶段白名单过滤。
func applyDatabaseConditions(model *gdb.Model, conditions []DatabaseCondition) (*gdb.Model, error) {
	for index, condition := range conditions {
		column := strings.TrimSpace(condition.Column)
		operator := normalizeDatabaseConditionOperator(condition.Operator)
		value := strings.TrimSpace(condition.Value)
		if !identifierPattern.MatchString(column) || !databaseConditionOperators[operator] {
			return nil, fmt.Errorf("第 %d 个筛选条件无效", index+1)
		}
		switch operator {
		case "=", "!=", ">", ">=", "<", "<=":
			sqlOperator := operator
			if sqlOperator == "!=" {
				sqlOperator = "<>"
			}
			model = model.Where("`"+column+"` "+sqlOperator+" ?", value)
		case "like", "not_like":
			sqlOperator := "LIKE"
			if operator == "not_like" {
				sqlOperator = "NOT LIKE"
			}
			model = model.Where("`"+column+"` "+sqlOperator+" ?", value)
		case "in", "not_in":
			values := splitDatabaseConditionValues(value)
			if len(values) == 0 {
				return nil, fmt.Errorf("第 %d 个筛选条件的值不能为空", index+1)
			}
			if operator == "in" {
				model = model.WhereIn(column, values)
			} else {
				model = model.WhereNotIn(column, values)
			}
		case "is_null":
			model = model.WhereNull(column)
		case "is_not_null":
			model = model.WhereNotNull(column)
		default:
			return nil, fmt.Errorf("第 %d 个筛选条件的操作符无效", index+1)
		}
	}
	return model, nil
}

// requestHTTPPage 发一次取数请求。page 为 0 表示不加分页参数;win 非空时带上窗口起止。
func requestHTTPPage(ctx context.Context, config *HTTPSource, page, pageSize int, win *timeWindow) ([]any, error) {
	status, body, _, err := doHTTP(ctx, config, requestURL(config, page, pageSize, win))
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("接口返回 HTTP %d", status)
	}
	var payload any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err = decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("接口响应不是合法 JSON: %w", err)
	}
	return locateRows(payload, config.RowsPath)
}

// requestURL 按分页与窗口配置拼出一次请求地址;page 为 0 表示不加分页参数。
// 用 Query.Set 覆盖而不是追加:用户粘进来的地址往往已带分页示例值。
func requestURL(config *HTTPSource, page, pageSize int, win *timeWindow) string {
	target := strings.TrimSpace(config.URL)
	parsed, err := url.Parse(target)
	if err != nil {
		return target
	}
	query := parsed.Query()
	if page > 0 {
		query.Set(strings.TrimSpace(config.PageParam), strconv.Itoa(page))
		if param := strings.TrimSpace(config.PageSizeParam); param != "" {
			query.Set(param, strconv.Itoa(pageSize))
		}
	}
	if win != nil {
		if param := strings.TrimSpace(config.StartTimeParam); param != "" {
			query.Set(param, formatWindowTime(win.From, config.TimeFormat))
		}
		if param := strings.TrimSpace(config.EndTimeParam); param != "" {
			query.Set(param, formatWindowTime(win.To, config.TimeFormat))
		}
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

// doHTTP 发一次请求并读回响应体,不判状态码也不解析:由调用方决定怎么报告。
func doHTTP(ctx context.Context, config *HTTPSource, target string) (int, []byte, time.Duration, error) {
	method := strings.ToUpper(strings.TrimSpace(config.Method))
	if method == "" {
		method = http.MethodGet
	}
	timeout := defaultTimeout
	if config.TimeoutSeconds > 0 {
		timeout = time.Duration(config.TimeoutSeconds) * time.Second
	}
	request, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return 0, nil, 0, configError(err)
	}
	if config.Token != "" && request.Header.Get("Authorization") == "" {
		request.Header.Set("Authorization", "Bearer "+config.Token)
	}
	client := &http.Client{Timeout: timeout}
	started := time.Now()
	response, err := client.Do(request)
	if err != nil {
		return 0, nil, time.Since(started), fmt.Errorf("请求接口失败: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxHTTPBodyBytes+1))
	elapsed := time.Since(started)
	if err != nil {
		return response.StatusCode, nil, elapsed, fmt.Errorf("读取接口响应失败: %w", err)
	}
	if int64(len(body)) > maxHTTPBodyBytes {
		return response.StatusCode, nil, elapsed, fmt.Errorf("接口响应超过 %d MB", maxHTTPBodyBytes>>20)
	}
	return response.StatusCode, body, elapsed, nil
}

// formatWindowTime 按配置把时间点转成查询参数里的字符串。
func formatWindowTime(at time.Time, format string) string {
	switch format {
	case "unix":
		return strconv.FormatInt(at.Unix(), 10)
	case "unix_ms":
		return strconv.FormatInt(at.UnixMilli(), 10)
	default:
		return at.Format("2006-01-02 15:04:05")
	}
}

// recordWindowTime 从一行 JSON 里读出时间列的取值并按配置的格式解析。
func recordWindowTime(record any, config *HTTPSource) (time.Time, bool) {
	object, ok := record.(map[string]any)
	if !ok {
		return time.Time{}, false
	}
	value, found := lookupPath(object, config.WindowColumn)
	if !found {
		return time.Time{}, false
	}
	return parseWindowTime(valueText(value), config.TimeFormat)
}

// recordKey 从一行 JSON 里读出唯一列的取值。
func recordKey(record any, column string) (string, bool) {
	object, ok := record.(map[string]any)
	if !ok {
		return "", false
	}
	value, found := lookupPath(object, column)
	if !found {
		return "", false
	}
	text := strings.TrimSpace(valueText(value))
	return text, text != ""
}

// parseWindowTime 支持 datetime / unix / unix_ms 三种时间格式。
func parseWindowTime(text string, format string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return time.Time{}, false
	}
	switch format {
	case "unix", "unix_ms":
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return time.Time{}, false
		}
		if format == "unix_ms" {
			return time.UnixMilli(number), true
		}
		return time.Unix(number, 0), true
	default:
		for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339, "2006-01-02 15:04", "2006-01-02"} {
			if parsed, err := time.ParseInLocation(layout, text, time.Local); err == nil {
				return parsed, true
			}
		}
		return time.Time{}, false
	}
}
