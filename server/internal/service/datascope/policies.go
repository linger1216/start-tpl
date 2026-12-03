package datascope

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

const (
	PolicyDisabled = 0
	PolicyLive     = 1
	PolicyEnabled  = 2
)

// PolicyRow 是规则列表的展示模型，包含主体和资源的可读名称。
type PolicyRow struct {
	Id            string      `json:"id"`      // 唯一标识
	Status        int         `json:"status"`  // 状态值
	Subject       string      `json:"subject"` // 策略匹配的主体
	SubjectLabel  string      `json:"subjectLabel"`
	Resource      string      `json:"resource"`      // 策略作用的资源表
	ResourceLabel string      `json:"resourceLabel"` // 资源表的显示名称
	Column        *string     `json:"column"`        // 数据库列名
	ColumnLabel   *string     `json:"columnLabel"`
	ValueKey      *string     `json:"valueKey"`  // 从插件输出中读取值所使用的键
	PluginKey     *string     `json:"pluginKey"` // 用于计算可见值的插件标识
	PluginLabel   *string     `json:"pluginLabel"`
	Remark        string      `json:"remark"` // 可选备注
	CreatedAt     *gtime.Time `json:"createdAt"`
	UpdatedAt     *gtime.Time `json:"updatedAt"`
}

// Clause 描述单列可见值，用于生成 IN 条件。
type Clause struct {
	Column string   // 数据库列名
	Values []string // 参与条件匹配的值
}

// Condition 表示数据行过滤条件，多个子句按 OR 组合。
type Condition struct {
	Clauses []Clause // 按 OR 组合的过滤条件
	Empty   bool     // 是否明确匹配空集
}

// Apply 把数据范围条件挂到 GoFrame Model。nil 表示不过滤，Empty 表示无可见行。
// 每个 Clause 形成一个 IN 条件，多个 Clause 用 OR 连接，值由 ORM 绑定。
func (c *Condition) Apply(model *gdb.Model) *gdb.Model {
	if c == nil {
		return model
	}
	if c.Empty {
		return model.Where("1=0")
	}
	// 逐项处理c.Clauses。
	for index, clause := range c.Clauses {
		values := make([]any, len(clause.Values))
		// 逐项处理clause.Values。
		for i, value := range clause.Values {
			values[i] = value
		}
		if index == 0 {
			model = model.WhereIn(clause.Column, values)
		} else {
			model = model.WhereOrIn(clause.Column, values)
		}
	}
	return model
}

// DisplaySQL 只用于预览展示;执行由 Apply 走 ORM。
func (c *Condition) DisplaySQL() string {
	if c == nil {
		return ""
	}
	if c.Empty {
		return "1 = 0"
	}
	parts := make([]string, 0, len(c.Clauses))
	// 逐项处理c.Clauses。
	for _, clause := range c.Clauses {
		placeholders := make([]string, len(clause.Values))
		// 逐项处理placeholders。
		for i := range placeholders {
			placeholders[i] = "?"
		}
		parts = append(parts, quoteIdent(clause.Column)+" in ("+strings.Join(placeholders, ",")+")")
	}
	return strings.Join(parts, " or ")
}

func (c *Condition) Args() []any {
	if c == nil {
		return nil
	}
	out := make([]any, 0)
	// 逐项处理c.Clauses。
	for _, clause := range c.Clauses {
		// 逐项处理clause.Values。
		for _, value := range clause.Values {
			out = append(out, value)
		}
	}
	return out
}

func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

// ConditionFor 将用户身份与资源的已上线规则编译为查询条件。
// 返回 nil 表示不限制行；调用方应通过 Condition.Apply 把条件应用到查询。
func ConditionFor(ctx context.Context, userID, resource string) (*Condition, error) {
	if !identPattern.MatchString(resource) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "资源表名不合法")
	}
	admin, err := permission.IsAdmin(ctx, userID)
	if err != nil {
		return nil, err
	}
	if admin {
		return nil, nil
	}
	policyCtx, err := BuildContext(ctx, userID)
	if err != nil {
		return nil, err
	}
	policies, err := livePolicies(ctx, resource, nil)
	if err != nil {
		return nil, err
	}
	condition, _, _, err := compile(ctx, policies, policyCtx)
	return condition, err
}

func ListPolicies(ctx context.Context) ([]PolicyRow, error) {
	cols := dao.SysDataPolicy.Columns()
	records, err := dao.SysDataPolicy.Ctx(ctx).WhereNull(cols.DeletedAt).
		OrderAsc(cols.Resource).OrderAsc(cols.Subject).OrderAsc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	labels, err := labelMaps(ctx)
	if err != nil {
		return nil, err
	}
	rows := make([]PolicyRow, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var policy entity.SysDataPolicy
		if err = record.Struct(&policy); err != nil {
			return nil, err
		}
		rows = append(rows, toPolicyRow(policy, labels))
	}
	return rows, nil
}

func CreatePolicy(ctx context.Context, subject, resource string, column, valueKey, pluginKey, remark *string, status *int, actorID string) (string, error) {
	policy := entity.SysDataPolicy{
		Id:        "",
		Subject:   strings.TrimSpace(subject),
		Resource:  strings.TrimSpace(resource),
		Remark:    strings.TrimSpace(deref(remark)),
		Column:    strings.TrimSpace(deref(column)),
		ValueKey:  strings.TrimSpace(deref(valueKey)),
		PluginKey: strings.TrimSpace(deref(pluginKey)),
	}
	publishStatus := PolicyEnabled
	if status != nil {
		publishStatus = *status
	}
	if err := validatePolicy(ctx, &policy, publishStatus); err != nil {
		return "", err
	}
	policy.Id = ids.New()
	_, err := dao.SysDataPolicy.Ctx(ctx).Data(do.SysDataPolicy{
		Id:            policy.Id,
		PublishStatus: publishStatus,
		Status:        1,
		Subject:       policy.Subject,
		Resource:      policy.Resource,
		Column:        policy.Column,
		ValueKey:      policy.ValueKey,
		PluginKey:     policy.PluginKey,
		Remark:        policy.Remark,
		CreatedBy:     convert.NullableActor(actorID),
		UpdatedBy:     convert.NullableActor(actorID),
	}).Insert()
	if err != nil {
		return "", err
	}
	return policy.Id, nil
}

// PolicyUpdate 使用指针区分未修改的字段和显式提交的值。
type PolicyUpdate struct {
	Subject   *string // 策略匹配的主体
	Resource  *string // 策略作用的资源表
	Column    *string // 数据库列名
	ValueKey  *string // 从插件输出中读取值所使用的键
	PluginKey *string // 用于计算可见值的插件标识
	Remark    *string // 可选备注
	Status    *int    // 状态值
}

func UpdatePolicy(ctx context.Context, id string, in PolicyUpdate, actorID string) (int, bool, error) {
	cols := dao.SysDataPolicy.Columns()
	record, err := dao.SysDataPolicy.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return 0, false, err
	}
	if record.IsEmpty() {
		return 0, false, gerror.NewCode(consts.CodeNotFound, "规则不存在")
	}
	var current entity.SysDataPolicy
	if err = record.Struct(&current); err != nil {
		return 0, false, err
	}
	merged := current
	shapeChanged := false
	if in.Subject != nil && strings.TrimSpace(*in.Subject) != current.Subject {
		merged.Subject, shapeChanged = strings.TrimSpace(*in.Subject), true
	}
	if in.Resource != nil && strings.TrimSpace(*in.Resource) != current.Resource {
		merged.Resource, shapeChanged = strings.TrimSpace(*in.Resource), true
	}
	if in.Column != nil && strings.TrimSpace(*in.Column) != current.Column {
		merged.Column, shapeChanged = strings.TrimSpace(*in.Column), true
	}
	if in.ValueKey != nil && strings.TrimSpace(*in.ValueKey) != current.ValueKey {
		merged.ValueKey, shapeChanged = strings.TrimSpace(*in.ValueKey), true
	}
	if in.PluginKey != nil && strings.TrimSpace(*in.PluginKey) != current.PluginKey {
		merged.PluginKey, shapeChanged = strings.TrimSpace(*in.PluginKey), true
	}
	if in.Remark != nil {
		merged.Remark = strings.TrimSpace(*in.Remark)
	}
	publishStatus := current.PublishStatus
	demoted := false
	if in.Status != nil {
		publishStatus = *in.Status
	} else if shapeChanged && current.PublishStatus == PolicyLive {
		publishStatus, demoted = PolicyEnabled, true
	}
	if err = validatePolicy(ctx, &merged, publishStatus); err != nil {
		return 0, false, err
	}
	_, err = dao.SysDataPolicy.Ctx(ctx).Where(cols.Id, id).Data(do.SysDataPolicy{
		PublishStatus: publishStatus,
		Subject:       merged.Subject,
		Resource:      merged.Resource,
		Column:        merged.Column,
		ValueKey:      merged.ValueKey,
		PluginKey:     merged.PluginKey,
		Remark:        merged.Remark,
		UpdatedBy:     convert.NullableActor(actorID),
	}).Update()
	return publishStatus, demoted, err
}

func RemovePolicies(ctx context.Context, idsValue []string, actorID string) (int, error) {
	idsValue = dedupe(idsValue)
	if len(idsValue) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一条规则")
	}
	if len(idsValue) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 条规则")
	}
	cols := dao.SysDataPolicy.Columns()
	result, err := dao.SysDataPolicy.Ctx(ctx).
		WhereIn(cols.Id, idsValue).
		WhereNull(cols.DeletedAt).
		Data(do.SysDataPolicy{DeletedAt: gtime.Now(), UpdatedBy: convert.NullableActor(actorID)}).
		Update()
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	if int(affected) != len(idsValue) {
		return 0, gerror.NewCode(consts.CodeNotFound, "有规则不存在(可能已被删除)")
	}
	return len(idsValue), nil
}

func livePolicies(ctx context.Context, resource string, extra *entity.SysDataPolicy) ([]entity.SysDataPolicy, error) {
	cols := dao.SysDataPolicy.Columns()
	records, err := dao.SysDataPolicy.Ctx(ctx).
		Where(cols.Resource, resource).
		Where(cols.PublishStatus, PolicyLive).
		WhereNull(cols.DeletedAt).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]entity.SysDataPolicy, 0, len(records)+1)
	seen := map[string]bool{}
	// 逐项处理查询结果。
	for _, record := range records {
		var policy entity.SysDataPolicy
		if err = record.Struct(&policy); err != nil {
			return nil, err
		}
		seen[policy.Id] = true
		out = append(out, policy)
	}
	if extra != nil && !seen[extra.Id] {
		out = append(out, *extra)
	}
	return out, nil
}

// RuleBreakdown 记录一条规则的匹配结果，帮助预览权限为何生效。
type RuleBreakdown struct {
	ID      string   `json:"id"`      // 唯一标识
	Subject string   `json:"subject"` // 策略匹配的主体
	Matched bool     `json:"matched"` // 当前主体是否命中该规则
	Effect  string   `json:"effect"`  // 规则编译后的效果
	Detail  string   `json:"detail"`  // 规则处理结果的说明
	Values  []string `json:"values"`  // 参与条件匹配的值
}

// compile 同时生成实际查询条件和预览用的规则明细。
// 没有上线规则时不限制行；有规则但没有可用的过滤条件时返回空集条件。
func compile(ctx context.Context, policies []entity.SysDataPolicy, policyCtx *PolicyContext) (*Condition, []RuleBreakdown, bool, error) {
	rules := make([]RuleBreakdown, 0, len(policies))
	if len(policies) == 0 {
		return nil, rules, false, nil
	}
	clauses := make([]Clause, 0, len(policies))
	allVisible := false
	// 先匹配策略主体，再用插件为列计算允许值；不匹配或不可用的规则写入明细。
	for _, policy := range policies {
		account := RuleBreakdown{ID: policy.Id, Subject: policy.Subject}
		if !validSubject(policy.Subject) {
			account.Effect, account.Detail = "skipped", "主体格式不合法"
			rules = append(rules, account)
			continue
		}
		account.Matched = policyCtx.matches(policy.Subject)
		if !account.Matched {
			account.Effect, account.Detail = "not-matched", "主体的用户/角色/部门与当前人不匹配"
			rules = append(rules, account)
			continue
		}
		if policy.PluginKey == "" {
			account.Effect, account.Detail = "all", "未配置插件,整类可见"
			rules = append(rules, account)
			allVisible = true
			break
		}
		if !identPattern.MatchString(policy.Column) {
			account.Effect, account.Detail = "skipped", "判据列名不合法"
			rules = append(rules, account)
			continue
		}
		rows, err := resolvePlugin(ctx, policy.PluginKey, policyCtx)
		if err != nil {
			account.Effect, account.Detail = "skipped", "插件不可用:"+err.Error()
			rules = append(rules, account)
			continue
		}
		if len(rows) == 0 {
			account.Effect, account.Detail = "empty", "插件返回空集,编译为 1 = 0"
			rules = append(rules, account)
			continue
		}
		// 从插件输出取指定 key；未配置时优先尝试列名，再回退到 value。
		key := policy.ValueKey
		if key == "" {
			key = policy.Column
		}
		if key == "" {
			key = "value"
		}
		values := make([]string, 0, len(rows))
		seen := map[string]bool{}
		// 逐项处理结果行。
		for _, row := range rows {
			value := strings.TrimSpace(row[key])
			if value == "" {
				value = strings.TrimSpace(row["value"])
			}
			if value == "" || seen[value] {
				continue
			}
			seen[value] = true
			values = append(values, value)
		}
		if len(values) == 0 {
			account.Effect, account.Detail = "skipped", "插件输出里取不到 key「"+key+"」的值"
			rules = append(rules, account)
			continue
		}
		account.Effect, account.Detail, account.Values = "filter", fmt.Sprintf("%s in (%d 个值)", policy.Column, len(values)), values
		clauses = append(clauses, Clause{Column: policy.Column, Values: values})
		rules = append(rules, account)
	}
	// 多条过滤条件取并集；任一匹配的整类可见规则会取消行过滤。
	if allVisible {
		return nil, rules, true, nil
	}
	// 存在已上线规则但没有任何可用子句时拒绝所有行，避免插件失败造成数据放开。
	if len(clauses) == 0 {
		return &Condition{Empty: true}, rules, false, nil
	}
	return &Condition{Clauses: clauses}, rules, false, nil
}

func validatePolicy(ctx context.Context, policy *entity.SysDataPolicy, publishStatus int) error {
	if publishStatus != PolicyDisabled && publishStatus != PolicyLive && publishStatus != PolicyEnabled {
		return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0/1/2")
	}
	if !validSubject(policy.Subject) {
		return gerror.NewCode(consts.CodeBadRequest, "主体格式不合法")
	}
	if !identPattern.MatchString(policy.Resource) {
		return gerror.NewCode(consts.CodeBadRequest, "资源表名不合法")
	}
	if _, err := resourceMeta(ctx, policy.Resource); err != nil {
		return gerror.NewCode(consts.CodeBadRequest, "资源表不存在")
	}
	if policy.PluginKey == "fixed" {
		return gerror.NewCode(consts.CodeBadRequest, "保留插件 fixed 不允许配置")
	}
	if policy.PluginKey == "" {
		if policy.Column != "" || policy.ValueKey != "" {
			return gerror.NewCode(consts.CodeBadRequest, "整类可见规则不能配置判据列或值域 key")
		}
		return nil
	}
	if !identPattern.MatchString(policy.Column) {
		return gerror.NewCode(consts.CodeBadRequest, "配置插件时必须选择判据列")
	}
	keys, ok, err := pluginValueKeys(ctx, policy.PluginKey)
	if err != nil {
		return err
	}
	if !ok {
		return gerror.NewCode(consts.CodeNotFound, "值域插件不存在或已停用")
	}
	if policy.ValueKey != "" && len(keys) > 0 && !contains(keys, policy.ValueKey) {
		return gerror.NewCode(consts.CodeBadRequest, "值域 key 不在插件输出里")
	}
	return nil
}

func pluginValueKeys(ctx context.Context, key string) ([]string, bool, error) {
	for _, plugin := range BuiltinPlugins() {
		if plugin.Key == key {
			return plugin.ValueKeys, true, nil
		}
	}
	if key == "fixed" {
		return []string{"value"}, true, nil
	}
	cols := dao.SysDataPlugin.Columns()
	record, err := dao.SysDataPlugin.Ctx(ctx).
		Where(cols.PluginKey, key).
		Where(cols.Status, 1).
		WhereNull(cols.DeletedAt).
		One()
	if err != nil {
		return nil, false, err
	}
	if record.IsEmpty() {
		return nil, false, nil
	}
	var row entity.SysDataPlugin
	if err = record.Struct(&row); err != nil {
		return nil, false, err
	}
	keys := make([]string, 0)
	for _, item := range parseOutputs(row.OutputValues) {
		keys = append(keys, item.Key)
	}
	return dedupe(keys), true, nil
}

func validSubject(subject string) bool {
	if subject == "*" {
		return true
	}
	kind, id, ok := strings.Cut(subject, ":")
	if !ok || id == "" {
		return false
	}
	return kind == "user" || kind == "role" || kind == "dept"
}

type labelMap struct {
	users     map[string]string
	roles     map[string]string
	depts     map[string]string
	plugins   map[string]string
	resources map[string]ResourceMeta
}

func labelMaps(ctx context.Context) (*labelMap, error) {
	out := &labelMap{
		users: map[string]string{}, roles: map[string]string{}, depts: map[string]string{},
		plugins: map[string]string{}, resources: map[string]ResourceMeta{},
	}
	userCols := dao.SysUser.Columns()
	users, err := dao.SysUser.Ctx(ctx).WhereNull(userCols.DeletedAt).Fields(userCols.Id, userCols.Name).All()
	if err != nil {
		return nil, err
	}
	// 逐项处理users。
	for _, row := range users {
		out.users[row[userCols.Id].String()] = row[userCols.Name].String()
	}
	roleCols := dao.SysRole.Columns()
	roles, err := dao.SysRole.Ctx(ctx).WhereNull(roleCols.DeletedAt).Fields(roleCols.Id, roleCols.Name).All()
	if err != nil {
		return nil, err
	}
	// 逐项处理角色。
	for _, row := range roles {
		out.roles[row[roleCols.Id].String()] = row[roleCols.Name].String()
	}
	deptCols := dao.SysDept.Columns()
	depts, err := dao.SysDept.Ctx(ctx).WhereNull(deptCols.DeletedAt).Fields(deptCols.Id, deptCols.Name).All()
	if err != nil {
		return nil, err
	}
	// 逐项处理depts。
	for _, row := range depts {
		out.depts[row[deptCols.Id].String()] = row[deptCols.Name].String()
	}
	// 逐项处理builtins。
	for _, plugin := range builtins {
		out.plugins[plugin.Key] = plugin.Label
	}
	custom, err := CustomPlugins(ctx)
	if err != nil {
		return nil, err
	}
	// 逐项处理custom。
	for _, plugin := range custom {
		out.plugins[plugin.PluginKey] = plugin.Label
	}
	resources, err := Resources(ctx)
	if err != nil {
		return nil, err
	}
	// 逐项处理resources。
	for _, resource := range resources {
		out.resources[resource.Table] = resource
	}
	return out, nil
}

func toPolicyRow(policy entity.SysDataPolicy, labels *labelMap) PolicyRow {
	subjectLabel := policy.Subject
	if policy.Subject == "*" {
		subjectLabel = "所有人"
	} else if kind, id, ok := strings.Cut(policy.Subject, ":"); ok {
		var name string
		switch kind {
		case "user":
			name = labels.users[id]
		case "role":
			name = labels.roles[id]
		case "dept":
			name = labels.depts[id]
		}
		if name != "" {
			subjectLabel = name
		}
	}
	resourceLabel := policy.Resource
	columnLabel := policy.Column
	if resource, ok := labels.resources[policy.Resource]; ok {
		if resource.Label != "" {
			resourceLabel = resource.Label
		}
		// 逐项处理resource.Columns。
		for _, column := range resource.Columns {
			if column.Column == policy.Column {
				columnLabel = column.Label
			}
		}
	}
	pluginLabel := policy.PluginKey
	if label := labels.plugins[policy.PluginKey]; label != "" {
		pluginLabel = label
	}
	return PolicyRow{
		Id: policy.Id, Status: policy.PublishStatus, Subject: policy.Subject, SubjectLabel: subjectLabel,
		Resource: policy.Resource, ResourceLabel: resourceLabel,
		Column: optional(policy.Column), ColumnLabel: optional(columnLabel),
		ValueKey: optional(policy.ValueKey), PluginKey: optional(policy.PluginKey), PluginLabel: optional(pluginLabel),
		Remark: policy.Remark, CreatedAt: policy.CreatedAt, UpdatedAt: policy.UpdatedAt,
	}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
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
