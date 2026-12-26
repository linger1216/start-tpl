package datasystem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/entity"
)

// Writes across all four tables share one gate in the single data-system writer.
var dataWrites sync.Mutex

type ListFilter struct {
	Page, PageSize int
	Keyword        string
	Status         *int
	ParentID       string
	SubjectType    string
	FieldFilters   []SubjectFieldFilter
}

func pageBounds(page, size int) (int, int) {
	if size <= 0 {
		size = 20
	}
	return max(1, min(page, 1_000_000)), min(size, 100)
}

// PageBounds 把请求页码收敛到服务端分页范围,供内存分页的资源(如算子目录)共用。
func PageBounds(page, size int) (int, int) { return pageBounds(page, size) }

func listDataRows[E any](model *gdb.Model, nameColumn string, filter ListFilter, fields ...any) ([]E, int, error) {
	if term := strings.TrimSpace(filter.Keyword); term != "" {
		model = model.WhereLike(nameColumn, "%"+term+"%")
	}
	if filter.Status != nil {
		model = model.Where("status", *filter.Status)
	}
	total, err := model.Count()
	if err != nil {
		return nil, 0, err
	}
	page, size := pageBounds(filter.Page, filter.PageSize)
	rows := make([]E, 0)
	if total > 0 {
		err = model.Fields(fields...).OrderAsc(nameColumn).OrderAsc("id").Page(page, size).Scan(&rows)
	}
	return rows, total, err
}

func dataRecord[E any](model *gdb.Model, label string) (E, error) {
	var value E
	record, err := model.One()
	if err != nil {
		return value, err
	}
	if record.IsEmpty() {
		return value, gerror.NewCodef(consts.CodeNotFound, "%s不存在或不可访问", label)
	}
	return value, record.Struct(&value)
}

func dataResources[E, T any](rows []E, decode func(E) (T, error)) ([]T, error) {
	results := make([]T, 0, len(rows))
	for _, row := range rows {
		item, err := decode(row)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, nil
}

func visibleSources(ctx context.Context, actor Actor) *gdb.Model {
	model := dao.DataSource.Ctx(ctx)
	if !actor.Admin {
		model = model.Where(model.Builder().Where("created_by", actor.ID).WhereOr("share", 1))
	}
	return model
}

func visiblePipelines(ctx context.Context, actor Actor) *gdb.Model {
	model := dao.DataPipeline.Ctx(ctx)
	if actor.Admin {
		return model
	}
	// Owners can manage their own Pipeline after a source grant is withdrawn.
	// Reuse of a shared Pipeline still requires access to its source.
	shared := model.Builder().Where("share", 1).WhereIn("source_id", visibleSources(ctx, actor).Fields("id"))
	return model.Where(model.Builder().Where("created_by", actor.ID).WhereOr(shared))
}

func visibleMappings(ctx context.Context, actor Actor) *gdb.Model {
	return dao.DataMapping.Ctx(ctx).WhereIn("pipeline_id", visiblePipelines(ctx, actor).Fields("id"))
}

func configMetadata(createdBy, updatedBy string, createdAt, updatedAt *gtime.Time) Metadata {
	return Metadata{CreatedBy: createdBy, UpdatedBy: updatedBy, CreatedAt: createdAt, UpdatedAt: updatedAt}
}

func decodeSource(row entity.DataSource, actor Actor) (Source, error) {
	result := Source{
		Metadata: configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:       row.Id, Name: row.Name, SourceType: row.SourceType, Status: row.Status,
		Share: row.Share, CanManage: actor.Admin || actor.ID == row.CreatedBy,
		NextSyncAt:   row.NextSyncAt,
		HealthStatus: row.HealthStatus, HealthError: row.HealthError, HealthCheckedAt: row.HealthCheckedAt,
	}
	if err := json.Unmarshal([]byte(row.ConfigJson), &result.Config); err != nil {
		return result, err
	}
	maskSourceCredentials(&result.Config)
	return result, nil
}

// maskSourceCredentials 抹掉凭据:接口一律不回显口令与密码,只用不读。
func maskSourceCredentials(config *SourceConfig) {
	config.HookToken = ""
	if config.HTTP != nil && config.HTTP.Token != "" {
		config.HTTP.Token = maskedCredential
	}
	if config.Database != nil && config.Database.Password != "" {
		config.Database.Password = maskedCredential
	}
}

// pipelineConfig 是 data_pipeline.config_json 的精简结构:步骤与输出字段合并存一份。
type pipelineConfig struct {
	Steps  []Step       `json:"steps"`
	Fields OutputSchema `json:"fields"`
}

func decodePipeline(row entity.DataPipeline, actor Actor) (Pipeline, error) {
	result := Pipeline{
		Metadata: configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:       row.Id, Name: row.Name, SourceID: row.SourceId, Status: row.Status,
		Share: row.Share, CanManage: actor.Admin || actor.ID == row.CreatedBy,
	}
	var config pipelineConfig
	if row.ConfigJson != "" {
		if err := json.Unmarshal([]byte(row.ConfigJson), &config); err != nil {
			return result, err
		}
	}
	result.Steps = config.Steps
	result.Output = config.Fields
	return result, nil
}

func decodeMapping(row entity.DataMapping) (Mapping, error) {
	result := Mapping{
		Metadata: configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:       row.Id, Name: row.Name, PipelineID: row.PipelineId, Status: row.Status, TargetSubjectType: row.TargetSubjectType,
	}
	if err := json.Unmarshal([]byte(row.MappingJson), &result.Mapping); err != nil {
		return result, err
	}
	for key, field := range result.Mapping.FieldMap {
		normalizePresence(&field)
		result.Mapping.FieldMap[key] = field
	}
	return result, nil
}

func decodeSubject(row entity.DataSubject) (Subject, error) {
	result := Subject{
		Metadata: configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:       row.Id, Status: row.Status, SubjectType: row.SubjectType,
	}
	if row.UpdatedAt != nil {
		result.UpdatedAt = row.UpdatedAt.Time.UTC().Format("2006-01-02T15:04:05.000000Z")
	}
	if row.AttrsJson != "" {
		if err := json.Unmarshal([]byte(row.AttrsJson), &result.Attrs); err != nil {
			return result, err
		}
	}
	// 名称不落库:从类型字段里的姓名/名称实时取,没有就是空。
	result.SubjectName = subjectNameFromAttrs(result.Attrs)
	return result, nil
}

// subjectNameFromAttrs 是档案名的唯一来源:字段键命中姓名/名称就取它的值。
func subjectNameFromAttrs(attrs map[string]Attribute) string {
	keys := make([]string, 0, len(attrs))
	for key := range attrs {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		if !subjectNameKey(key) {
			continue
		}
		if text := governedText(attrs[key].Value); text != "" {
			return text
		}
	}
	return ""
}

func ListSources(ctx context.Context, actor Actor, filter ListFilter) ([]Source, int, error) {
	rows, total, err := listDataRows[entity.DataSource](visibleSources(ctx, actor), "name", filter)
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, func(row entity.DataSource) (Source, error) { return decodeSource(row, actor) })
	if err != nil {
		return nil, 0, err
	}
	if err = attachLastSync(ctx, results); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// attachLastSync 用最近一次同步记录补上只读的同步状态。一页几十个源,按
// (source_id, created_at) 索引逐个取最新一条,比整表聚合简单。
func attachLastSync(ctx context.Context, sources []Source) error {
	for index := range sources {
		at, status, message, found, err := lastSync(ctx, sources[index].ID)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		sources[index].LastSyncedAt = at
		sources[index].LastSyncStatus = status
		sources[index].LastSyncError = message
	}
	return nil
}

func lastSync(ctx context.Context, sourceID string) (*gtime.Time, string, string, bool, error) {
	var run entity.DataLog
	// 只认跑完的记录:排队中和运行中的那条不代表「上次同步」,否则详情会显示成还没同步过。
	err := dao.DataLog.Ctx(ctx).Where("source_id", sourceID).
		WhereIn("run_status", []string{SyncStatusSuccess, SyncStatusFailed}).
		OrderDesc("created_at").OrderDesc("id").Limit(1).Scan(&run)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", "", false, nil
	}
	if err != nil {
		return nil, "", "", false, err
	}
	if run.Id == "" {
		return nil, "", "", false, nil
	}
	at := run.FinishedAt
	if at == nil {
		at = run.StartedAt
	}
	return at, run.RunStatus, run.Error, true, nil
}

func ListPipelines(ctx context.Context, actor Actor, filter ListFilter) ([]Pipeline, int, error) {
	model := visiblePipelines(ctx, actor)
	if filter.ParentID != "" {
		model = model.Where("source_id", filter.ParentID)
	}
	rows, total, err := listDataRows[entity.DataPipeline](model, "name", filter)
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, func(row entity.DataPipeline) (Pipeline, error) { return decodePipeline(row, actor) })
	return results, total, err
}

func ListMappings(ctx context.Context, actor Actor, filter ListFilter) ([]Mapping, int, error) {
	model := visibleMappings(ctx, actor)
	if filter.ParentID != "" {
		model = model.Where("pipeline_id", filter.ParentID)
	}
	if filter.SubjectType != "" {
		model = model.Where("target_subject_type", filter.SubjectType)
	}
	rows, total, err := listDataRows[entity.DataMapping](model, "name", filter)
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, decodeMapping)
	return results, total, err
}

func ListSubjects(ctx context.Context, filter ListFilter) ([]Subject, int, error) {
	// 在建的档案也进清单:没有值只是还没写入数据,不等于它不是档案。
	// 只认字段结构的那几份「类型定义」档案建库时就是停用状态,不出现在清单里。
	model := dao.DataSubject.Ctx(ctx).Where("status", 1)
	if filter.SubjectType != "" {
		model = model.Where("subject_type", filter.SubjectType)
	}
	if err := ValidateSubjectFieldFilters(filter.FieldFilters); err != nil {
		return nil, 0, err
	}
	for _, item := range filter.FieldFilters {
		condition, args := subjectFieldFilterWhere(item)
		model = model.Where(condition, args...)
	}
	// 固定字段要进清单列,所以列表带上属性值;关键字按固定字段搜,绝不落到 created_at 上。
	if term := strings.TrimSpace(filter.Keyword); term != "" {
		condition, args, err := fixedFieldSearch(ctx, filter.SubjectType, term)
		if err != nil {
			return nil, 0, err
		}
		if condition != "" {
			model = model.Where(condition, args...)
		} else {
			// 没有可搜索的固定字段时关键字不能匹配任何行，也不能退化成无过滤。
			model = model.Where("1 = 0")
		}
		filter.Keyword = ""
	}
	rows, total, err := listDataRows[entity.DataSubject](model, "created_at", filter,
		"id, subject_type, attrs_json, status, created_at, updated_at, created_by, updated_by")
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, decodeSubject)
	return results, total, err
}

// SubjectTypeCounts 按主体类型汇总档案数,给数据流程页做链路计数,避免拉全部档案。
func SubjectTypeCounts(ctx context.Context) ([]SubjectTypeCount, error) {
	records, err := dao.DataSubject.DB().GetAll(ctx,
		"SELECT subject_type AS type, COUNT(*) AS total, MIN(id) AS first_id FROM data_subject WHERE status = 1 AND deleted_at IS NULL GROUP BY subject_type ORDER BY subject_type")
	if err != nil {
		return nil, err
	}
	rows := make([]SubjectTypeCount, 0, len(records))
	for _, record := range records {
		rows = append(rows, SubjectTypeCount{
			Type: record["type"].String(), Total: record["total"].Int(), FirstID: record["first_id"].String(),
		})
	}
	return rows, nil
}

// fixedFieldSearch 在固定字段取值上做模糊匹配;指定类型只搜该类型,未指定则逐类型分组 OR。
func fixedFieldSearch(ctx context.Context, subjectType, term string) (string, []any, error) {
	like := "%" + convert.EscapeLike(term) + "%"
	model := dao.DataSubjectType.Ctx(ctx).Fields("code, fields_json")
	if subjectType != "" {
		model = model.Where("code", subjectType)
	}
	var types []entity.DataSubjectType
	if err := model.Scan(&types); err != nil {
		return "", nil, err
	}
	parts := make([]string, 0, len(types))
	args := make([]any, 0, len(types))
	for _, item := range types {
		var fields []SubjectFieldSchema
		if err := json.Unmarshal([]byte(item.FieldsJson), &fields); err != nil {
			return "", nil, fmt.Errorf("类型「%s」的字段定义损坏: %w", item.Code, err)
		}
		fieldParts := make([]string, 0, len(fields))
		for _, field := range fields {
			if !field.Fixed {
				continue
			}
			fieldParts = append(fieldParts, "JSON_UNQUOTE(JSON_EXTRACT(attrs_json, ?)) LIKE ? ESCAPE '!'")
		}
		if len(fieldParts) == 0 {
			continue
		}
		condition := "(" + strings.Join(fieldParts, " OR ") + ")"
		if subjectType == "" {
			condition = "(subject_type = ? AND " + condition + ")"
		}
		parts = append(parts, condition)
		if subjectType == "" {
			args = append(args, item.Code)
		}
		for _, field := range fields {
			if field.Fixed {
				args = append(args, subjectValueJSONPath(field.Key), like)
			}
		}
	}
	if len(parts) == 0 {
		return "", nil, nil
	}
	return "(" + strings.Join(parts, " OR ") + ")", args, nil
}

func GetSource(ctx context.Context, actor Actor, id string) (Source, error) {
	row, err := dataRecord[entity.DataSource](visibleSources(ctx, actor).Where("id", id), "数据源")
	if err != nil {
		return Source{}, err
	}
	source, err := decodeSource(row, actor)
	if err != nil {
		return source, err
	}
	at, status, message, found, err := lastSync(ctx, id)
	if err != nil {
		return source, err
	}
	if found {
		source.LastSyncedAt = at
		source.LastSyncStatus = status
		source.LastSyncError = message
	}
	return source, nil
}

func GetPipeline(ctx context.Context, actor Actor, id string) (Pipeline, error) {
	row, err := dataRecord[entity.DataPipeline](visiblePipelines(ctx, actor).Where("id", id), "数据治理配置")
	if err != nil {
		return Pipeline{}, err
	}
	return decodePipeline(row, actor)
}

func GetMapping(ctx context.Context, actor Actor, id string) (Mapping, error) {
	row, err := dataRecord[entity.DataMapping](visibleMappings(ctx, actor).Where("id", id), "数据映射")
	if err != nil {
		return Mapping{}, err
	}
	return decodeMapping(row)
}

func GetSubject(ctx context.Context, id string) (Subject, error) {
	model := dao.DataSubject.Ctx(ctx).FieldsEx("history_json").Where("id", id)
	row, err := dataRecord[entity.DataSubject](model, "主体档案")
	if err != nil {
		return Subject{}, err
	}
	return decodeSubject(row)
}

func configError(err error) error {
	return gerror.NewCode(consts.CodeBadRequest, err.Error())
}

func dependentConfigError(label, name string, cause error) error {
	message := fmt.Sprintf("启用的%s「%s」依赖此配置", label, name)
	if cause != nil {
		message += "，" + cause.Error()
	}
	return gerror.NewCode(consts.CodeConflict, message)
}

func requireConfigManager(canManage bool) error {
	if !canManage {
		return gerror.NewCode(consts.CodeForbidden, "只有配置创建者或管理员可以修改")
	}
	return nil
}
