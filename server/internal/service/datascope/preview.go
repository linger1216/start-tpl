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

type SQLPreview struct {
	Text   string `json:"text"`
	Params []any  `json:"params"`
}

type PreviewSQL struct {
	Count SQLPreview `json:"count"`
	Rows  SQLPreview `json:"rows"`
}

type TrialRuleInfo struct {
	Id           string `json:"id"`
	Status       int    `json:"status"`
	Subject      string `json:"subject"`
	SubjectLabel string `json:"subjectLabel"`
}

type PreviewResult struct {
	Visible       int              `json:"visible"`
	Total         int              `json:"total"`
	Condition     string           `json:"condition"`
	Sample        []string         `json:"sample"`
	Rules         []RuleBreakdown  `json:"rules"`
	Rows          []map[string]any `json:"rows"`
	Warning       string           `json:"warning,omitempty"`
	SQL           *PreviewSQL      `json:"sql,omitempty"`
	UserID        string           `json:"userId"`
	UserName      string           `json:"userName"`
	IsMe          bool             `json:"isMe"`
	Roles         []string         `json:"roles"`
	Ancestors     []NameMine       `json:"ancestors"`
	Children      []NameMine       `json:"children"`
	ResourceLabel string           `json:"resourceLabel"`
	TrialRule     *TrialRuleInfo   `json:"trialRule"`
}

func Preview(ctx context.Context, userID, resource, ruleID string, sampleLimit int, withRows bool) (*PreviewResult, error) {
	if !identPattern.MatchString(resource) {
		return &PreviewResult{Total: 0, Visible: 0, Warning: "资源表名不合法", UserID: userID, IsMe: true}, nil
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
	meta, err := resourceMeta(ctx, resource)
	if err != nil {
		return &PreviewResult{UserID: userID, UserName: policyCtx.UserName, IsMe: true, Roles: policyCtx.RoleNames,
			Ancestors: policyCtx.Ancestors, Children: policyCtx.Children, Rules: rules, Warning: "资源表不可用"}, nil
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
			for _, record := range sampleRecords {
				out.Sample = append(out.Sample, record[meta.PK].String())
			}
		}
	}
	if withRows || out.Visible > 0 {
		rowRecords, err := condition.Apply(g.DB().Model(resource)).Limit(sampleLimit).All()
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
		Rows:  SQLPreview{Text: "select * from " + quoteIdent(resource) + whereSQL + fmt.Sprintf(" limit %d", sampleLimit), Params: args},
	}
	return out, nil
}
