package datascope

import (
	"context"
	"errors"
	"regexp"

	"github.com/gogf/gf/v2/frame/g"
)

type ColumnMeta struct {
	Column   string `json:"column"`
	Label    string `json:"label"`
	DataType string `json:"dataType"`
}

type ResourceMeta struct {
	Table   string       `json:"table"`
	Label   string       `json:"label"`
	PK      string       `json:"pk"`
	Columns []ColumnMeta `json:"columns"`
}

var (
	identPattern    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)
	errInvalidIdent = errors.New("非法表名/列名")
)

func Resources(ctx context.Context) ([]ResourceMeta, error) {
	records, err := g.DB().GetAll(ctx, `
		select table_name as table_name, table_comment as table_comment
		  from information_schema.tables
		 where table_schema = database()
		   and table_type = 'BASE TABLE'
		   and table_name not like 'sys\_%'
		 order by table_name`)
	if err != nil {
		return nil, err
	}
	out := make([]ResourceMeta, 0, len(records))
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
		 where table_schema = database() and table_name = ?
		 order by ordinal_position`, table)
	if err != nil {
		return ResourceMeta{}, err
	}
	meta := ResourceMeta{Table: table, Label: table, Columns: make([]ColumnMeta, 0, len(records))}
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
