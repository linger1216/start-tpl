package datascope

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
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

// Output 是自定义值域插件的一项静态输出。Key 对应策略的 ValueKey，
// Value 会作为查询条件的候选值，而不是直接拼接进 SQL。
type Output struct {
	Key   string `json:"key"`   // 值或插件的标识
	Value string `json:"value"` // 与标识对应的值
}

// PluginInfo 提供规则编辑器选择插件所需的元数据。
// ValueKeys 告诉编辑器该插件输出中可以被策略引用的字段名。
type PluginInfo struct {
	Key       string   `json:"key"`   // 值或插件的标识
	Label     string   `json:"label"` // 用于界面显示的名称
	ValueKeys []string `json:"valueKeys"`
	Builtin   bool     `json:"builtin"`
}

type PluginRow struct {
	Id           string      `json:"id"`        // 唯一标识
	PluginKey    string      `json:"pluginKey"` // 用于计算可见值的插件标识
	Label        string      `json:"label"`     // 用于界面显示的名称
	OutputValues []Output    `json:"outputValues"`
	Status       int         `json:"status"` // 状态值
	Remark       string      `json:"remark"` // 可选备注
	CreatedAt    *gtime.Time `json:"createdAt"`
	UpdatedAt    *gtime.Time `json:"updatedAt"`
}

var pluginKeyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var streetNames = []string{
	"江川路街道", "古美路街道", "新虹街道", "浦锦街道",
	"莘庄镇", "七宝镇", "颛桥镇", "华漕镇", "虹桥镇", "梅陇镇", "吴泾镇", "马桥镇", "浦江镇", "莘庄工业区",
}

var neighborhoodTerms = []string{"居委会", "村委会", "居民委员会", "村民委员会"}

// builtins 是内置插件的可选项和输出字段清单；实际求值在 resolvePlugin。
// fixed 是保留标识，不能作为普通自定义插件创建，也不会出现在可选列表中。
var builtins = []PluginInfo{
	{Key: "self", Label: "当前用户", ValueKeys: []string{"value"}, Builtin: true},
	{Key: "my_departments", Label: "我的部门及以下", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_dept_ancestors", Label: "我的部门及祖先", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_dept_only", Label: "仅我直接所属部门", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_sub_departments", Label: "我的下级部门", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_street", Label: "我的街镇", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_neighborhood", Label: "我的居村", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "my_street_tree", Label: "我的街镇及以下", ValueKeys: []string{"id", "name"}, Builtin: true},
	{Key: "fixed", Label: "固定值(保留)", ValueKeys: []string{"value"}, Builtin: true},
}

// BuiltinPlugins 返回对表单可见的内置插件(隐藏保留项 fixed)。
func BuiltinPlugins() []PluginInfo {
	out := make([]PluginInfo, 0, len(builtins))
	// 逐项处理builtins。
	for _, plugin := range builtins {
		if plugin.Key == "fixed" {
			continue
		}
		out = append(out, plugin)
	}
	return out
}

func isBuiltin(key string) bool {
	// 逐项处理builtins。
	for _, plugin := range builtins {
		if plugin.Key == key {
			return true
		}
	}
	return false
}

// PluginOptions 返回规则表单可选的插件(内置 + 启用自定义)。
func PluginOptions(ctx context.Context) ([]PluginInfo, error) {
	rows, err := CustomPlugins(ctx)
	if err != nil {
		return nil, err
	}
	out := BuiltinPlugins()
	// 逐项处理结果行。
	for _, row := range rows {
		if row.Status != 1 {
			continue
		}
		valueKeys := make([]string, 0, len(row.OutputValues))
		// 逐项处理row.OutputValues。
		for _, item := range row.OutputValues {
			valueKeys = append(valueKeys, item.Key)
		}
		valueKeys = dedupe(valueKeys)
		out = append(out, PluginInfo{Key: row.PluginKey, Label: row.Label, ValueKeys: valueKeys, Builtin: false})
	}
	return out, nil
}

func CustomPlugins(ctx context.Context) ([]PluginRow, error) {
	cols := dao.SysDataPlugin.Columns()
	records, err := dao.SysDataPlugin.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.PluginKey).All()
	if err != nil {
		return nil, err
	}
	out := make([]PluginRow, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysDataPlugin
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		out = append(out, PluginRow{
			Id: row.Id, PluginKey: row.PluginKey, Label: row.Label,
			OutputValues: parseOutputs(row.OutputValues), Status: row.Status, Remark: row.Remark,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

func CreatePlugin(ctx context.Context, key, label string, outputs []Output, remark string, status int, actorID string) error {
	key = strings.TrimSpace(key)
	if !pluginKeyPattern.MatchString(key) || len(key) > 64 {
		return gerror.NewCode(consts.CodeBadRequest, "插件标识必须以字母/下划线开头,只含字母/数字/下划线,最长 64")
	}
	if isBuiltin(key) {
		return gerror.NewCode(consts.CodeForbidden, "不能占用内置插件标识")
	}
	if status != 0 && status != 1 {
		return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	if err := validateOutputs(outputs); err != nil {
		return err
	}
	body, err := json.Marshal(outputs)
	if err != nil {
		return err
	}
	cols := dao.SysDataPlugin.Columns()
	count, err := dao.SysDataPlugin.Ctx(ctx).Where(cols.PluginKey, key).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "插件「%s」已存在", key)
	}
	_, err = dao.SysDataPlugin.Ctx(ctx).Data(do.SysDataPlugin{
		Id: ids.New(), PluginKey: key, Label: strings.TrimSpace(label),
		OutputValues: string(body), Status: status, Remark: strings.TrimSpace(remark),
		CreatedBy: convert.NullableActor(actorID), UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	return err
}

func UpdatePlugin(ctx context.Context, key string, label *string, outputs *[]Output, remark *string, status *int, actorID string) error {
	// 内置插件无数据库行，必须先拦截，否则会误报 404。
	if isBuiltin(key) {
		return gerror.NewCode(consts.CodeForbidden, "内置插件不允许修改")
	}
	// 未命中内置 key 后再查自定义插件，停用或删除的插件不能参与规则求值。
	cols := dao.SysDataPlugin.Columns()
	record, err := dao.SysDataPlugin.Ctx(ctx).Where(cols.PluginKey, key).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		return gerror.NewCode(consts.CodeNotFound, "插件不存在")
	}
	data := do.SysDataPlugin{UpdatedBy: convert.NullableActor(actorID)}
	if label != nil {
		data.Label = strings.TrimSpace(*label)
	}
	if remark != nil {
		data.Remark = strings.TrimSpace(*remark)
	}
	if outputs != nil {
		if err = validateOutputs(*outputs); err != nil {
			return err
		}
		body, err := json.Marshal(*outputs)
		if err != nil {
			return err
		}
		data.OutputValues = string(body)
	}
	if status != nil {
		if *status != 0 && *status != 1 {
			return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
		}
		data.Status = *status
	}
	_, err = dao.SysDataPlugin.Ctx(ctx).Where(cols.PluginKey, key).Data(data).Update()
	return err
}

func RemovePlugins(ctx context.Context, keys []string, force bool, actorID string) (int, error) {
	keys = dedupe(keys)
	if len(keys) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个插件")
	}
	// 逐项处理keys。
	for _, key := range keys {
		if isBuiltin(key) {
			return 0, gerror.NewCodef(consts.CodeForbidden, "内置插件「%s」不允许删除", key)
		}
	}
	if !force {
		policyCols := dao.SysDataPolicy.Columns()
		count, err := dao.SysDataPolicy.Ctx(ctx).
			WhereIn(policyCols.PluginKey, keys).
			Where(policyCols.PublishStatus, 1).
			WhereNull(policyCols.DeletedAt).
			Count()
		if err != nil {
			return 0, err
		}
		if count > 0 {
			return 0, gerror.NewCodef(consts.CodeConflict, "还有 %d 条上线规则在使用这些插件", count)
		}
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysDataPlugin.Columns()
		// 逐项处理keys。
		for _, key := range keys {
			record, err := dao.SysDataPlugin.Ctx(ctx).TX(tx).Where(cols.PluginKey, key).WhereNull(cols.DeletedAt).One()
			if err != nil {
				return err
			}
			if record.IsEmpty() {
				return gerror.NewCodef(consts.CodeNotFound, "插件「%s」不存在", key)
			}
			var row entity.SysDataPlugin
			if err = record.Struct(&row); err != nil {
				return err
			}
			if _, err = dao.SysDataPlugin.Ctx(ctx).TX(tx).Where(cols.Id, row.Id).Data(do.SysDataPlugin{
				DeletedAt: gtime.Now(), Status: 0,
				PluginKey: softdelete.Tombstone(row.PluginKey, row.Id, 64),
				UpdatedBy: convert.NullableActor(actorID),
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

type PluginTest struct {
	PluginKey string              `json:"pluginKey"`         // 用于计算可见值的插件标识
	UserName  string              `json:"userName"`          // 用户显示名称
	IsMe      bool                `json:"isMe"`              // 预览身份是否为当前登录用户
	Roles     []string            `json:"roles"`             // 预览身份持有的角色名称
	Ancestors []NameMine          `json:"ancestors"`         // 所属部门及其上级部门，用于规则匹配和展示
	Children  []NameMine          `json:"children"`          // 所属部门及其下级部门，用于规则匹配和展示
	Rows      []map[string]string `json:"rows"`              // 返回的结果行
	Message   string              `json:"message,omitempty"` // 提供给调用方的处理说明
}

func TestPlugin(ctx context.Context, userID, key string) (*PluginTest, error) {
	policyCtx, err := BuildContext(ctx, userID)
	if err != nil {
		return nil, err
	}
	rows, err := resolvePlugin(ctx, key, policyCtx)
	out := &PluginTest{
		PluginKey: key, UserName: policyCtx.UserName, IsMe: true,
		Roles: policyCtx.RoleNames, Ancestors: policyCtx.Ancestors, Children: policyCtx.Children,
		Rows: rows,
	}
	if err != nil {
		out.Message = err.Error()
		out.Rows = []map[string]string{}
		return out, nil
	}
	if len(rows) == 0 {
		out.Message = "插件返回空集,用它做条件会编译成 1 = 0"
	}
	return out, nil
}

// resolvePlugin 根据当前身份计算值域。返回的每个 map 是一条输出记录，
// 策略编译器会按 ValueKey 取值并去重，最终作为 WHERE IN 的参数。
// 内置插件使用 PolicyContext；自定义插件从数据库读取启用状态和静态输出。
func resolvePlugin(ctx context.Context, key string, policyCtx *PolicyContext) ([]map[string]string, error) {
	key = strings.TrimSpace(key)
	switch key {
	case "self":
		return []map[string]string{{"value": policyCtx.UserID}}, nil
	// Children 包含直属部门本身及其下级；my_sub_departments 则通过 Mine 排除直属部门。
	case "my_departments":
		return deptRows(policyCtx.Children), nil
	case "my_dept_ancestors":
		return deptRows(policyCtx.Ancestors), nil
	case "my_dept_only":
		out := make([]NameMine, 0)
		// 逐项处理policyCtx.Ancestors。
		for _, dept := range policyCtx.Ancestors {
			if dept.Mine {
				out = append(out, dept)
			}
		}
		return deptRows(out), nil
	case "my_sub_departments":
		out := make([]NameMine, 0)
		// 逐项处理policyCtx.Children。
		for _, dept := range policyCtx.Children {
			if !dept.Mine {
				out = append(out, dept)
			}
		}
		return deptRows(out), nil
	case "my_street":
		if dept := firstNamed(policyCtx.Ancestors, streetNameList()); dept != nil {
			return deptRows([]NameMine{*dept}), nil
		}
		return []map[string]string{}, nil
	case "my_neighborhood":
		if dept := firstContaining(policyCtx.Ancestors, neighborhoodTermList()); dept != nil {
			return deptRows([]NameMine{*dept}), nil
		}
		return []map[string]string{}, nil
	case "my_street_tree":
		street := firstNamed(policyCtx.Ancestors, streetNameList())
		if street == nil || street.ID == "" {
			return []map[string]string{}, nil
		}
		return deptRows(streetSubtree(ctx, street.ID)), nil
	case "fixed":
		return []map[string]string{}, nil
	}
	if isBuiltin(key) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "未知内置插件")
	}
	cols := dao.SysDataPlugin.Columns()
	record, err := dao.SysDataPlugin.Ctx(ctx).
		Where(cols.PluginKey, key).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "插件不存在或已停用")
	}
	var row entity.SysDataPlugin
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	// 每项同时提供原 key 和 value 回退键，供策略兼容不同的 ValueKey 配置。
	values := parseOutputs(row.OutputValues)
	out := make([]map[string]string, 0, len(values))
	// 逐项处理候选值。
	for _, item := range values {
		if item.Key == "" || item.Value == "" {
			continue
		}
		out = append(out, map[string]string{item.Key: item.Value, "value": item.Value})
	}
	return out, nil
}

func streetSubtree(ctx context.Context, rootID string) []NameMine {
	cols := dao.SysDept.Columns()
	records, err := dao.SysDept.Ctx(ctx).WhereNull(cols.DeletedAt).Where(cols.Status, 1).All()
	if err != nil {
		return []NameMine{}
	}
	children := map[string][]NameMine{}
	byID := map[string]NameMine{}
	// 逐项处理查询结果。
	for _, record := range records {
		item := NameMine{ID: record[cols.Id].String(), Name: record[cols.Name].String()}
		byID[item.ID] = item
		parent := record[cols.ParentId].String()
		if parent != "" {
			children[parent] = append(children[parent], item)
		}
	}
	out := make([]NameMine, 0)
	queue := []string{rootID}
	seen := map[string]bool{}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		if item, ok := byID[id]; ok {
			out = append(out, item)
		}
		for _, child := range children[id] {
			queue = append(queue, child.ID)
		}
	}
	return out
}

func deptRows(items []NameMine) []map[string]string {
	out := make([]map[string]string, 0, len(items))
	// 逐项处理条目。
	for _, item := range items {
		out = append(out, map[string]string{"id": item.ID, "name": item.Name})
	}
	return out
}

func firstNamed(items []NameMine, names []string) *NameMine {
	// 逐项处理条目。
	for _, item := range items {
		// 逐项处理names。
		for _, name := range names {
			if item.Name == name {
				return &item
			}
		}
	}
	return nil
}

func firstContaining(items []NameMine, terms []string) *NameMine {
	// 逐项处理条目。
	for _, item := range items {
		// 逐项处理terms。
		for _, term := range terms {
			if strings.Contains(item.Name, term) {
				return &item
			}
		}
	}
	return nil
}

func streetNameList() []string {
	return envList("DATA_SCOPE_STREET_NAMES", streetNames)
}

func neighborhoodTermList() []string {
	return envList("DATA_SCOPE_NEIGHBORHOOD_TERMS", neighborhoodTerms)
}

func envList(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func validateOutputs(outputs []Output) error {
	if len(outputs) == 0 {
		return gerror.NewCode(consts.CodeBadRequest, "输出值至少需要一行")
	}
	if len(outputs) > 200 {
		return gerror.NewCode(consts.CodeBadRequest, "输出值最多 200 行")
	}
	// 逐项处理输出值。
	for _, item := range outputs {
		key := strings.TrimSpace(item.Key)
		value := strings.TrimSpace(item.Value)
		if key == "" {
			return gerror.NewCode(consts.CodeBadRequest, "输出值的 key 不能为空")
		}
		if len(key) > 64 || len(value) > 256 {
			return gerror.NewCode(consts.CodeBadRequest, "输出值 key 最长 64、value 最长 256")
		}
	}
	return nil
}

func parseOutputs(raw string) []Output {
	var output []Output
	if json.Unmarshal([]byte(raw), &output) == nil && output != nil {
		return output
	}
	var legacy []string
	if json.Unmarshal([]byte(raw), &legacy) == nil {
		out := make([]Output, 0, len(legacy))
		// 逐项处理legacy。
		for _, value := range legacy {
			if strings.TrimSpace(value) != "" {
				out = append(out, Output{Key: "value", Value: value})
			}
		}
		return out
	}
	return []Output{}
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
