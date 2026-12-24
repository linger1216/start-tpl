package datasystem

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

var subjectTypePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,36}$`)

func SaveSource(ctx context.Context, actor Actor, item Source) (Source, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return Source{}, configError(errors.New("数据源名称不能为空"))
	}
	if item.SourceType == "" {
		item.SourceType = SourceTypeExcel
	}

	dataWrites.Lock()
	defer dataWrites.Unlock()
	// 读取时凭据被打码,保存时收到掩码说明「没改」,沿用库里的原值。
	if item.ID != "" {
		previous, err := sourceConfigDocument(ctx, item.ID)
		if err != nil {
			return Source{}, err
		}
		previousSource, err := GetSource(ctx, actor, item.ID)
		if err != nil {
			return Source{}, err
		}
		if err = requireConfigManager(previousSource.CanManage); err != nil {
			return Source{}, err
		}
		// 类型创建后不可改:原始行与治理步骤都是按读法配置的。
		if previousSource.SourceType != item.SourceType {
			return Source{}, configError(errors.New("数据源类型创建后不能修改"))
		}
		restoreCredentials(&item.Config, &previous)
	}
	if err := ValidateSource(item.SourceType, item.Config); err != nil {
		return Source{}, configError(err)
	}
	// Excel 由人工导入工作簿，不参与自动同步；调度配置一律收敛为手动。
	if item.SourceType == SourceTypeExcel {
		item.Config.Schedule = &SyncSchedule{Mode: "manual"}
	}
	document, err := json.Marshal(item.Config)
	if err != nil {
		return Source{}, err
	}
	nextSync, err := nextSyncTime(item.Config.Schedule, time.Now())
	if err != nil {
		return Source{}, err
	}
	// 停用的源不参与定时:下次同步时间留空,清单里的倒计时也随之停。
	if item.Status != 1 {
		nextSync = nil
	}
	data := do.DataSource{
		Name: item.Name, SourceType: item.SourceType, ConfigJson: string(document),
		Share: item.Share, Status: item.Status, UpdatedBy: actor.ID, NextSyncAt: nextSync,
	}
	if item.ID == "" {
		item.ID = ids.New()
		data.Id, data.CreatedBy = item.ID, actor.ID
		_, err = dao.DataSource.Ctx(ctx).Data(data).Insert()
	} else {
		if err = checkDependentPipelines(ctx, item.ID, item.Status, item.Config); err != nil {
			return Source{}, err
		}
		_, err = dao.DataSource.Ctx(ctx).Where("id", item.ID).Data(data).Update()
	}
	if err != nil {
		return Source{}, err
	}
	if item.ID != "" && (item.Status != 1 || nextSync == nil) {
		// 结构体更新会跳过空字段,清空 next_sync_at 必须显式写 NULL。
		if _, err = dao.DataSource.Ctx(ctx).Where("id", item.ID).Data(map[string]any{"next_sync_at": gdb.Raw("NULL")}).Update(); err != nil {
			return Source{}, err
		}
	}
	clearSyncFingerprint(ctx, item.ID)
	return GetSource(ctx, actor, item.ID)
}

func checkDependentPipelines(ctx context.Context, sourceID string, status int, config SourceConfig) error {
	var rows []entity.DataPipeline
	if err := dao.DataPipeline.Ctx(ctx).Where("source_id", sourceID).Where("status", 1).OrderAsc("id").Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		if status != 1 {
			return dependentConfigError("数据治理配置", row.Name, nil)
		}
		pipeline, err := decodePipeline(row, Actor{})
		if err != nil {
			return err
		}
		if err = ValidatePipeline(config, pipeline.Steps, pipeline.Output); err != nil {
			return dependentConfigError("数据治理配置", row.Name, err)
		}
	}
	return nil
}

func SavePipeline(ctx context.Context, actor Actor, item Pipeline) (Pipeline, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return Pipeline{}, configError(errors.New("数据治理名称不能为空"))
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	source, err := GetSource(ctx, actor, item.SourceID)
	if err != nil {
		return Pipeline{}, err
	}
	if item.Status == 1 && source.Status != 1 {
		return Pipeline{}, gerror.NewCode(consts.CodeConflict, "请先启用数据源")
	}
	if item.Steps == nil {
		item.Steps = []Step{}
	}
	expandPipelineOutputFields(source.Config, item.Steps, &item.Output)
	if err = ValidatePipeline(source.Config, item.Steps, item.Output); err != nil {
		return Pipeline{}, configError(err)
	}
	config, err := json.Marshal(pipelineConfig{Steps: item.Steps, Fields: item.Output})
	if err != nil {
		return Pipeline{}, err
	}
	data := do.DataPipeline{Name: item.Name, SourceId: item.SourceID, ConfigJson: string(config), Share: item.Share, Status: item.Status, UpdatedBy: actor.ID}
	if item.ID == "" {
		item.ID = ids.New()
		data.Id, data.CreatedBy = item.ID, actor.ID
		_, err = dao.DataPipeline.Ctx(ctx).Data(data).Insert()
	} else {
		var previous Pipeline
		previous, err = GetPipeline(ctx, actor, item.ID)
		if err == nil {
			err = requireConfigManager(previous.CanManage)
		}
		if err == nil {
			err = checkDependentMappings(ctx, item.ID, item.Status, item.Output)
		}
		if err == nil {
			_, err = dao.DataPipeline.Ctx(ctx).Where("id", item.ID).Data(data).Update()
		}
	}
	if err != nil {
		return Pipeline{}, err
	}
	clearSyncFingerprint(ctx, item.SourceID)
	return GetPipeline(ctx, actor, item.ID)
}

func checkDependentMappings(ctx context.Context, pipelineID string, status int, output OutputSchema) error {
	var rows []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).Where("pipeline_id", pipelineID).Where("status", 1).OrderAsc("id").Scan(&rows); err != nil {
		return err
	}
	for _, row := range rows {
		if status != 1 {
			return dependentConfigError("数据映射", row.Name, nil)
		}
		mapping, err := decodeMapping(row)
		if err != nil {
			return err
		}
		if err = ValidateMapping(output, mapping.Mapping); err != nil {
			return dependentConfigError("数据映射", row.Name, err)
		}
	}
	return nil
}

func SaveMapping(ctx context.Context, actor Actor, item Mapping) (Mapping, error) {
	item.Name = strings.TrimSpace(item.Name)
	item.TargetSubjectType = strings.TrimSpace(item.TargetSubjectType)
	if item.Name == "" || !subjectTypePattern.MatchString(item.TargetSubjectType) {
		return Mapping{}, configError(errors.New("请填写映射名称及主体类型，类型由字母、数字、下划线或连字符组成"))
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	pipeline, err := GetPipeline(ctx, actor, item.PipelineID)
	if err != nil {
		return Mapping{}, err
	}
	if item.Status == 1 && pipeline.Status != 1 {
		return Mapping{}, gerror.NewCode(consts.CodeConflict, "请先启用数据治理配置")
	}
	if item.Status == 1 || item.ID == "" {
		if _, err = GetSource(ctx, actor, pipeline.SourceID); err != nil {
			return Mapping{}, err
		}
	}
	if err = ValidateMapping(pipeline.Output, item.Mapping); err != nil {
		return Mapping{}, configError(err)
	}
	types, err := ListSubjectTypes(ctx)
	if err != nil {
		return Mapping{}, err
	}
	if err = validateSpatialMappingTargets(item.TargetSubjectType, item.Mapping, types); err != nil {
		return Mapping{}, err
	}
	document, err := json.Marshal(item.Mapping)
	if err != nil {
		return Mapping{}, err
	}
	data := do.DataMapping{Name: item.Name, PipelineId: item.PipelineID, TargetSubjectType: item.TargetSubjectType, MappingJson: string(document), Status: item.Status, UpdatedBy: actor.ID}
	creating := item.ID == ""
	var previous Mapping
	if creating {
		item.ID = ids.New()
		data.Id, data.CreatedBy = item.ID, actor.ID
	} else if previous, err = GetMapping(ctx, actor, item.ID); err != nil {
		return Mapping{}, err
	}
	// 映射写入的字段必须先在主体类型里有定义:把业务键和中文名一起补上,
	// 否则档案只剩英文键,清单列和再次编辑时就会中英文混杂。
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := ensureSubjectTypeFields(ctx, tx, actor.ID, item.TargetSubjectType, mappingSubjectFields(pipeline.Output, item.Mapping)); err != nil {
			return err
		}
		if creating {
			_, err := dao.DataMapping.Ctx(ctx).TX(tx).Data(data).Insert()
			return err
		}
		_, err := dao.DataMapping.Ctx(ctx).TX(tx).Where("id", item.ID).Data(data).Update()
		return err
	})
	if err != nil {
		return Mapping{}, err
	}
	if item.Status != 1 ||
		(previous.ID != "" && mappingMode(previous.Mapping) == mappingModeLink &&
			(mappingMode(item.Mapping) != mappingModeLink || previous.TargetSubjectType != item.TargetSubjectType)) {
		// 停用、改成复制字段或更换目标类型后,旧关联一并清掉。
		if _, cleanupErr := dao.DataSubjectLink.Ctx(ctx).Where("mapping_id", item.ID).Unscoped().Delete(); cleanupErr != nil {
			return Mapping{}, cleanupErr
		}
	}
	clearSyncFingerprint(ctx, pipeline.SourceID)
	return GetMapping(ctx, actor, item.ID)
}

// mappingSubjectFields 把映射用到的目标业务键整理成主体字段定义。
// 中文名和类型取自治理输出,所以映射保存后档案里不会再出现只有英文键的字段。
func mappingSubjectFields(output OutputSchema, mapping MappingConfig) []SubjectFieldSchema {
	fields := make(map[string]OutputField, len(output.Fields))
	for _, field := range output.Fields {
		fields[field.Key] = field
	}
	sources := make(map[string][]string)
	for target, rule := range mapping.FieldMap {
		sources[target] = rule.From
	}
	for _, strategy := range mapping.MatchStrategies {
		for target, from := range strategy.Match {
			// 空间匹配的主体字段必须预先存在且为 GeoJSON 文本/数组,不能按源坐标字段自动兜造。
			if isSpatialMatchMode(matchModeOf(strategy, target)) {
				continue
			}
			sources[target] = []string{from}
		}
	}
	keys := make([]string, 0, len(sources))
	for target := range sources {
		keys = append(keys, target)
	}
	// 按治理输出的顺序排,新字段追加到主体类型时才和源数据同序。
	order := make(map[string]int, len(fields))
	for index, field := range output.Fields {
		order[field.Key] = index
	}
	firstOrder := func(froms []string) (int, bool) {
		for _, from := range froms {
			if index, ok := order[from]; ok {
				return index, true
			}
		}
		return 0, false
	}
	sort.Slice(keys, func(left, right int) bool {
		leftOrder, leftOK := firstOrder(sources[keys[left]])
		rightOrder, rightOK := firstOrder(sources[keys[right]])
		if leftOK != rightOK {
			return leftOK
		}
		if leftOK && leftOrder != rightOrder {
			return leftOrder < rightOrder
		}
		return keys[left] < keys[right]
	})
	additions := make([]SubjectFieldSchema, 0, len(keys))
	for _, target := range keys {
		froms := sources[target]
		label := target
		fieldType := "text"
		if len(froms) == 1 {
			if source, exists := fields[froms[0]]; exists {
				if source.Label != "" {
					label = source.Label
				}
				if source.Type != "" {
					fieldType = source.Type
				}
			}
		} else {
			labels := make([]string, 0, len(froms))
			allNumber := true
			for _, from := range froms {
				source, exists := fields[from]
				if !exists || source.Type != "number" {
					allNumber = false
				}
				if exists && source.Label != "" {
					labels = append(labels, source.Label)
				}
			}
			if len(labels) > 0 {
				label = strings.Join(labels, " + ")
			}
			if allNumber {
				fieldType = "number"
			}
		}
		additions = append(additions, SubjectFieldSchema{Key: target, Label: label, Type: fieldType, Fixed: true})
	}
	return additions
}

func RemoveSources(ctx context.Context, actor Actor, ids []string, opts DeleteOptions) (int, error) {
	if err := validateDeleteOptions(actor, opts); err != nil {
		return 0, err
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	removed := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			item, err := GetSource(ctx, actor, id)
			if err != nil {
				return err
			}
			if err = requireConfigManager(item.CanManage); err != nil {
				return err
			}
		}
		var pipelines []entity.DataPipeline
		if err := dao.DataPipeline.Ctx(ctx).WhereIn("source_id", ids).Fields("id, name").Scan(&pipelines); err != nil {
			return err
		}
		if len(pipelines) > 0 && !canCascadeDelete(opts) {
			return gerror.NewCodef(consts.CodeConflict, "数据治理配置「%s」仍引用此数据源，请先调整或删除该配置", pipelines[0].Name)
		}
		mappingIDs, err := mappingIDsBySource(ctx, ids)
		if err != nil {
			return err
		}
		if _, err = dao.DataSubjectLink.Ctx(ctx).TX(tx).WhereIn("source_id", ids).Unscoped().Delete(); err != nil {
			return err
		}
		if _, err = dao.DataRaw.Ctx(ctx).TX(tx).WhereIn("source_id", ids).Delete(); err != nil {
			return err
		}
		if _, err = dao.DataLog.Ctx(ctx).TX(tx).WhereIn("source_id", ids).Delete(); err != nil {
			return err
		}
		if canCascadeDelete(opts) && len(pipelines) > 0 {
			if len(mappingIDs) > 0 {
				if _, err = dao.DataSubjectLink.Ctx(ctx).TX(tx).WhereIn("mapping_id", mappingIDs).Unscoped().Delete(); err != nil {
					return err
				}
			}
			pipelineIDs := make([]string, 0, len(pipelines))
			for _, row := range pipelines {
				pipelineIDs = append(pipelineIDs, row.Id)
			}
			if _, err = dao.DataMapping.Ctx(ctx).TX(tx).WhereIn("pipeline_id", pipelineIDs).Delete(); err != nil {
				return err
			}
			if _, err = dao.DataPipeline.Ctx(ctx).TX(tx).WhereIn("id", pipelineIDs).Delete(); err != nil {
				return err
			}
		}
		result, err := dao.DataSource.Ctx(ctx).TX(tx).WhereIn("id", ids).Delete()
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		removed = int(count)
		return err
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}

func RemovePipelines(ctx context.Context, actor Actor, ids []string, opts DeleteOptions) (int, error) {
	if err := validateDeleteOptions(actor, opts); err != nil {
		return 0, err
	}
	dataWrites.Lock()
	defer dataWrites.Unlock()
	removed := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			item, err := GetPipeline(ctx, actor, id)
			if err != nil {
				return err
			}
			if err = requireConfigManager(item.CanManage); err != nil {
				return err
			}
		}
		var mappings []entity.DataMapping
		if err := dao.DataMapping.Ctx(ctx).WhereIn("pipeline_id", ids).Fields("id, name").Scan(&mappings); err != nil {
			return err
		}
		if len(mappings) > 0 && !canCascadeDelete(opts) {
			return gerror.NewCodef(consts.CodeConflict, "数据映射「%s」仍引用此治理配置，请先调整或删除该配置", mappings[0].Name)
		}
		if canCascadeDelete(opts) && len(mappings) > 0 {
			mappingIDs := make([]string, 0, len(mappings))
			for _, row := range mappings {
				mappingIDs = append(mappingIDs, row.Id)
			}
			if _, err := dao.DataSubjectLink.Ctx(ctx).TX(tx).WhereIn("mapping_id", mappingIDs).Unscoped().Delete(); err != nil {
				return err
			}
			if _, err := dao.DataMapping.Ctx(ctx).TX(tx).WhereIn("pipeline_id", ids).Delete(); err != nil {
				return err
			}
		}
		result, err := dao.DataPipeline.Ctx(ctx).TX(tx).WhereIn("id", ids).Delete()
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		removed = int(count)
		return err
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}

func RemoveMappings(ctx context.Context, actor Actor, ids []string) (int, error) {
	dataWrites.Lock()
	defer dataWrites.Unlock()
	removed := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			if _, err := GetMapping(ctx, actor, id); err != nil {
				return err
			}
		}
		result, err := dao.DataMapping.Ctx(ctx).TX(tx).WhereIn("id", ids).Delete()
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		removed = int(count)
		if removed == 0 {
			return nil
		}
		// 关联是映射算出来的派生数据,映射没了就不该继续挂在档案上。
		_, err = dao.DataSubjectLink.Ctx(ctx).TX(tx).WhereIn("mapping_id", ids).Unscoped().Delete()
		return err
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}

func removeDataRecords(ctx context.Context, ids []string, model func(context.Context) *gdb.Model, check func(context.Context, string) error) (int, error) {
	dataWrites.Lock()
	defer dataWrites.Unlock()
	removed := 0
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			if err := check(ctx, id); err != nil {
				return err
			}
		}
		result, err := model(ctx).TX(tx).WhereIn("id", ids).Delete()
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		removed = int(count)
		return err
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}

// sourceConfigDocument 读未打码的配置,只给保存流程做凭据回填。
func sourceConfigDocument(ctx context.Context, sourceID string) (SourceConfig, error) {
	var row entity.DataSource
	if err := dao.DataSource.Ctx(ctx).Where("id", sourceID).Scan(&row); err != nil {
		return SourceConfig{}, err
	}
	var config SourceConfig
	if strings.TrimSpace(row.ConfigJson) == "" {
		return config, nil
	}
	return config, json.Unmarshal([]byte(row.ConfigJson), &config)
}

// restoreCredentials 把前端传来的掩码换回库里的原值;空值同样视为「沿用」。
func restoreCredentials(next *SourceConfig, previous *SourceConfig) {
	if next.HookToken == "" || next.HookToken == maskedCredential {
		next.HookToken = previous.HookToken
	}
	if next.HTTP != nil {
		if next.HTTP.Token == "" || next.HTTP.Token == maskedCredential {
			next.HTTP.Token = previousHTTPToken(previous)
		}
	}
	if next.Database != nil {
		if next.Database.Password == "" || next.Database.Password == maskedCredential {
			next.Database.Password = previousDatabasePassword(previous)
		}
	}
}

func previousHTTPToken(config *SourceConfig) string {
	if config.HTTP == nil {
		return ""
	}
	return config.HTTP.Token
}

func previousDatabasePassword(config *SourceConfig) string {
	if config.Database == nil {
		return ""
	}
	return config.Database.Password
}
