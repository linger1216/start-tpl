package datascope

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// SQLPreview 保存预览 SQL 和绑定参数，便于检查生成的条件。
type SQLPreview struct {
	Text   string `json:"text"`   // 用于展示的 SQL 文本
	Params []any  `json:"params"` // SQL 中占位符对应的参数
}

// PreviewSQL 分别展示计数查询与样张查询。
type PreviewSQL struct {
	Count SQLPreview `json:"count"` // 计数查询的预览
	Rows  SQLPreview `json:"rows"`  // 返回的结果行
}

// TrialRuleInfo 标识预览中额外试算的规则。
type TrialRuleInfo struct {
	Id           string `json:"id"`      // 唯一标识
	Status       int    `json:"status"`  // 状态值
	Subject      string `json:"subject"` // 策略匹配的主体
	SubjectLabel string `json:"subjectLabel"`
}

// PreviewResult 汇总可见数量、样张、规则解释及模拟身份。
type PreviewResult struct {
	Visible       int              `json:"visible"`           // 当前身份可见的行数
	Total         int              `json:"total"`             // 总数量
	Condition     string           `json:"condition"`         // 编译后的条件说明
	Sample        []string         `json:"sample"`            // 可见记录的主键样本
	Rules         []RuleBreakdown  `json:"rules"`             // 逐条规则的匹配结果
	Rows          []map[string]any `json:"rows"`              // 返回的结果行
	Warning       string           `json:"warning,omitempty"` // 预览期间需要展示的提示
	SQL           *PreviewSQL      `json:"sql,omitempty"`     // 计数及样张查询的 SQL 预览
	UserID        string           `json:"userId"`            // 关联用户的标识
	UserName      string           `json:"userName"`          // 用户显示名称
	IsMe          bool             `json:"isMe"`              // 预览身份是否为当前登录用户
	Roles         []string         `json:"roles"`             // 预览身份持有的角色名称
	Ancestors     []NameMine       `json:"ancestors"`         // 所属部门及其上级部门，用于规则匹配和展示
	Children      []NameMine       `json:"children"`          // 所属部门及其下级部门，用于规则匹配和展示
	ResourceLabel string           `json:"resourceLabel"`     // 资源表的显示名称
	TrialRule     *TrialRuleInfo   `json:"trialRule"`         // 本次额外参与试算的规则
}

// Preview 按指定用户试算资源规则，并按需返回样张。
func Preview(ctx context.Context, userID, resource, ruleID string, sampleLimit int, withRows bool) (*PreviewResult, error) {
	if !identPattern.MatchString(resource) {
		return &PreviewResult{Total: 0, Visible: 0, Warning: "资源表名不合法", UserID: userID, IsMe: true}, nil
	}
	// 只预览资源列表允许的业务表，避免通过表名直接读取系统表。
	eligible, err := g.DB().GetValue(ctx, `select 1 from information_schema.tables where `+businessTableFilter+` and binary table_name = ?`, resource)
	if err != nil {
		return nil, err
	}
	if eligible.IsEmpty() {
		return &PreviewResult{UserID: userID, IsMe: true, Warning: "资源表不可用"}, nil
	}
	meta, err := resourceMeta(ctx, resource)
	if err != nil {
		return &PreviewResult{UserID: userID, IsMe: true, Warning: "资源表不可用"}, nil
	}
	if sampleLimit <= 0 {
		sampleLimit = 10
	}
	if sampleLimit > 20 {
		sampleLimit = 20
	}
	policyCtx, err := BuildContext(ctx, userID)
	if err != nil {
		return nil, err
	}
	var trial *entity.SysDataPolicy
	var trialInfo *TrialRuleInfo
	if ruleID != "" {
		cols := dao.SysDataPolicy.Columns()
		record, err := dao.SysDataPolicy.Ctx(ctx).Where(cols.Id, ruleID).One()
		if err != nil {
			return nil, err
		}
		if record.IsEmpty() {
			return nil, gerror.NewCode(consts.CodeNotFound, "规则不存在")
		}
		var policy entity.SysDataPolicy
		if err = record.Struct(&policy); err != nil {
			return nil, err
		}
		if policy.DeletedAt != nil {
			return nil, gerror.NewCode(consts.CodeNotFound, "规则已删除")
		}
		if policy.Resource != resource {
			return nil, gerror.NewCode(consts.CodeBadRequest, "规则与预览资源不一致")
		}
		trial = &policy
		label := policy.Subject
		if policy.Subject == "*" {
			label = "所有人"
		}
		trialInfo = &TrialRuleInfo{Id: policy.Id, Status: policy.PublishStatus, Subject: policy.Subject, SubjectLabel: label}
	}
	policies, err := livePolicies(ctx, resource, trial)
	if err != nil {
		return nil, err
	}
	condition, rules, allVisible, err := compile(ctx, policies, policyCtx)
	if err != nil {
		return nil, err
	}
	out := &PreviewResult{
		Condition: condition.DisplaySQL(), Rules: rules, Sample: []string{}, Rows: []map[string]any{},
		UserID: userID, UserName: policyCtx.UserName, IsMe: true, Roles: policyCtx.RoleNames,
		Ancestors: policyCtx.Ancestors, Children: policyCtx.Children, ResourceLabel: meta.Label,
		TrialRule: trialInfo,
	}
	if allVisible {
		out.Warning = "命中整类可见规则,不筛行"
	}
	total, err := g.DB().Model(resource).Count()
	if err != nil {
		out.Warning = "统计总行数失败:" + err.Error()
		return out, nil
	}
	visible, err := condition.Apply(g.DB().Model(resource)).Count()
	if err != nil {
		out.Warning = "统计可见行数失败:" + err.Error()
		return out, nil
	}
	out.Total = total
	out.Visible = visible
	if meta.PK != "" {
		sampleRecords, err := condition.Apply(g.DB().Model(resource)).Fields(meta.PK).Limit(sampleLimit).All()
		if err == nil {
			// 逐项处理sampleRecords。
			for _, record := range sampleRecords {
				out.Sample = append(out.Sample, record[meta.PK].String())
			}
		}
	}
	columns := make([]string, 0, len(meta.Columns))
	// 逐项处理meta.Columns。
	for _, column := range meta.Columns {
		columns = append(columns, quoteIdent(column.Column))
	}
	projection := strings.Join(columns, ", ")
	// 统计与样本 ID 可单独查看，只有明确请求时才读取完整样张。
	if withRows {
		rowRecords, err := condition.Apply(g.DB().Model(resource)).Fields(projection).Limit(sampleLimit).All()
		if err != nil {
			out.Warning = strings.TrimSpace(out.Warning + " 取样张失败:" + err.Error())
		} else {
			for _, record := range rowRecords.List() {
				out.Rows = append(out.Rows, record)
			}
		}
	}
	args := condition.Args()
	whereSQL := ""
	if display := condition.DisplaySQL(); display != "" {
		whereSQL = " where " + display
	}
	out.SQL = &PreviewSQL{
		Count: SQLPreview{Text: "select count(*) from " + quoteIdent(resource) + whereSQL, Params: args},
		Rows:  SQLPreview{Text: "select " + projection + " from " + quoteIdent(resource) + whereSQL + fmt.Sprintf(" limit %d", sampleLimit), Params: args},
	}
	return out, nil
}
