package bi

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	"stacktpl/server/internal/library/dbconn"
	"stacktpl/server/internal/model/bi"
)

const (
	// probeTimeout 是连接探测的超时时间。
	probeTimeout = 10 * time.Second
	// queryTimeout 是单次外部数据源查询的超时时间。
	queryTimeout = 15 * time.Second
	// maxResultRows 是单次查询允许返回的最大行数上限。
	maxResultRows = 5000
)

var forbiddenSQLKeyword = regexp.MustCompile(`(?i)\b(UPDATE|DELETE|INSERT|DROP|ALTER|TRUNCATE|CREATE|GRANT|REVOKE|EXECUTE|EXEC)\b`)

// assertSelectOnly 校验 SQL 只读:必须以 SELECT 开头且不包含写关键字。
func assertSelectOnly(sqlText string) error {
	normalized := strings.ToUpper(strings.TrimSpace(sqlText))
	if !strings.HasPrefix(normalized, "SELECT") {
		return badRequestError("只允许执行 SELECT 查询")
	}
	if strings.Contains(sqlText, ";") || strings.Contains(sqlText, "--") ||
		strings.Contains(sqlText, "/*") || strings.Contains(sqlText, "*/") {
		return badRequestError("SQL 中不允许包含分号或注释")
	}
	if match := forbiddenSQLKeyword.FindString(sqlText); match != "" {
		return badRequestError("SQL 中不允许包含 " + strings.ToUpper(match) + " 操作")
	}
	return nil
}

func normalizeSourceType(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case bi.SourceTypeMySQL, bi.SourceTypePostgreSQL, bi.SourceTypeInternalRaw, bi.SourceTypeInternalSubject:
		return normalized
	default:
		return normalized
	}
}

func normalizeDataSourceConnection(connection bi.Connection) bi.Connection {
	connection.Host = strings.TrimSpace(connection.Host)
	connection.Database = strings.TrimSpace(connection.Database)
	connection.Username = strings.TrimSpace(connection.Username)
	return connection
}

func validateDataSourceConnection(connection bi.Connection) error {
	if err := dbconn.ValidateConfig(sourceConnectionConfig(connection, bi.SourceTypeMySQL)); err != nil {
		return badRequestError(err.Error())
	}
	return nil
}

func sourceConnectionConfig(connection bi.Connection, sourceType string) dbconn.Config {
	return dbconn.Config{
		Type:     sourceType,
		Host:     connection.Host,
		Port:     connection.Port,
		Database: connection.Database,
		Username: connection.Username,
		Password: connection.Password,
	}
}

// sourceExecutor 封装一个外部数据源连接与方言。
type sourceExecutor struct {
	db      *sql.DB
	dialect string
}

func (e *sourceExecutor) Close() error {
	if e == nil || e.db == nil {
		return nil
	}
	return e.db.Close()
}

// openSourceExecutor 按数据源类型建立外部数据库连接。
func openSourceExecutor(sourceType string, connection bi.Connection) (*sourceExecutor, error) {
	connection = normalizeDataSourceConnection(connection)
	sourceType = normalizeSourceType(sourceType)
	if sourceType != bi.SourceTypeMySQL && sourceType != bi.SourceTypePostgreSQL {
		return nil, badRequestError("暂不支持的数据源类型: " + sourceType)
	}
	if err := validateDataSourceConnection(connection); err != nil {
		return nil, err
	}
	db, err := dbconn.Open(sourceConnectionConfig(connection, sourceType))
	if err != nil {
		return nil, badRequestError(err.Error())
	}
	return &sourceExecutor{db: db, dialect: sourceType}, nil
}

// probeConnection 执行 SELECT 1 验证连接可用。
func (e *sourceExecutor) probeConnection(ctx context.Context) error {
	return dbconn.Probe(ctx, e.db)
}

// queryRows 执行只读查询并最多返回 maxResultRows 行。
func (e *sourceExecutor) queryRows(ctx context.Context, sqlText string, args []any) ([]string, [][]any, error) {
	if err := assertSelectOnly(sqlText); err != nil {
		return nil, nil, err
	}
	queryCtx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	rows, err := e.db.QueryContext(queryCtx, sqlText, args...)
	if err != nil {
		return nil, nil, badRequestError("查询执行失败: " + err.Error())
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, nil, badRequestError("读取查询列失败: " + err.Error())
	}
	results := make([][]any, 0)
	for rows.Next() {
		if len(results) >= maxResultRows {
			return nil, nil, badRequestError(fmt.Sprintf("查询结果超过 %d 行上限", maxResultRows))
		}
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for index := range values {
			pointers[index] = &values[index]
		}
		if err = rows.Scan(pointers...); err != nil {
			return nil, nil, badRequestError("读取查询结果失败: " + err.Error())
		}
		row := make([]any, len(values))
		copy(row, values)
		results = append(results, row)
	}
	if err = rows.Err(); err != nil {
		return nil, nil, badRequestError("查询执行失败: " + err.Error())
	}
	return columns, results, nil
}

// loadSchemaTables 按方言读取外部数据源的表结构。
func (e *sourceExecutor) loadSchemaTables(ctx context.Context) ([]bi.TableInfo, error) {
	tables, err := dbconn.LoadSchema(ctx, e.db, e.dialect)
	if err != nil {
		return nil, badRequestError(err.Error())
	}
	result := make([]bi.TableInfo, 0, len(tables))
	for _, table := range tables {
		columns := make([]bi.ColumnInfo, 0, len(table.Columns))
		for _, column := range table.Columns {
			columns = append(columns, bi.ColumnInfo{
				Name:         column.Name,
				Type:         column.Type,
				Comment:      column.Comment,
				IsPrimaryKey: column.IsPrimaryKey,
			})
		}
		result = append(result, bi.TableInfo{Name: table.Name, Comment: table.Comment, Columns: columns})
	}
	return result, nil
}
