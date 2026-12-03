package datascope

import (
	"context"
	"errors"
	"regexp"

	"github.com/gogf/gf/v2/frame/g"
)

// ColumnMeta 描述可用于配置规则的数据库列。
type ColumnMeta struct {
	Column   string `json:"column"`   // 数据库列名
	Label    string `json:"label"`    // 用于界面显示的名称
	DataType string `json:"dataType"` // 数据库列类型
}

// ResourceMeta 汇总业务表的名称、主键和可用列。
type ResourceMeta struct {
	Table   string       `json:"table"`   // 资源对应的数据库表名
	Label   string       `json:"label"`   // 用于界面显示的名称
	PK      string       `json:"pk"`      // 资源表的主键列名
	Columns []ColumnMeta `json:"columns"` // 资源中可用的列
}

var (
	identPattern    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
	errInvalidIdent = errors.New("非法表名/列名")
)

// 资源列表和预览使用相同的业务表范围。
const businessTableFilter = `table_schema = database() and table_type = 'BASE TABLE' and lower(left(table_name, 4)) <> 'sys_'`

func Resources(ctx context.Context) ([]ResourceMeta, error) {
	records, err := g.DB().GetAll(ctx, `
		select table_name as table_name, table_comment as table_comment
		  from information_schema.tables
		 where `+businessTableFilter+`
		 order by table_name`)
	if err != nil {
		return nil, err
	}
	out := make([]ResourceMeta, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		table := record["table_name"].String()
		meta, err := resourceMeta(ctx, table)
		if err != nil {
			continue
		}
		if label := record["table_comment"].String(); label != "" {
			meta.Label = label
		}
		out = append(out, meta)
	}
	return out, nil
}

func resourceMeta(ctx context.Context, table string) (ResourceMeta, error) {
	if !identPattern.MatchString(table) {
		return ResourceMeta{}, errInvalidIdent
	}
	records, err := g.DB().GetAll(ctx, `
		select column_name as column_name, column_comment as column_comment,
		       data_type as data_type, column_key as column_key
		  from information_schema.columns
		 where table_schema = database() and binary table_name = ?
		   and extra not like '%INVISIBLE%'
		 order by ordinal_position`, table)
	if err != nil {
		return ResourceMeta{}, err
	}
	if len(records) == 0 {
		return ResourceMeta{}, errors.New("资源表不可用")
	}
	meta := ResourceMeta{Table: table, Label: table, Columns: make([]ColumnMeta, 0, len(records))}
	// 逐项处理查询结果。
	for _, record := range records {
		column := ColumnMeta{
			Column:   record["column_name"].String(),
			Label:    record["column_comment"].String(),
			DataType: record["data_type"].String(),
		}
		if column.Label == "" {
			column.Label = column.Column
		}
		if record["column_key"].String() == "PRI" {
			meta.PK = column.Column
		}
		meta.Columns = append(meta.Columns, column)
	}
	return meta, nil
}
