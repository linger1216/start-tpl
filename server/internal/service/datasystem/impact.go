package datasystem

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// DeleteOptions 是删除请求的处理方式。Force 仅管理员可用;Choice 目前只有 cascade。
type DeleteOptions struct {
	Force  bool
	Choice string
}

const DeleteChoiceCascade = "cascade"

func validateDeleteOptions(actor Actor, opts DeleteOptions) error {
	if !opts.Force {
		if opts.Choice != "" {
			return gerror.NewCode(consts.CodeBadRequest, "未强制删除时不能指定处理方式")
		}
		return nil
	}
	if !actor.Admin {
		return gerror.NewCode(consts.CodeForbidden, "只有管理员可以强制删除")
	}
	if opts.Choice != DeleteChoiceCascade {
		return gerror.NewCode(consts.CodeBadRequest, "强制删除必须选择处理方式：cascade")
	}
	return nil
}

func canCascadeDelete(opts DeleteOptions) bool {
	return opts.Force && opts.Choice == DeleteChoiceCascade
}

// PreviewDeleteImpact 预检删除某个数据系统对象时会被哪些配置引用、会连带清理什么。
func PreviewDeleteImpact(ctx context.Context, actor Actor, target string, ids []string) (DeleteImpact, error) {
	result := DeleteImpact{
		Target:       target,
		Targets:      []DeleteImpactItem{},
		Blockers:     []DeleteImpactGroup{},
		Effects:      []DeleteImpactEffect{},
		Choices:      []DeleteImpactChoice{},
		ForceAllowed: actor.Admin,
	}
	if len(ids) == 0 {
		return result, gerror.NewCode(consts.CodeBadRequest, "至少选择一个对象")
	}

	switch target {
	case "data_source":
		var pipelines []entity.DataPipeline
		for _, id := range ids {
			item, err := GetSource(ctx, actor, id)
			if err != nil {
				return DeleteImpact{}, err
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: item.ID, Name: item.Name})
		}
		if err := dao.DataPipeline.Ctx(ctx).WhereIn("source_id", ids).OrderAsc("id").Scan(&pipelines); err != nil {
			return DeleteImpact{}, err
		}
		if len(pipelines) > 0 {
			group := DeleteImpactGroup{Kind: "data_pipeline", Label: "数据治理配置", Count: len(pipelines)}
			for _, row := range pipelines {
				if len(group.Items) < 5 {
					group.Items = append(group.Items, DeleteImpactItem{Id: row.Id, Name: row.Name})
				}
			}
			group.Message = fmt.Sprintf("仍有 %d 个数据治理配置引用此数据源", len(pipelines))
			result.Blockers = append(result.Blockers, group)
		}
		if err := appendCountEffect(ctx, &result, "data_pipeline", "数据治理配置", "delete", dao.DataPipeline.Ctx(ctx).WhereIn("source_id", ids)); err != nil {
			return DeleteImpact{}, err
		}
		mappingIDs, err := mappingIDsBySource(ctx, ids)
		if err != nil {
			return DeleteImpact{}, err
		}
		if len(mappingIDs) > 0 {
			result.Effects = append(result.Effects, DeleteImpactEffect{
				Kind: "data_mapping", Label: "数据映射", Action: "delete", Count: len(mappingIDs),
			})
		}
		if err := appendCountEffect(ctx, &result, "data_raw", "原始数据", "delete", dao.DataRaw.Ctx(ctx).WhereIn("source_id", ids)); err != nil {
			return DeleteImpact{}, err
		}
		if err := appendCountEffect(ctx, &result, "data_source_sync_run", "同步记录", "delete", dao.DataSourceSyncRun.Ctx(ctx).WhereIn("source_id", ids)); err != nil {
			return DeleteImpact{}, err
		}
		if n, err := dao.DataSubjectRecordLink.Ctx(ctx).WhereIn("source_id", ids).Count(); err != nil {
			return DeleteImpact{}, err
		} else if n > 0 {
			result.Effects = append(result.Effects, DeleteImpactEffect{
				Kind: "subject_record_link", Label: "档案关联记录", Action: "delete", Count: n,
			})
		}
		if actor.Admin {
			result.Choices = append(result.Choices, DeleteImpactChoice{
				Key: DeleteChoiceCascade, Label: "强制删除并连带处理引用",
				Description: fmt.Sprintf("同时删除引用它的 %d 个数据治理配置、%d 个数据映射，以及原始数据、同步记录和档案关联。", len(pipelines), len(mappingIDs)),
				Danger:      true,
			})
		}
	case "data_pipeline":
		var mappings []entity.DataMapping
		for _, id := range ids {
			item, err := GetPipeline(ctx, actor, id)
			if err != nil {
				return DeleteImpact{}, err
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: item.ID, Name: item.Name})
		}
		if err := dao.DataMapping.Ctx(ctx).WhereIn("pipeline_id", ids).OrderAsc("id").Scan(&mappings); err != nil {
			return DeleteImpact{}, err
		}
		if len(mappings) > 0 {
			group := DeleteImpactGroup{Kind: "data_mapping", Label: "数据映射", Count: len(mappings)}
			for _, row := range mappings {
				if len(group.Items) < 5 {
					group.Items = append(group.Items, DeleteImpactItem{Id: row.Id, Name: row.Name})
				}
			}
			group.Message = fmt.Sprintf("仍有 %d 个数据映射引用此治理配置", len(mappings))
			result.Blockers = append(result.Blockers, group)
			result.Effects = append(result.Effects, DeleteImpactEffect{
				Kind: "data_mapping", Label: "数据映射", Action: "delete", Count: len(mappings),
			})
			var mappingIDs []string
			for _, row := range mappings {
				mappingIDs = append(mappingIDs, row.Id)
			}
			if n, err := dao.DataSubjectRecordLink.Ctx(ctx).WhereIn("mapping_id", mappingIDs).Count(); err != nil {
				return DeleteImpact{}, err
			} else if n > 0 {
				result.Effects = append(result.Effects, DeleteImpactEffect{
					Kind: "subject_record_link", Label: "档案关联记录", Action: "delete", Count: n,
				})
			}
		}
		if actor.Admin {
			result.Choices = append(result.Choices, DeleteImpactChoice{
				Key: DeleteChoiceCascade, Label: "强制删除并连带删除映射",
				Description: fmt.Sprintf("同时删除引用它的 %d 个数据映射及其档案关联；不会删除原始数据和主体档案。", len(mappings)),
				Danger:      true,
			})
		}
	case "data_mapping":
		for _, id := range ids {
			item, err := GetMapping(ctx, actor, id)
			if err != nil {
				return DeleteImpact{}, err
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: item.ID, Name: item.Name})
		}
		if err := appendLinkEffectByColumn(ctx, &result, "mapping_id", ids); err != nil {
			return DeleteImpact{}, err
		}
	case "data_raw":
		for _, id := range ids {
			item, err := GetRawRecord(ctx, actor, id)
			if err != nil {
				return DeleteImpact{}, err
			}
			name := item.ID
			if len(name) > 12 {
				name = name[:12] + "…"
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: item.ID, Name: name})
		}
		if err := appendLinkEffectByColumn(ctx, &result, "raw_record_id", ids); err != nil {
			return DeleteImpact{}, err
		}
	case "data_subject":
		for _, id := range ids {
			item, err := GetSubject(ctx, id)
			if err != nil {
				return DeleteImpact{}, err
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: item.ID, Name: item.SubjectName})
		}
		if err := appendLinkEffectByColumn(ctx, &result, "subject_id", ids); err != nil {
			return DeleteImpact{}, err
		}
	case "data_subject_type":
		for _, id := range ids {
			var row entity.DataSubjectType
			if err := dao.DataSubjectType.Ctx(ctx).Where("id", id).Scan(&row); err != nil {
				return DeleteImpact{}, err
			}
			if row.Id == "" {
				return DeleteImpact{}, gerror.NewCode(consts.CodeNotFound, "主体类型不存在或不可访问")
			}
			result.Targets = append(result.Targets, DeleteImpactItem{Id: row.Id, Name: row.Name})
			subjectCount, err := dao.DataSubject.Ctx(ctx).Where("subject_type", row.Code).Count()
			if err != nil {
				return DeleteImpact{}, err
			}
			if subjectCount > 0 {
				result.Blockers = append(result.Blockers, DeleteImpactGroup{
					Kind: "data_subject", Label: "主体档案", Count: subjectCount,
					Message: fmt.Sprintf("「%s」下还有 %d 份档案", row.Name, subjectCount),
				})
				result.Effects = append(result.Effects, DeleteImpactEffect{
					Kind: "data_subject", Label: "主体档案", Action: "delete", Count: subjectCount,
				})
			}
			var mappings []entity.DataMapping
			if err := dao.DataMapping.Ctx(ctx).Where("target_subject_type", row.Code).OrderAsc("id").Scan(&mappings); err != nil {
				return DeleteImpact{}, err
			}
			if len(mappings) > 0 {
				group := DeleteImpactGroup{Kind: "data_mapping", Label: "数据映射", Count: len(mappings)}
				for _, item := range mappings {
					if len(group.Items) < 5 {
						group.Items = append(group.Items, DeleteImpactItem{Id: item.Id, Name: item.Name})
					}
				}
				group.Message = fmt.Sprintf("仍有 %d 个数据映射以此类型为目标", len(mappings))
				result.Blockers = append(result.Blockers, group)
				result.Effects = append(result.Effects, DeleteImpactEffect{
					Kind: "data_mapping", Label: "数据映射", Action: "delete", Count: len(mappings),
				})
			}
			if actor.Admin {
				result.Choices = append(result.Choices, DeleteImpactChoice{
					Key: DeleteChoiceCascade, Label: "强制删除并连带删除档案与映射",
					Description: fmt.Sprintf("同时删除该类型下的 %d 份档案、%d 个数据映射及其档案关联，此操作不可恢复。", subjectCount, len(mappings)),
					Danger:      true,
				})
			}
		}
	default:
		return DeleteImpact{}, gerror.NewCode(consts.CodeBadRequest, "不支持的删除对象")
	}
	return result, nil
}

func appendCountEffect(ctx context.Context, result *DeleteImpact, kind, label, action string, model *gdb.Model) error {
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		result.Effects = append(result.Effects, DeleteImpactEffect{
			Kind: kind, Label: label, Action: action, Count: count,
		})
	}
	return nil
}

func appendLinkEffectByColumn(ctx context.Context, result *DeleteImpact, column string, ids []string) error {
	count, err := dao.DataSubjectRecordLink.Ctx(ctx).WhereIn(column, ids).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		result.Effects = append(result.Effects, DeleteImpactEffect{
			Kind: "subject_record_link", Label: "档案关联记录", Action: "delete", Count: count,
		})
	}
	return nil
}

func mappingIDsBySource(ctx context.Context, sourceIDs []string) ([]string, error) {
	var pipelines []entity.DataPipeline
	if err := dao.DataPipeline.Ctx(ctx).WhereIn("source_id", sourceIDs).Fields("id").Scan(&pipelines); err != nil {
		return nil, err
	}
	if len(pipelines) == 0 {
		return nil, nil
	}
	pipelineIDs := make([]string, 0, len(pipelines))
	for _, row := range pipelines {
		pipelineIDs = append(pipelineIDs, row.Id)
	}
	var mappings []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).WhereIn("pipeline_id", pipelineIDs).Fields("id").Scan(&mappings); err != nil {
		return nil, err
	}
	mappingIDs := make([]string, 0, len(mappings))
	for _, row := range mappings {
		mappingIDs = append(mappingIDs, row.Id)
	}
	return mappingIDs, nil
}
