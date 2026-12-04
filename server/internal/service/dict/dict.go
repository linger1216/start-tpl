// Package dict 实现字典的定义与字典项维护。
package dict

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type Item struct {
	Label string `json:"label"` // 用于界面显示的名称
	Value string `json:"value"` // 与标识对应的值
}

type OptionRef struct {
	Code string
	Name string // 显示名称
}

// ReportOption 是填报模板可引用的启用字典及其显示名称。
type ReportOption struct {
	Code   string
	Name   string
	Labels []string
}

type Row struct {
	entity.SysDict
	Items []Item // 当前结果中的条目
}

type ImportFeedback struct {
	Index   int    `json:"index"`   // 原始数据中的行序号
	Message string `json:"message"` // 提供给调用方的处理说明
}

type ImportResult struct {
	Total      int              `json:"total"`      // 总数量
	Created    int              `json:"created"`    // 成功创建的数量
	Errors     []ImportFeedback `json:"errors"`     // 处理失败的行及原因
	Duplicates []ImportFeedback `json:"duplicates"` // 因重复而跳过的行
}

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func List(ctx context.Context) ([]Row, error) {
	cols := dao.SysDict.Columns()
	records, err := dao.SysDict.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Code).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysDict
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{SysDict: row, Items: decodeItems(row.Items)})
	}
	return rows, nil
}

// Options 返回可用于参数枚举引用的字典(code/name)。
func Options(ctx context.Context) ([]OptionRef, error) {
	cols := dao.SysDict.Columns()
	records, err := dao.SysDict.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Code).Fields(cols.Code, cols.Name).All()
	if err != nil {
		return nil, err
	}
	rows := make([]OptionRef, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		rows = append(rows, OptionRef{Code: record[cols.Code].String(), Name: record[cols.Name].String()})
	}
	return rows, nil
}

// ReportOptions 返回启用字典的 code / name / 字典项显示名称,按编码升序。
func ReportOptions(ctx context.Context) ([]ReportOption, error) {
	cols := dao.SysDict.Columns()
	records, err := dao.SysDict.Ctx(ctx).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		Fields(cols.Code, cols.Name, cols.Items).
		OrderAsc(cols.Code).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]ReportOption, 0, len(records))
	for _, record := range records {
		items := decodeItems(record[cols.Items].String())
		labels := make([]string, 0, len(items))
		for _, item := range items {
			labels = append(labels, item.Label)
		}
		rows = append(rows, ReportOption{
			Code: record[cols.Code].String(), Name: record[cols.Name].String(), Labels: labels,
		})
	}
	return rows, nil
}

// ByCode 按编码读取启用中的字典(供跨页面下拉引用)。
func ByCode(ctx context.Context, code string) (*Row, error) {
	cols := dao.SysDict.Columns()
	record, err := dao.SysDict.Ctx(ctx).
		Where(cols.Code, code).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典不存在或已停用")
	}
	var row entity.SysDict
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &Row{SysDict: row, Items: decodeItems(row.Items)}, nil
}

func Create(ctx context.Context, code, name string, items []Item, remark *string, status int, actorID string) (*entity.SysDict, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	name = strings.TrimSpace(name)
	if err := validateDict(code, name, items); err != nil {
		return nil, err
	}
	if err := assertCodeFree(ctx, code, ""); err != nil {
		return nil, err
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	body, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	id := ids.New()
	if _, err = dao.SysDict.Ctx(ctx).Data(do.SysDict{
		Id:        id,
		Code:      code,
		Name:      name,
		Items:     string(body),
		Remark:    convert.NullableString(remark),
		Status:    status,
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert(); err != nil {
		return nil, err
	}
	return getAlive(ctx, id)
}

func Update(ctx context.Context, code, name string, items []Item, remark *string, status int, actorID string) (*entity.SysDict, error) {
	current, err := getAliveByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if err = validateDict(current.Code, name, items); err != nil {
		return nil, err
	}
	if status != 0 && status != 1 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	body, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	cols := dao.SysDict.Columns()
	_, err = dao.SysDict.Ctx(ctx).Where(cols.Id, current.Id).Data(do.SysDict{
		Name:      name,
		Items:     string(body),
		Remark:    convert.NullableString(remark),
		Status:    status,
		UpdatedBy: convert.NullableActor(actorID),
	}).Update()
	if err != nil {
		return nil, err
	}
	return getAliveByCode(ctx, code)
}

func Remove(ctx context.Context, codes []string, actorID string) (int, error) {
	codes = dedupe(codes)
	if len(codes) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个字典")
	}
	if len(codes) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 个字典")
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysDict.Columns()
		// 逐项处理codes。
		for _, code := range codes {
			record, err := dao.SysDict.Ctx(ctx).TX(tx).Where(cols.Code, code).WhereNull(cols.DeletedAt).One()
			if err != nil {
				return err
			}
			if record.IsEmpty() {
				return gerror.NewCode(consts.CodeNotFound, "有字典不存在(可能已被删除)")
			}
			var row entity.SysDict
			if err = record.Struct(&row); err != nil {
				return err
			}
			if _, err = dao.SysDict.Ctx(ctx).TX(tx).Where(cols.Id, row.Id).Data(do.SysDict{
				DeletedAt: gtime.Now(),
				UpdatedBy: convert.NullableActor(actorID),
				Code:      softdelete.Tombstone(row.Code, row.Id, 64),
			}).Update(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(codes), nil
}

// Import 按 code 聚合并入字典项;已有 value 跳过,不覆盖。
func Import(ctx context.Context, rows []map[string]string, actorID string) (*ImportResult, error) {
	if len(rows) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "没有可导入的行")
	}
	if len(rows) > 2000 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "一次最多导入 2000 行")
	}
	result := &ImportResult{Total: len(rows), Errors: []ImportFeedback{}, Duplicates: []ImportFeedback{}}
	existing, err := dictsByCode(ctx)
	if err != nil {
		return nil, err
	}

	type group struct {
		name   string
		remark string
		items  []Item
		seen   map[string]bool
		index  int
	}
	groups := make(map[string]*group)
	order := make([]string, 0)

	// 逐项处理结果行。
	for index, row := range rows {
		code := strings.ToLower(strings.TrimSpace(row["code"]))
		label := strings.TrimSpace(row["label"])
		value := strings.TrimSpace(row["value"])
		if !codePattern.MatchString(code) || len(code) > 64 {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: "字典编码不合法"})
			continue
		}
		if label == "" || value == "" {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: "字典项名称 / 取值不能为空"})
			continue
		}
		current := groups[code]
		if current == nil {
			current = &group{name: strings.TrimSpace(row["name"]), remark: strings.TrimSpace(row["remark"]), seen: map[string]bool{}, index: index}
			if row := existing[code]; row != nil {
				if current.name == "" {
					current.name = row.Name
				}
				for _, item := range decodeItems(row.Items) {
					current.items = append(current.items, item)
					current.seen[item.Value] = true
				}
			}
			if current.name == "" {
				current.name = code
			}
			groups[code] = current
			order = append(order, code)
		}
		if current.seen[value] {
			result.Duplicates = append(result.Duplicates, ImportFeedback{Index: index, Message: "字典「" + code + "」里已存在取值「" + value + "」,已跳过"})
			continue
		}
		current.seen[value] = true
		current.items = append(current.items, Item{Label: label, Value: value})
	}

	// 逐项处理order。
	for _, code := range order {
		group := groups[code]
		if len(group.items) > 200 {
			result.Errors = append(result.Errors, ImportFeedback{Index: group.index, Message: "字典「" + code + "」超过 200 项"})
			continue
		}
		row := existing[code]
		if row == nil {
			if _, err = Create(ctx, code, group.name, group.items, ptr(group.remark), 1, actorID); err != nil {
				result.Errors = append(result.Errors, ImportFeedback{Index: group.index, Message: err.Error()})
				continue
			}
		} else {
			if _, err = Update(ctx, row.Code, group.name, group.items, ptr(group.remark), row.Status, actorID); err != nil {
				result.Errors = append(result.Errors, ImportFeedback{Index: group.index, Message: err.Error()})
				continue
			}
		}
		result.Created++
	}
	sort.Slice(result.Errors, func(i, j int) bool { return result.Errors[i].Index < result.Errors[j].Index })
	sort.Slice(result.Duplicates, func(i, j int) bool { return result.Duplicates[i].Index < result.Duplicates[j].Index })
	return result, nil
}

func validateDict(code, name string, items []Item) error {
	if !codePattern.MatchString(code) || len(code) > 64 {
		return gerror.NewCode(consts.CodeBadRequest, "字典编码必须以小写字母开头,只含小写字母/数字/下划线,最长 64")
	}
	if name == "" {
		return gerror.NewCode(consts.CodeBadRequest, "字典名称不能为空")
	}
	if len([]rune(name)) > 32 {
		return gerror.NewCode(consts.CodeBadRequest, "字典名称不能超过 32 个字符")
	}
	if len(items) > 200 {
		return gerror.NewCode(consts.CodeBadRequest, "字典项最多 200 个")
	}
	seen := map[string]bool{}
	// 逐项处理条目。
	for _, item := range items {
		label := strings.TrimSpace(item.Label)
		value := strings.TrimSpace(item.Value)
		if label == "" || value == "" {
			return gerror.NewCode(consts.CodeBadRequest, "字典项名称和取值不能为空")
		}
		if seen[value] {
			return gerror.NewCodef(consts.CodeConflict, "字典项取值「%s」重复", value)
		}
		seen[value] = true
	}
	return nil
}

func assertCodeFree(ctx context.Context, code, exceptID string) error {
	cols := dao.SysDict.Columns()
	model := dao.SysDict.Ctx(ctx).Where(cols.Code, code).WhereNull(cols.DeletedAt)
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "字典编码「%s」已被占用", code)
	}
	return nil
}

func dictsByCode(ctx context.Context) (map[string]*entity.SysDict, error) {
	cols := dao.SysDict.Columns()
	records, err := dao.SysDict.Ctx(ctx).WhereNull(cols.DeletedAt).All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]*entity.SysDict, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysDict
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		out[row.Code] = &row
	}
	return out, nil
}

func getAliveByCode(ctx context.Context, code string) (*entity.SysDict, error) {
	cols := dao.SysDict.Columns()
	record, err := dao.SysDict.Ctx(ctx).Where(cols.Code, code).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典不存在(可能已被删除)")
	}
	var row entity.SysDict
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func getAlive(ctx context.Context, id string) (*entity.SysDict, error) {
	cols := dao.SysDict.Columns()
	record, err := dao.SysDict.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "字典不存在(可能已被删除)")
	}
	var row entity.SysDict
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func decodeItems(raw string) []Item {
	var items []Item
	if err := json.Unmarshal([]byte(raw), &items); err != nil || items == nil {
		return []Item{}
	}
	return items
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	// 逐项处理条目。
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func ptr(value string) *string {
	return &value
}
