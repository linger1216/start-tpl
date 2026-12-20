// Package migrations 内嵌并执行 MySQL 迁移脚本。
package migrations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

//go:embed mysql/*.sql
var files embed.FS

// Apply 按文件名顺序执行尚未应用的迁移，并在 schema_migrations 中登记版本。
func Apply(ctx context.Context) error {
	if _, err := g.DB().Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version varchar(255) NOT NULL PRIMARY KEY,
		applied_at datetime NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return err
	}
	applied := map[string]bool{}
	rows, err := g.DB().GetAll(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return err
	}
	for _, row := range rows {
		applied[row["version"].String()] = true
	}
	entries, err := fs.Glob(files, "mysql/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(entries)
	for _, path := range entries {
		version := strings.TrimPrefix(path, "mysql/")
		if applied[version] {
			continue
		}
		content, err := files.ReadFile(path)
		if err != nil {
			return err
		}
		for _, statement := range SplitSQL(string(content)) {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err = g.DB().Exec(ctx, statement); err != nil {
				return fmt.Errorf("迁移 %s 执行失败: %w", version, err)
			}
		}
		if _, err = g.DB().Exec(ctx,
			"INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
			return err
		}
	}
	return nil
}

// SplitSQL 按分号拆分 SQL，忽略注释并正确跳过字符串与反引号中的分号。
func SplitSQL(sql string) []string {
	var statements []string
	var current strings.Builder
	inSingle, inDouble, inBacktick := false, false, false
	inLineComment, inBlockComment := false, false
	runes := []rune(sql)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		if inLineComment {
			if ch == '\n' {
				inLineComment = false
				current.WriteRune(ch)
			}
			continue
		}
		if inBlockComment {
			if ch == '*' && next == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if !inSingle && !inDouble && !inBacktick {
			if ch == '-' && next == '-' {
				inLineComment = true
				i++
				continue
			}
			if ch == '#' {
				inLineComment = true
				continue
			}
			if ch == '/' && next == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		if ch == '\\' && (inSingle || inDouble) {
			current.WriteRune(ch)
			if i+1 < len(runes) {
				i++
				current.WriteRune(runes[i])
			}
			continue
		}
		if ch == '\'' && !inDouble && !inBacktick {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle && !inBacktick {
			inDouble = !inDouble
		} else if ch == '`' && !inSingle && !inDouble {
			inBacktick = !inBacktick
		}
		if ch == ';' && !inSingle && !inDouble && !inBacktick {
			if strings.TrimSpace(current.String()) != "" {
				statements = append(statements, strings.TrimSpace(current.String()))
			}
			current.Reset()
			continue
		}
		current.WriteRune(ch)
	}
	if strings.TrimSpace(current.String()) != "" {
		statements = append(statements, strings.TrimSpace(current.String()))
	}
	return statements
}
