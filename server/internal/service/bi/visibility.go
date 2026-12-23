package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

// shareGrantAllow 是 bi_share.permission 中唯一可放行可见性的取值。
const shareGrantAllow = "ALLOW"

// resourceKind 描述资源所在表、合并表 bi_resource 中的 kind 值与对应分享目标类型。
// data_source 独立成表,table=bi_data_source 且 kind 为空;其余五种资源共享 bi_resource。
type resourceKind struct {
	table      string
	kind       string
	targetType string
}

var (
	dataSourceKind   = resourceKind{table: "bi_data_source"}
	groupMappingKind = resourceKind{table: "bi_resource", kind: "group_mapping"}
	filterKind       = resourceKind{table: "bi_resource", kind: "filter"}
	metricKind       = resourceKind{table: "bi_resource", kind: "metric", targetType: bi.TargetTypeMetric}
	sheetKind        = resourceKind{table: "bi_resource", kind: "sheet", targetType: bi.TargetTypeSheet}
	reportKind       = resourceKind{table: "bi_resource", kind: "report", targetType: bi.TargetTypeReport}
)

// resourceKindModel 返回按资源表与 kind 收敛的基础查询;data_source 无 kind 不追加条件。
func resourceKindModel(ctx context.Context, kind resourceKind) *gdb.Model {
	model := g.DB().Model(kind.table).Ctx(ctx)
	if kind.kind != "" {
		model = model.Where("kind", kind.kind)
	}
	return model
}

// shareExistsCondition 生成 bi_share 关联存在性 SQL 片段与参数。
// 无分享目标类型的资源(hash/owner/share 类)不参与分享可见性,固定返回 1 = 0。
// bi_share 是硬删活跃关系表,无需 status/deleted_at 过滤。
func shareExistsCondition(kind resourceKind, shareFilter string, filterArgs ...any) (string, []any) {
	if kind.targetType == "" {
		return "1 = 0", nil
	}
	condition := "EXISTS (SELECT 1 FROM bi_share WHERE bi_share.target_type = ?" +
		" AND bi_share.target_id = " + kind.table + ".id"
	args := make([]any, 0, len(filterArgs)+2)
	args = append(args, kind.targetType)
	if kind.kind != "" {
		condition += " AND " + kind.table + ".kind = ?"
		args = append(args, kind.kind)
	}
	if shareFilter != "" {
		condition += " AND " + shareFilter
	}
	condition += ")"
	args = append(args, filterArgs...)
	return condition, args
}

// visibleResourceCondition 生成当前调用方的资源可见性 SQL 条件与参数:
// 管理员不过滤;普通用户可见本人创建、share=1 或收到有效 ALLOW 分享的记录。
// 无 targetType 的资源只保留 owner/share 条件。
func visibleResourceCondition(actor Actor, kind resourceKind) (string, []any) {
	if actor.Admin {
		return "", nil
	}
	condition := "created_by = ? OR share = 1"
	args := []any{actor.ID}
	if kind.targetType != "" {
		shared, sharedArgs := shareExistsCondition(
			kind,
			"bi_share.to_user_id = ? AND bi_share.permission = ?",
			actor.ID, shareGrantAllow,
		)
		condition += " OR " + shared
		args = append(args, sharedArgs...)
	}
	return "(" + condition + ")", args
}

// visibleResourceModel 返回当前调用方可见的资源查询。
func visibleResourceModel(ctx context.Context, kind resourceKind, actor Actor) *gdb.Model {
	model := resourceKindModel(ctx, kind).WhereNull("deleted_at")
	condition, args := visibleResourceCondition(actor, kind)
	if condition == "" {
		return model
	}
	return model.Where(condition, args...)
}

// resourceScopeCondition 生成指定 scope 的列表收敛条件与参数。
func resourceScopeCondition(kind resourceKind, actor Actor, scope string) (string, []any) {
	switch strings.TrimSpace(scope) {
	case bi.ScopeOwned:
		return "created_by = ?", []any{actor.ID}
	case bi.ScopeSharedByMe:
		return shareExistsCondition(kind, "bi_share.from_user_id = ?", actor.ID)
	case bi.ScopeSharedToMe:
		return shareExistsCondition(
			kind,
			"bi_share.to_user_id = ? AND bi_share.permission = ?",
			actor.ID, shareGrantAllow,
		)
	default:
		return visibleResourceCondition(actor, kind)
	}
}

// applyResourceScope 按 all/owned/sharedByMe/sharedToMe 收敛列表查询。
// 调用方已附加 deleted_at 过滤;未知 scope 按 all 处理。
func applyResourceScope(model *gdb.Model, kind resourceKind, actor Actor, scope string) *gdb.Model {
	condition, args := resourceScopeCondition(kind, actor, scope)
	if condition == "" {
		return model
	}
	return model.Where(condition, args...)
}

// visibleResourceRecord 读取一条可见资源记录,不存在或不可见时返回 404。
func visibleResourceRecord(ctx context.Context, kind resourceKind, actor Actor, id, label string) (gdb.Record, error) {
	record, err := visibleResourceModel(ctx, kind, actor).Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, notFoundError(label)
	}
	return record, nil
}

// listFilterModel 把关键字与状态过滤应用到列表查询。
func listFilterModel(model *gdb.Model, filter ListFilter) *gdb.Model {
	if term := strings.TrimSpace(filter.Keyword); term != "" {
		model = model.WhereLike("name", "%"+term+"%")
	}
	if filter.Status != nil {
		model = model.Where("status", *filter.Status)
	}
	return model
}
