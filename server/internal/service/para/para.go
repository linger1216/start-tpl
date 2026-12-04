// Package para 提供系统参数的按键读写与维护。
package para

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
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

const (
	TypeInt    = 1
	TypeBool   = 2
	TypeString = 3
	TypeJSON   = 4
	TypeEnum   = 5

	valueMax = 4000
)

var keyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.]*$`)

type Option struct {
	Label string `json:"label"` // 用于界面显示的名称
	Value string `json:"value"` // 与标识对应的值
}

type Options struct {
	Source string   `json:"source"`
	Values []Option `json:"values,omitempty"` // 参与条件匹配的值
	Code   string   `json:"code,omitempty"`
}

type Row struct {
	entity.SysPara
	Options *Options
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

func ByKey(ctx context.Context, key string) (string, error) {
	cols := dao.SysPara.Columns()
	value, err := dao.SysPara.Ctx(ctx).
		Where(cols.ParaKey, key).
		WhereNull(cols.DeletedAt).
		Value(cols.ParaValue)
	if err != nil || value.IsNil() {
		return "", err
	}
	return value.String(), nil
}

func List(ctx context.Context) ([]Row, error) {
	cols := dao.SysPara.Columns()
	records, err := dao.SysPara.Ctx(ctx).WhereNull(cols.DeletedAt).
		OrderAsc(cols.ParaGroup).OrderAsc(cols.ParaKey).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysPara
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{SysPara: row, Options: decodeOptions(row.ParaOptions)})
	}
	return rows, nil
}

// GetByKey 读取单个参数,供创建后返回完整资源。
func GetByKey(ctx context.Context, key string) (*Row, error) {
	cols := dao.SysPara.Columns()
	record, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "参数不存在")
	}
	var row entity.SysPara
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &Row{SysPara: row, Options: decodeOptions(row.ParaOptions)}, nil
}

func Create(ctx context.Context, key, value string, paraType int, group, remark string, status, editable int, options *Options, actorID string) error {
	key = strings.TrimSpace(key)
	if err := validateKey(key); err != nil {
		return err
	}
	normalized, allowed, err := validateOptions(ctx, paraType, options)
	if err != nil {
		return err
	}
	if err = validateValue(paraType, value); err != nil {
		return err
	}
	if allowed != nil && !contains(allowed, value) {
		return gerror.NewCode(consts.CodeBadRequest, "参数值不在枚举选项内")
	}
	optionJSON, err := encodeOptions(normalized)
	if err != nil {
		return err
	}
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	if editable != 0 && editable != 1 {
		return gerror.NewCode(consts.CodeBadRequest, "可编辑标记只能是 0 或 1")
	}
	cols := dao.SysPara.Columns()
	count, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "参数「%s」已存在", key)
	}
	_, err = dao.SysPara.Ctx(ctx).Data(do.SysPara{
		Id:          ids.New(),
		ParaKey:     key,
		ParaValue:   value,
		ParaType:    paraType,
		ParaGroup:   strings.TrimSpace(group),
		Status:      status,
		Remark:      strings.TrimSpace(remark),
		Editable:    editable,
		ParaOptions: optionJSON,
		CreatedBy:   convert.NullableActor(actorID),
		UpdatedBy:   convert.NullableActor(actorID),
	}).Insert()
	return err
}

// Update 更新参数;库中不存在时按页面偏好默认值创建(值更新不要求补齐其它字段)。
func Update(ctx context.Context, key, value string, paraType *int, group, remark *string, status, editable *int, options *Options, actorID string) error {
	key = strings.TrimSpace(key)
	if err := validateKey(key); err != nil {
		return err
	}
	cols := dao.SysPara.Columns()
	record, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		typ := TypeString
		if paraType != nil {
			typ = *paraType
		}
		if status != nil && *status != 0 && *status != 1 {
			return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
		}
		groupValue := "页面偏好"
		if group != nil && strings.TrimSpace(*group) != "" {
			groupValue = strings.TrimSpace(*group)
		}
		remarkValue := "页面偏好(自动创建)"
		if remark != nil && strings.TrimSpace(*remark) != "" {
			remarkValue = strings.TrimSpace(*remark)
		}
		statusValue, editableValue := 1, 1
		if status != nil {
			statusValue = *status
		}
		if editable != nil {
			editableValue = *editable
		}
		return Create(ctx, key, value, typ, groupValue, remarkValue, statusValue, editableValue, options, actorID)
	}
	var row entity.SysPara
	if err = record.Struct(&row); err != nil {
		return err
	}
	if row.Editable == 0 {
		return gerror.NewCode(consts.CodeForbidden, "内置参数不允许修改")
	}
	typ := row.ParaType
	if paraType != nil {
		typ = *paraType
	}
	normalized := decodeOptions(row.ParaOptions)
	if options != nil {
		normalized = options
	}
	// 改成非下拉类型时清空枚举配置。
	if paraType != nil && *paraType != TypeEnum {
		normalized = nil
	}
	normalized, allowed, err := validateOptions(ctx, typ, normalized)
	if err != nil {
		return err
	}
	if err = validateValue(typ, value); err != nil {
		return err
	}
	if allowed != nil && !contains(allowed, value) {
		return gerror.NewCode(consts.CodeBadRequest, "参数值不在枚举选项内")
	}
	optionJSON, err := encodeOptions(normalized)
	if err != nil {
		return err
	}
	data := do.SysPara{ParaValue: value, ParaType: typ, ParaOptions: optionJSON, UpdatedBy: convert.NullableActor(actorID)}
	if group != nil {
		data.ParaGroup = strings.TrimSpace(*group)
	}
	if remark != nil {
		data.Remark = strings.TrimSpace(*remark)
	}
	if status != nil {
		if *status != 0 && *status != 1 {
			return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
		}
		data.Status = *status
	}
	if editable != nil {
		if *editable != 0 && *editable != 1 {
			return gerror.NewCode(consts.CodeBadRequest, "可编辑标记只能是 0 或 1")
		}
		data.Editable = *editable
	}
	_, err = dao.SysPara.Ctx(ctx).Where(cols.Id, row.Id).Data(data).Update()
	return err
}

func Remove(ctx context.Context, keys []string, actorID string) (int, error) {
	keys = dedupe(keys)
	if len(keys) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个参数")
	}
	if len(keys) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 个参数")
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysPara.Columns()
		// 逐项处理keys。
		for _, key := range keys {
			record, err := dao.SysPara.Ctx(ctx).TX(tx).Where(cols.ParaKey, key).WhereNull(cols.DeletedAt).One()
			if err != nil {
				return err
			}
			if record.IsEmpty() {
				return gerror.NewCodef(consts.CodeNotFound, "参数「%s」不存在", key)
			}
			var row entity.SysPara
			if err = record.Struct(&row); err != nil {
				return err
			}
			if row.Editable == 0 {
				return gerror.NewCodef(consts.CodeForbidden, "内置参数「%s」不允许删除", key)
			}
			if _, err = dao.SysPara.Ctx(ctx).TX(tx).Where(cols.Id, row.Id).Data(do.SysPara{
				DeletedAt: gtime.Now(),
				UpdatedBy: convert.NullableActor(actorID),
				ParaKey:   softdelete.Tombstone(row.ParaKey, row.Id, 64),
			}).Update(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(keys), nil
}

func Import(ctx context.Context, rows []map[string]string, actorID string) (*ImportResult, error) {
	if len(rows) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "没有可导入的行")
	}
	if len(rows) > 2000 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "一次最多导入 2000 行")
	}
	result := &ImportResult{Total: len(rows), Errors: []ImportFeedback{}, Duplicates: []ImportFeedback{}}
	// 逐项处理结果行。
	for index, row := range rows {
		key := strings.TrimSpace(row["key"])
		value := row["value"]
		typ := parseType(row["type"])
		if err := validateKey(key); err != nil {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: err.Error()})
			continue
		}
		if err := validateValue(typ, value); err != nil {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: err.Error()})
			continue
		}
		group, remark := row["group"], row["remark"]
		status := 1
		if row["status"] != "" {
			if parsed, err := strconv.Atoi(row["status"]); err == nil && parsed == 0 {
				status = 0
			}
		}
		cols := dao.SysPara.Columns()
		record, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).WhereNull(cols.DeletedAt).One()
		if err != nil {
			return nil, err
		}
		if record.IsEmpty() {
			if err = Create(ctx, key, value, typ, group, remark, status, 1, nil, actorID); err != nil {
				result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: err.Error()})
				continue
			}
			result.Created++
			continue
		}
		var current entity.SysPara
		if err = record.Struct(&current); err != nil {
			return nil, err
		}
		if current.Editable == 0 {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: "内置参数不允许修改"})
			continue
		}
		if current.ParaValue == value && current.ParaType == typ && (group == "" || group == current.ParaGroup) && (remark == "" || remark == current.Remark) {
			result.Duplicates = append(result.Duplicates, ImportFeedback{Index: index, Message: "参数值与现有值相同,已跳过"})
			continue
		}
		if err = Update(ctx, key, value, &typ, nonEmptyPtr(group), nonEmptyPtr(remark), &status, nil, decodeOptions(current.ParaOptions), actorID); err != nil {
			result.Errors = append(result.Errors, ImportFeedback{Index: index, Message: err.Error()})
			continue
		}
		result.Created++
	}
	sort.Slice(result.Errors, func(i, j int) bool { return result.Errors[i].Index < result.Errors[j].Index })
	sort.Slice(result.Duplicates, func(i, j int) bool { return result.Duplicates[i].Index < result.Duplicates[j].Index })
	return result, nil
}

func validateOptions(ctx context.Context, paraType int, options *Options) (*Options, []string, error) {
	if paraType != TypeEnum {
		if options != nil && strings.TrimSpace(options.Source) != "" {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "只有下拉选项类型才能配置枚举")
		}
		return nil, nil, nil
	}
	if options == nil || strings.TrimSpace(options.Source) == "" {
		return nil, nil, gerror.NewCode(consts.CodeBadRequest, "下拉选项类型必须配置枚举来源")
	}
	normalized := &Options{Source: strings.TrimSpace(options.Source)}
	switch normalized.Source {
	case "custom":
		if len(options.Values) == 0 {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "自定义枚举至少需要一项")
		}
		seen := map[string]bool{}
		allowed := make([]string, 0, len(options.Values))
		// 逐项处理options.Values。
		for _, item := range options.Values {
			label, value := strings.TrimSpace(item.Label), strings.TrimSpace(item.Value)
			if label == "" || value == "" {
				return nil, nil, gerror.NewCode(consts.CodeBadRequest, "枚举项名称和取值不能为空")
			}
			if seen[value] {
				return nil, nil, gerror.NewCodef(consts.CodeConflict, "枚举取值「%s」重复", value)
			}
			if err := validateValue(paraType, value); err != nil {
				return nil, nil, err
			}
			seen[value] = true
			allowed = append(allowed, value)
			normalized.Values = append(normalized.Values, Option{Label: label, Value: value})
		}
		return normalized, allowed, nil
	case "dict":
		code := strings.TrimSpace(options.Code)
		if code == "" {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "引用字典时必须选择字典")
		}
		dictCols := dao.SysDict.Columns()
		record, err := dao.SysDict.Ctx(ctx).Where(dictCols.Code, code).WhereNull(dictCols.DeletedAt).One()
		if err != nil {
			return nil, nil, err
		}
		if record.IsEmpty() {
			return nil, nil, gerror.NewCode(consts.CodeNotFound, "引用的字典不存在")
		}
		var items []Option
		if err = json.Unmarshal([]byte(record[dictCols.Items].String()), &items); err != nil || len(items) == 0 {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "引用的字典没有可用选项")
		}
		allowed := make([]string, 0, len(items))
		// 逐项处理条目。
		for _, item := range items {
			if strings.TrimSpace(item.Value) == "" {
				continue
			}
			if err = validateValue(paraType, item.Value); err != nil {
				return nil, nil, err
			}
			allowed = append(allowed, item.Value)
		}
		if len(allowed) == 0 {
			return nil, nil, gerror.NewCode(consts.CodeBadRequest, "引用的字典没有可用选项")
		}
		normalized.Code = code
		return normalized, allowed, nil
	default:
		return nil, nil, gerror.NewCode(consts.CodeBadRequest, "枚举来源只能是 custom 或 dict")
	}
}

func encodeOptions(options *Options) (any, error) {
	if options == nil {
		return gdb.Raw("NULL"), nil
	}
	body, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	return string(body), nil
}

func decodeOptions(raw string) *Options {
	if strings.TrimSpace(raw) == "" || raw == "null" {
		return nil
	}
	var options Options
	if err := json.Unmarshal([]byte(raw), &options); err != nil {
		return nil
	}
	return &options
}

func contains(items []string, target string) bool {
	// 逐项处理条目。
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func validateKey(key string) error {
	if !keyPattern.MatchString(key) || len(key) > 64 {
		return gerror.NewCode(consts.CodeBadRequest, "参数名必须以字母开头,只含字母/数字/下划线/点,最长 64")
	}
	return nil
}

func validateValue(paraType int, value string) error {
	if len([]rune(value)) > valueMax {
		return gerror.NewCode(consts.CodeBadRequest, "参数值不能超过 4000 个字符")
	}
	switch paraType {
	case TypeInt:
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || number < 0 {
			return gerror.NewCode(consts.CodeBadRequest, "整数参数必须是非负整数")
		}
	case TypeBool:
		if value != "true" && value != "false" {
			return gerror.NewCode(consts.CodeBadRequest, "开关参数只能是 true / false")
		}
	case TypeString:
	case TypeJSON:
		if !json.Valid([]byte(value)) {
			return gerror.NewCode(consts.CodeBadRequest, "JSON 参数格式不正确")
		}
	case TypeEnum:
		if strings.TrimSpace(value) == "" {
			return gerror.NewCode(consts.CodeBadRequest, "下拉选项参数值不能为空")
		}
	default:
		return gerror.NewCode(consts.CodeBadRequest, "参数类型只能是 1-4")
	}
	return nil
}

func parseType(raw string) int {
	raw = strings.TrimSpace(raw)
	switch raw {
	case "1", "整数", "int":
		return TypeInt
	case "2", "开关", "bool":
		return TypeBool
	case "4", "JSON", "json":
		return TypeJSON
	case "5", "下拉选项", "枚举", "enum":
		return TypeEnum
	default:
		return TypeString
	}
}

func nonEmptyPtr(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(items))
	// 逐项处理条目。
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}
