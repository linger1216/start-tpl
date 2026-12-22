// Package dbconn 提供外部数据库(MySQL / PostgreSQL)的共享连接、探测与表结构读取能力。
package dbconn

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	EngineMySQL      = "mysql"
	EnginePostgreSQL = "postgresql"
)

const (
	// ProbeTimeout 是连接探测的超时时间。
	ProbeTimeout = 10 * time.Second
	// QueryTimeout 是单次查询/结构读取的超时时间。
	QueryTimeout = 15 * time.Second
)

// Config 是一个外部数据库连接配置。
type Config struct {
	Type     string
	Host     string
	Port     int
	Database string
	Username string
	Password string
}

// Column 是表的一列信息。
type Column struct {
	Name         string
	Type         string
	Comment      string
	IsPrimaryKey bool
}

// Table 是一张表及其列信息。
type Table struct {
	Name    string
	Comment string
	Columns []Column
}

// NormalizeEngine 归一化数据库引擎名;空值按 MySQL 处理。
func NormalizeEngine(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "", EngineMySQL:
		return EngineMySQL
	case EnginePostgreSQL, "postgres", "pgsql":
		return EnginePostgreSQL
	default:
		return normalized
	}
}

// NormalizeConfig 清洗连接配置的字符串字段与引擎名。
func NormalizeConfig(config Config) Config {
	config.Type = NormalizeEngine(config.Type)
	config.Host = strings.TrimSpace(config.Host)
	config.Database = strings.TrimSpace(config.Database)
	config.Username = strings.TrimSpace(config.Username)
	return config
}

// ValidateConfig 校验连接配置是否完整可用。
func ValidateConfig(config Config) error {
	normalized := NormalizeConfig(config)
	if normalized.Type != EngineMySQL && normalized.Type != EnginePostgreSQL {
		return errors.New("暂不支持的数据源类型: " + strings.TrimSpace(config.Type))
	}
	if normalized.Host == "" {
		return errors.New("数据库主机不能为空")
	}
	if normalized.Port < 1 || normalized.Port > 65535 {
		return errors.New("数据库端口必须在 1-65535 之间")
	}
	if normalized.Database == "" {
		return errors.New("数据库名不能为空")
	}
	if normalized.Username == "" {
		return errors.New("数据库用户名不能为空")
	}
	return nil
}

// Open 按引擎建立 database/sql 连接,连接参数包含连接/读写超时。
func Open(config Config) (*sql.DB, error) {
	normalized := NormalizeConfig(config)
	if err := ValidateConfig(normalized); err != nil {
		return nil, err
	}
	switch normalized.Type {
	case EngineMySQL:
		driverConfig := mysqlDriver.NewConfig()
		driverConfig.User = normalized.Username
		driverConfig.Passwd = normalized.Password
		driverConfig.Net = "tcp"
		driverConfig.Addr = net.JoinHostPort(normalized.Host, strconv.Itoa(normalized.Port))
		driverConfig.DBName = normalized.Database
		driverConfig.ParseTime = true
		driverConfig.Timeout = ProbeTimeout
		driverConfig.ReadTimeout = QueryTimeout
		driverConfig.WriteTimeout = QueryTimeout
		driverConfig.AllowNativePasswords = true
		db, err := sql.Open("mysql", driverConfig.FormatDSN())
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(2)
		return db, nil
	case EnginePostgreSQL:
		target := url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(normalized.Username, normalized.Password),
			Host:   net.JoinHostPort(normalized.Host, strconv.Itoa(normalized.Port)),
			Path:   "/" + normalized.Database,
		}
		query := target.Query()
		query.Set("sslmode", "disable")
		query.Set("connect_timeout", strconv.Itoa(int(ProbeTimeout/time.Second)))
		target.RawQuery = query.Encode()
		db, err := sql.Open("pgx", target.String())
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(2)
		return db, nil
	default:
		return nil, errors.New("暂不支持的数据源类型: " + normalized.Type)
	}
}

// Probe 执行 SELECT 1 验证连接可用,默认 10s 超时。
func Probe(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("数据库连接为空")
	}
	probeCtx, cancel := context.WithTimeout(ctx, ProbeTimeout)
	defer cancel()
	var value int
	return db.QueryRowContext(probeCtx, "SELECT 1").Scan(&value)
}

// QuoteIdentifier 按引擎给标识符加引号。
func QuoteIdentifier(engine, name string) string {
	if NormalizeEngine(engine) == EnginePostgreSQL {
		return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// Placeholder 返回指定位置(从 1 开始)的参数占位符。
func Placeholder(engine string, index int) string {
	if NormalizeEngine(engine) == EnginePostgreSQL {
		if index < 1 {
			index = 1
		}
		return "$" + strconv.Itoa(index)
	}
	return "?"
}

// LoadSchema 读取 MySQL / PostgreSQL 当前库(schema)的表、列、注释与主键。
func LoadSchema(ctx context.Context, db *sql.DB, engine string) ([]Table, error) {
	queryCtx, cancel := context.WithTimeout(ctx, QueryTimeout)
	defer cancel()
	switch NormalizeEngine(engine) {
	case EngineMySQL:
		return loadMySQLSchema(queryCtx, db)
	case EnginePostgreSQL:
		return loadPostgresSchema(queryCtx, db)
	default:
		return nil, errors.New("暂不支持的数据源类型: " + NormalizeEngine(engine))
	}
}

func loadMySQLSchema(ctx context.Context, db *sql.DB) ([]Table, error) {
	tableRows, err := db.QueryContext(ctx, `
SELECT table_name AS table_name, table_comment AS table_comment
FROM information_schema.tables
WHERE table_schema = DATABASE() AND table_type = 'BASE TABLE'
ORDER BY table_name`)
	if err != nil {
		return nil, errors.New("读取数据源表失败: " + err.Error())
	}
	tables := make([]Table, 0)
	tableIndex := map[string]int{}
	for tableRows.Next() {
		var name, comment string
		if err = tableRows.Scan(&name, &comment); err != nil {
			_ = tableRows.Close()
			return nil, errors.New("读取数据源表失败: " + err.Error())
		}
		tableIndex[name] = len(tables)
		tables = append(tables, Table{Name: name, Comment: comment, Columns: []Column{}})
	}
	if err = tableRows.Err(); err != nil {
		_ = tableRows.Close()
		return nil, errors.New("读取数据源表失败: " + err.Error())
	}
	_ = tableRows.Close()

	columnRows, err := db.QueryContext(ctx, `
SELECT table_name AS table_name, column_name AS column_name, column_type AS column_type,
       column_comment AS column_comment, column_key AS column_key
FROM information_schema.columns
WHERE table_schema = DATABASE()
ORDER BY table_name, ordinal_position`)
	if err != nil {
		return nil, errors.New("读取数据源列失败: " + err.Error())
	}
	defer columnRows.Close()
	for columnRows.Next() {
		var tableName, columnName, columnType, columnComment, columnKey string
		if err = columnRows.Scan(&tableName, &columnName, &columnType, &columnComment, &columnKey); err != nil {
			return nil, errors.New("读取数据源列失败: " + err.Error())
		}
		index, found := tableIndex[tableName]
		if !found {
			continue
		}
		tables[index].Columns = append(tables[index].Columns, Column{
			Name:         columnName,
			Type:         columnType,
			Comment:      columnComment,
			IsPrimaryKey: strings.EqualFold(columnKey, "PRI"),
		})
	}
	if err = columnRows.Err(); err != nil {
		return nil, errors.New("读取数据源列失败: " + err.Error())
	}
	return tables, nil
}

func loadPostgresSchema(ctx context.Context, db *sql.DB) ([]Table, error) {
	tableRows, err := db.QueryContext(ctx, `
SELECT c.relname AS table_name, COALESCE(obj_description(c.oid, 'pg_class'), '') AS table_comment
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p')
ORDER BY c.relname`)
	if err != nil {
		return nil, errors.New("读取数据源表失败: " + err.Error())
	}
	tables := make([]Table, 0)
	tableIndex := map[string]int{}
	for tableRows.Next() {
		var name, comment string
		if err = tableRows.Scan(&name, &comment); err != nil {
			_ = tableRows.Close()
			return nil, errors.New("读取数据源表失败: " + err.Error())
		}
		tableIndex[name] = len(tables)
		tables = append(tables, Table{Name: name, Comment: comment, Columns: []Column{}})
	}
	if err = tableRows.Err(); err != nil {
		_ = tableRows.Close()
		return nil, errors.New("读取数据源表失败: " + err.Error())
	}
	_ = tableRows.Close()

	columnRows, err := db.QueryContext(ctx, `
SELECT c.relname AS table_name,
       a.attname AS column_name,
       format_type(a.atttypid, a.atttypmod) AS column_type,
       COALESCE(col_description(c.oid, a.attnum), '') AS column_comment,
       EXISTS (
         SELECT 1 FROM pg_index i
         WHERE i.indrelid = c.oid AND i.indisprimary AND a.attnum = ANY(i.indkey)
       ) AS is_primary
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
JOIN pg_attribute a ON a.attrelid = c.oid
WHERE n.nspname = current_schema() AND c.relkind IN ('r', 'p') AND a.attnum > 0 AND NOT a.attisdropped
ORDER BY c.relname, a.attnum`)
	if err != nil {
		return nil, errors.New("读取数据源列失败: " + err.Error())
	}
	defer columnRows.Close()
	for columnRows.Next() {
		var tableName, columnName, columnType, columnComment string
		var isPrimary bool
		if err = columnRows.Scan(&tableName, &columnName, &columnType, &columnComment, &isPrimary); err != nil {
			return nil, errors.New("读取数据源列失败: " + err.Error())
		}
		index, found := tableIndex[tableName]
		if !found {
			continue
		}
		tables[index].Columns = append(tables[index].Columns, Column{
			Name:         columnName,
			Type:         columnType,
			Comment:      columnComment,
			IsPrimaryKey: isPrimary,
		})
	}
	if err = columnRows.Err(); err != nil {
		return nil, errors.New("读取数据源列失败: " + err.Error())
	}
	return tables, nil
}

// TableColumns 读取一张表的列名(按列顺序),供数据系统探测数据源用。
func TableColumns(ctx context.Context, db *sql.DB, engine, table string) ([]string, error) {
	queryCtx, cancel := context.WithTimeout(ctx, QueryTimeout)
	defer cancel()
	table = strings.TrimSpace(table)
	var rows *sql.Rows
	var err error
	switch NormalizeEngine(engine) {
	case EngineMySQL:
		rows, err = db.QueryContext(queryCtx, `
SELECT column_name
FROM information_schema.columns
WHERE table_schema = DATABASE() AND table_name = ?
ORDER BY ordinal_position`, table)
	case EnginePostgreSQL:
		rows, err = db.QueryContext(queryCtx, `
SELECT column_name
FROM information_schema.columns
WHERE table_schema = current_schema() AND table_name = $1
ORDER BY ordinal_position`, table)
	default:
		return nil, errors.New("暂不支持的数据源类型: " + NormalizeEngine(engine))
	}
	if err != nil {
		return nil, errors.New("读取表结构失败: " + err.Error())
	}
	defer rows.Close()
	columns := make([]string, 0)
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			return nil, errors.New("读取表结构失败: " + err.Error())
		}
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			columns = append(columns, trimmed)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, errors.New("读取表结构失败: " + err.Error())
	}
	return columns, nil
}
