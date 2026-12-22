package bi

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/bi"
)

// resourceKind 描述一张资源表的名称与对应分享目标类型。
type resourceKind struct {
	table      string
	targetType string
}

var (
	dataSourceKind   = resourceKind{table: "bi_data_source"}
	groupMappingKind = resourceKind{table: "bi_group_mapping"}
	filterKind       = resourceKind{table: "bi_filter"}
	metricKind       = resourceKind{table: "bi_metric", targetType: bi.TargetTypeMetric}
	sheetKind        = resourceKind{table: "bi_sheet", targetType: bi.TargetTypeSheet}
	reportKind       = resourceKind{table: "bi_report", targetType: bi.TargetTypeReport}
)

// visibleResourceCondition 生成可见性 SQL 条件与参数:
// 管理员不过滤;普通用户可见本人创建、share=1 或收到有效分享的记录。
func visibleResourceCondition(actor Actor, sharedTargetIDs []string) (string, []any) {
	if actor.Admin {
		return "", nil
	}
	condition := "(created_by = ? OR share = 1"
	args := []any{actor.ID}
	if len(sharedTargetIDs) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(sharedTargetIDs)), ",")
		condition += " OR id IN (" + placeholders + ")"
		for _, id := range sharedTargetIDs {
			args = append(args, id)
		}
	}
	condition += ")"
	return condition, args
}

// shareTargetIDs 查询 bi_share 中用户相关的目标 ID。
// incoming=true 时查「分享给我」的有效授权;false 时查「我分享出去」的记录。
func shareTargetIDs(ctx context.Context, targetType, userID string, incoming bool) ([]string, error) {
	if targetType == "" || strings.TrimSpace(userID) == "" {
		return nil, nil
	}
	model := g.DB().Model("bi_share").
		WhereNull("deleted_at").
		Where("status", 1).
		Where("target_type", targetType)
	if incoming {
		model = model.Where("to_user_id", userID).Where("permission", "ALLOW")
	} else {
		model = model.Where("from_user_id", userID)
	}
	records, err := model.Fields("target_id").OrderAsc("created_at").All()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(records))
	seen := map[string]bool{}
	for _, record := range records {
		id := recordString(record, "target_id")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

// visibleResourceModel 返回当前调用方可见的资源查询。
func visibleResourceModel(ctx context.Context, kind resourceKind, actor Actor) (*gdb.Model, error) {
	model := g.DB().Model(kind.table).WhereNull("deleted_at")
	if actor.Admin {
		return model, nil
	}
	sharedIDs, err := shareTargetIDs(ctx, kind.targetType, actor.ID, true)
	if err != nil {
		return nil, err
	}
	condition, args := visibleResourceCondition(actor, sharedIDs)
	return model.Where(condition, args...), nil
}

// applyResourceScope 按 all/owned/sharedByMe/sharedToMe 收敛列表查询。
func applyResourceScope(ctx context.Context, model *gdb.Model, kind resourceKind, actor Actor, scope string) (*gdb.Model, error) {
	switch strings.TrimSpace(scope) {
	case bi.ScopeOwned:
		return model.Where("created_by", actor.ID), nil
	case bi.ScopeSharedByMe:
		ids, err := shareTargetIDs(ctx, kind.targetType, actor.ID, false)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return model.Where("1 = 0"), nil
		}
		return model.WhereIn("id", ids), nil
	case bi.ScopeSharedToMe:
		ids, err := shareTargetIDs(ctx, kind.targetType, actor.ID, true)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return model.Where("1 = 0"), nil
		}
		return model.WhereIn("id", ids), nil
	default:
		if actor.Admin {
			return model, nil
		}
		sharedIDs, err := shareTargetIDs(ctx, kind.targetType, actor.ID, true)
		if err != nil {
			return nil, err
		}
		condition, args := visibleResourceCondition(actor, sharedIDs)
		return model.Where(condition, args...), nil
	}
}

// visibleResourceRecord 读取一条可见资源记录,不存在或不可见时返回 404。
func visibleResourceRecord(ctx context.Context, kind resourceKind, actor Actor, id, label string) (gdb.Record, error) {
	model, err := visibleResourceModel(ctx, kind, actor)
	if err != nil {
		return nil, err
	}
	record, err := model.Where("id", id).One()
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
