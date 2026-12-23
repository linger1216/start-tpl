package bi

import (
	"strconv"
	"strings"
)

// datasetDialect 抽象内置数据集查询所需的最小数据库方言能力。
// 当前实现 MySQL 与 PostgreSQL;达梦等后续数据库通过新增实现接入。
type datasetDialect interface {
	EngineName() string
	QuoteIdentifier(name string) string
	Placeholder(index int) string
	RawTextExpression(key string) (string, error)
	SubjectTextExpression(key string) (string, error)
	NumericExpression(expression string) string
	DateTimeExpression(expression string) string
	LimitClause(limit int) string
}

// datasetDialectFor 按数据库引擎返回内置数据集方言实现。
func datasetDialectFor(engine string) (datasetDialect, error) {
	normalized := strings.ToLower(strings.TrimSpace(engine))
	switch normalized {
	case SourceTypeMySQL:
		return mysqlDatasetDialect{}, nil
	case SourceTypePostgreSQL, "postgres", "pgsql":
		return postgresDatasetDialect{}, nil
	default:
		return nil, badRequestError("暂不支持的数据库方言: " + engine + "(当前仅支持 mysql / postgresql)")
	}
}

func datasetPlaceholder(engine string, index int) string {
	if index < 1 {
		index = 1
	}
	if engine == SourceTypePostgreSQL {
		return "$" + strconv.Itoa(index)
	}
	return "?"
}

// escapeMySQLJSONPathKey 把 key 转义为 JSON path 双引号成员名内部内容。
// 结果随后还要再经过 MySQL 字符串字面量转义,避免反斜杠被 SQL 解析器吞掉。
func escapeMySQLJSONPathKey(key string) (string, error) {
	if strings.ContainsRune(key, '\x00') {
		return "", badRequestError("字段名包含非法空字符")
	}
	var builder strings.Builder
	builder.Grow(len(key))
	for _, character := range key {
		switch character {
		case '\\':
			builder.WriteString(`\\`)
		case '"':
			builder.WriteString(`\"`)
		case '\b':
			builder.WriteString(`\b`)
		case '\f':
			builder.WriteString(`\f`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if character < 0x20 {
				return "", badRequestError("字段名包含不可控字符: " + key)
			}
			builder.WriteRune(character)
		}
	}
	return builder.String(), nil
}

// escapeMySQLStringLiteral 转义 MySQL 单引号字符串字面量内容。
func escapeMySQLStringLiteral(value string) string {
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(escaped, `'`, `''`)
}

// escapePostgresStringLiteral 转义 PostgreSQL 标准字符串字面量内容。
func escapePostgresStringLiteral(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func quoteDatasetIdentifier(engine, name string) string {
	if engine == SourceTypePostgreSQL {
		return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func buildMySQLJSONPath(key, suffix string) (string, error) {
	escapedKey, err := escapeMySQLJSONPathKey(key)
	if err != nil {
		return "", err
	}
	return `$."` + escapedKey + `"` + suffix, nil
}

func wrapMySQLJSONPath(path string) string {
	literal := escapeMySQLStringLiteral(path)
	return "JSON_UNQUOTE(JSON_EXTRACT(main.attrs_json, '" + literal + "'))"
}

type mysqlDatasetDialect struct{}

func (mysqlDatasetDialect) EngineName() string {
	return SourceTypeMySQL
}

func (mysqlDatasetDialect) QuoteIdentifier(name string) string {
	return quoteDatasetIdentifier(SourceTypeMySQL, name)
}

func (mysqlDatasetDialect) Placeholder(index int) string {
	return datasetPlaceholder(SourceTypeMySQL, index)
}

func (mysqlDatasetDialect) RawTextExpression(key string) (string, error) {
	path, err := buildMySQLJSONPath(key, "")
	if err != nil {
		return "", err
	}
	return wrapMySQLJSONPath(path), nil
}

func (mysqlDatasetDialect) SubjectTextExpression(key string) (string, error) {
	path, err := buildMySQLJSONPath(key, ".value")
	if err != nil {
		return "", err
	}
	return wrapMySQLJSONPath(path), nil
}

func (mysqlDatasetDialect) NumericExpression(expression string) string {
	return "CAST(" + expression + " AS DECIMAL(24,6))"
}

func (mysqlDatasetDialect) DateTimeExpression(expression string) string {
	return "CAST(" + expression + " AS DATETIME)"
}

func (mysqlDatasetDialect) LimitClause(limit int) string {
	if limit <= 0 {
		return ""
	}
	return "LIMIT " + strconv.Itoa(limit)
}

type postgresDatasetDialect struct{}

func (postgresDatasetDialect) EngineName() string {
	return SourceTypePostgreSQL
}

func (postgresDatasetDialect) QuoteIdentifier(name string) string {
	return quoteDatasetIdentifier(SourceTypePostgreSQL, name)
}

func (postgresDatasetDialect) Placeholder(index int) string {
	return datasetPlaceholder(SourceTypePostgreSQL, index)
}

func (postgresDatasetDialect) RawTextExpression(key string) (string, error) {
	if strings.ContainsRune(key, '\x00') {
		return "", badRequestError("字段名包含非法空字符")
	}
	return "main.attrs_json ->> '" + escapePostgresStringLiteral(key) + "'", nil
}

func (postgresDatasetDialect) SubjectTextExpression(key string) (string, error) {
	if strings.ContainsRune(key, '\x00') {
		return "", badRequestError("字段名包含非法空字符")
	}
	literal := "'" + escapePostgresStringLiteral(key) + "'"
	return "main.attrs_json -> " + literal + " ->> 'value'", nil
}

func (postgresDatasetDialect) NumericExpression(expression string) string {
	return "(" + expression + ")::numeric"
}

func (postgresDatasetDialect) DateTimeExpression(expression string) string {
	return "(" + expression + ")::timestamp"
}

func (postgresDatasetDialect) LimitClause(limit int) string {
	if limit <= 0 {
		return ""
	}
	return "LIMIT " + strconv.Itoa(limit)
}
