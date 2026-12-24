package v1

import (
	"encoding/json"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/model/datasystem"
)

type DataPageReq struct {
	Page     int    `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize int    `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
	Keyword  string `json:"keyword" p:"关键字" v:"max-length:128"`
	Status   *int   `json:"status" p:"状态" v:"in:0,1"`
}

type DataSource struct {
	CommonDto
	datasystem.Source
}

type DataSourceInput struct {
	SourceType string                  `json:"sourceType" p:"数据源类型" v:"in:excel,http,database"`
	Name       string                  `json:"name" p:"名称" v:"required|max-length:128"`
	Config     datasystem.SourceConfig `json:"config" p:"数据源配置"`
	Share      int                     `json:"share" p:"共享" v:"in:0,1"`
	Status     *int                    `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataSourcesReq struct {
	g.Meta `path:"/data-sources" method:"get" tags:"DataSystem" summary:"数据源列表"`
	DataPageReq
}
type ListDataSourcesRes struct {
	Rows  []DataSource `json:"rows"`
	Total int          `json:"total"`
}

type GetDataSourceReq struct {
	g.Meta `path:"/data-sources/{id}" method:"get" tags:"DataSystem" summary:"数据源详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataSourceRes = DataSource

type CreateDataSourceReq struct {
	g.Meta `path:"/data-sources" method:"post" tags:"DataSystem" summary:"新建数据源"`
	DataSourceInput
}
type CreateDataSourceRes = DataSource

type UpdateDataSourceReq struct {
	g.Meta `path:"/data-sources/{id}" method:"put" tags:"DataSystem" summary:"编辑数据源"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataSourceInput
}
type UpdateDataSourceRes = DataSource

type RemoveDataSourcesReq struct {
	g.Meta `path:"/data-sources" method:"delete" tags:"DataSystem" summary:"删除数据源"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
	Force  bool   `json:"force" in:"query" p:"管理员强制删除"`
	Choice string `json:"choice" in:"query" p:"处理方式" v:"in:cascade"`
}
type RemoveDataSourcesRes = RemovedRes

// DataOperator 是代码注册的算子目录条目,不是数据库记录:没有状态/共享/管理权。
type DataOperator = datasystem.OperatorDef

type ListDataOperatorsReq struct {
	g.Meta `path:"/data-operators" method:"get" tags:"DataSystem" summary:"数据算子列表"`
	DataPageReq
}
type ListDataOperatorsRes struct {
	Rows  []DataOperator `json:"rows"`
	Total int            `json:"total"`
}

type GetDataOperatorReq struct {
	g.Meta `path:"/data-operators/{id}" method:"get" tags:"DataSystem" summary:"数据算子详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:64"`
}
type GetDataOperatorRes = DataOperator

type PreviewDataOperatorReq struct {
	g.Meta  `path:"/data-operators/{id}/previews" method:"post" tags:"DataSystem" summary:"预览数据算子效果"`
	Id      string              `json:"id" in:"path" p:"ID" v:"required|max-length:64"`
	Samples []map[string]string `json:"samples" p:"样例输入" v:"max-length:20"`
	Params  map[string]string   `json:"params" p:"算子参数"`
}
type PreviewDataOperatorRes struct {
	Samples []datasystem.OperatorSample `json:"samples"`
}

type PreviewSourceFieldValuesReq struct {
	g.Meta   `path:"/data-sources/{id}/field-values" method:"get" tags:"DataSystem" summary:"查看字段样例值"`
	Id       string `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
	FieldKey string `json:"fieldKey" in:"query" p:"字段业务键" v:"required|max-length:128"`
	Limit    int    `json:"limit" in:"query" p:"条数" v:"min:1|max:50"`
}
type PreviewSourceFieldValuesRes struct {
	Values []string `json:"values"`
}

type PreviewSourceFieldSamplesReq struct {
	g.Meta `path:"/data-sources/{id}/field-samples" method:"get" tags:"DataSystem" summary:"查看数据源全部字段样例值"`
	Id     string `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
	Limit  int    `json:"limit" in:"query" p:"条数" v:"min:1|max:50"`
}
type PreviewSourceFieldSamplesRes struct {
	Samples map[string][]string `json:"samples"`
}

type PreviewPipelineStepsReq struct {
	g.Meta `path:"/data-sources/{id}/step-previews" method:"post" tags:"DataSystem" summary:"预览治理步骤效果"`
	Id     string            `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
	Steps  []datasystem.Step `json:"steps" p:"治理步骤"`
	Target int               `json:"target" p:"目标步骤" v:"min:0|max:99"`
	// First 是目标步骤所在算子链的首步序号,用来取这一行进入链之前的原值。
	First int `json:"first" p:"链首步骤" v:"min:0|max:99"`
	Limit int `json:"limit" p:"条数" v:"min:1|max:50"`
}
type PreviewPipelineStepsRes struct {
	Rows []datasystem.StepPreviewRow `json:"rows"`
}

type ListDataSubjectTypesReq struct {
	g.Meta `path:"/data-subject-types" method:"get" tags:"DataSystem" summary:"主体类型的字段定义"`
}
type ListDataSubjectTypesRes struct {
	Rows []datasystem.SubjectTypeSchema `json:"rows"`
}

type SubjectTypeInput struct {
	Code   string                          `json:"code" p:"类型码" v:"required|max-length:36"`
	Name   string                          `json:"name" p:"显示名" v:"required|max-length:128"`
	Fields []datasystem.SubjectFieldSchema `json:"fields" p:"字段定义"`
}
type CreateDataSubjectTypeReq struct {
	g.Meta `path:"/data-subject-types" method:"post" tags:"DataSystem" summary:"新建主体类型"`
	SubjectTypeInput
}
type CreateDataSubjectTypeRes = datasystem.SubjectTypeSchema
type UpdateDataSubjectTypeReq struct {
	g.Meta `path:"/data-subject-types/{id}" method:"put" tags:"DataSystem" summary:"修改主体类型"`
	Id     string `json:"id" in:"path" p:"类型 ID" v:"required|max-length:36"`
	SubjectTypeInput
}
type UpdateDataSubjectTypeRes = datasystem.SubjectTypeSchema
type DeleteDataSubjectTypeReq struct {
	g.Meta `path:"/data-subject-types/{id}" method:"delete" tags:"DataSystem" summary:"删除主体类型"`
	Id     string `json:"id" in:"path" p:"类型 ID" v:"required|max-length:36"`
	Force  bool   `json:"force" in:"query" p:"管理员强制删除"`
	Choice string `json:"choice" in:"query" p:"处理方式" v:"in:cascade"`
}
type DeleteDataSubjectTypeRes struct{}

type ListDataSubjectTypeExtensionsReq struct {
	g.Meta `path:"/data-subject-types/{id}/extensions" method:"get" tags:"DataSystem" summary:"主体类型的扩展字段"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}

type ListDataSubjectTypeExtensionsRes struct {
	Rows []datasystem.SubjectFieldUsage `json:"rows"`
}

type PreviewMappingReq struct {
	g.Meta            `path:"/data-pipelines/{id}/mapping-previews" method:"post" tags:"DataSystem" summary:"试跑一份映射"`
	Id                string                   `json:"id" in:"path" p:"数据治理 ID" v:"required|max-length:36"`
	TargetSubjectType string                   `json:"targetSubjectType" p:"目标主体" v:"required|max-length:36"`
	Mapping           datasystem.MappingConfig `json:"mapping" v:"required"`
	Limit             int                      `json:"limit" p:"读取行数" v:"min:1|max:200"`
}

type PreviewMappingRes struct {
	datasystem.MappingPreview
}

type PreviewPipelineRowsReq struct {
	g.Meta `path:"/data-pipelines/{id}/row-previews" method:"get" tags:"DataSystem" summary:"预览治理输出数据"`
	Id     string `json:"id" in:"path" p:"数据治理 ID" v:"required|max-length:36"`
	Limit  int    `json:"limit" in:"query" p:"条数" v:"min:1|max:50"`
}
type PreviewPipelineRowsRes struct {
	Fields []datasystem.OutputField `json:"fields"`
	Rows   []map[string]string      `json:"rows"`
}

type PreviewDataSourceScheduleReq struct {
	g.Meta          `path:"/data-sources/schedule-previews" method:"post" tags:"DataSystem" summary:"预览调度运行时间"`
	Mode            string `json:"mode" p:"调度方式" v:"in:manual,interval,cron"`
	IntervalSeconds int    `json:"intervalSeconds" p:"间隔秒数"`
	Cron            string `json:"cron" p:"Cron 表达式" v:"max-length:128"`
}
type PreviewDataSourceScheduleRes struct {
	Times []string `json:"times"`
}

type PreviewHTTPSourceReq struct {
	g.Meta `path:"/data-sources/http-previews" method:"post" tags:"DataSystem" summary:"试调接口并推断参数"`
	HTTP   *datasystem.HTTPSource `json:"http" p:"接口配置" v:"required"`
}
type PreviewHTTPSourceRes struct {
	datasystem.HTTPProbe
}

type PreviewDatabaseSourceReq struct {
	g.Meta   `path:"/data-sources/database-previews" method:"post" tags:"DataSystem" summary:"测试数据库连接并列出列"`
	Database *datasystem.DatabaseSource `json:"database" v:"required"`
}
type PreviewDatabaseSourceRes struct {
	datasystem.DatabaseProbe
}

type DataPipeline struct {
	CommonDto
	datasystem.Pipeline
}

type DataPipelineInput struct {
	Name     string                  `json:"name" p:"名称" v:"required|max-length:128"`
	SourceId string                  `json:"sourceId" p:"数据源 ID" v:"required|max-length:36"`
	Steps    []datasystem.Step       `json:"steps" p:"治理步骤"`
	Output   datasystem.OutputSchema `json:"fields" p:"治理输出字段"`
	Share    int                     `json:"share" p:"共享" v:"in:0,1"`
	Status   *int                    `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataPipelinesReq struct {
	g.Meta `path:"/data-pipelines" method:"get" tags:"DataSystem" summary:"数据治理列表"`
	DataPageReq
	SourceId string `json:"sourceId" p:"数据源 ID" v:"max-length:36"`
}
type ListDataPipelinesRes struct {
	Rows  []DataPipeline `json:"rows"`
	Total int            `json:"total"`
}

type GetDataPipelineReq struct {
	g.Meta `path:"/data-pipelines/{id}" method:"get" tags:"DataSystem" summary:"数据治理详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataPipelineRes = DataPipeline

type CreateDataPipelineReq struct {
	g.Meta `path:"/data-pipelines" method:"post" tags:"DataSystem" summary:"新建数据治理"`
	DataPipelineInput
}
type CreateDataPipelineRes = DataPipeline

type UpdateDataPipelineReq struct {
	g.Meta `path:"/data-pipelines/{id}" method:"put" tags:"DataSystem" summary:"编辑数据治理"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataPipelineInput
}
type UpdateDataPipelineRes = DataPipeline

type RemoveDataPipelinesReq struct {
	g.Meta `path:"/data-pipelines" method:"delete" tags:"DataSystem" summary:"删除数据治理"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
	Force  bool   `json:"force" in:"query" p:"管理员强制删除"`
	Choice string `json:"choice" in:"query" p:"处理方式" v:"in:cascade"`
}
type RemoveDataPipelinesRes = RemovedRes

type DataMapping struct {
	CommonDto
	datasystem.Mapping
}

type DataMappingInput struct {
	Name              string                   `json:"name" p:"名称" v:"required|max-length:128"`
	PipelineId        string                   `json:"pipelineId" p:"治理 ID" v:"required|max-length:36"`
	TargetSubjectType string                   `json:"targetSubjectType" p:"目标主体类型" v:"required|max-length:36"`
	Mapping           datasystem.MappingConfig `json:"mapping" p:"数据映射配置"`
	Status            *int                     `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataMappingsReq struct {
	g.Meta `path:"/data-mappings" method:"get" tags:"DataSystem" summary:"数据映射列表"`
	DataPageReq
	PipelineId  string `json:"pipelineId" p:"治理 ID" v:"max-length:36"`
	SubjectType string `json:"subjectType" p:"主体类型" v:"max-length:36"`
}
type ListDataMappingsRes struct {
	Rows  []DataMapping `json:"rows"`
	Total int           `json:"total"`
}

type GetDataMappingReq struct {
	g.Meta `path:"/data-mappings/{id}" method:"get" tags:"DataSystem" summary:"数据映射详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataMappingRes = DataMapping

type CreateDataMappingReq struct {
	g.Meta `path:"/data-mappings" method:"post" tags:"DataSystem" summary:"新建数据映射"`
	DataMappingInput
}
type CreateDataMappingRes = DataMapping

type UpdateDataMappingReq struct {
	g.Meta `path:"/data-mappings/{id}" method:"put" tags:"DataSystem" summary:"编辑数据映射"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataMappingInput
}
type UpdateDataMappingRes = DataMapping

type RemoveDataMappingsReq struct {
	g.Meta `path:"/data-mappings" method:"delete" tags:"DataSystem" summary:"删除数据映射"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
}
type RemoveDataMappingsRes = RemovedRes

type DataSubject struct {
	CommonDto
	datasystem.Subject
}

type DataSubjectInput struct {
	SubjectType string          `json:"subjectType" p:"主体类型" v:"required|max-length:36"`
	Attrs       json.RawMessage `json:"attrs" p:"档案字段"`
	// RemoveAttrs 是要删掉的字段键;传入的属性表只表示要改哪些,不算删除。
	RemoveAttrs []string `json:"removeAttrs" p:"删除的字段"`
	Status      *int     `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataSubjectsReq struct {
	g.Meta `path:"/data-subjects" method:"get" tags:"DataSystem" summary:"主体档案列表"`
	DataPageReq
	SubjectType string `json:"subjectType" p:"主体类型" v:"max-length:36"`
	Filters     string `json:"filters" p:"字段筛选" v:"max-length:32768"`
}
type ListDataSubjectsRes struct {
	Rows  []DataSubject `json:"rows"`
	Total int           `json:"total"`
}

// ListDataSubjectFilterOptionsReq 返回档案清单可筛选的字段与选项值。
type ListDataSubjectFilterOptionsReq struct {
	g.Meta      `path:"/data-subjects/filter-options" method:"get" tags:"DataSystem" summary:"主体档案字段筛选选项"`
	SubjectType string `json:"subjectType" p:"主体类型" v:"required|max-length:36"`
}
type ListDataSubjectFilterOptionsRes struct {
	Fields []datasystem.SubjectFilterField `json:"fields"`
}

// ListDataSubjectCountsReq 给数据流程页用:只返回每类档案的数量与唯一 id,不拉全量档案。
type ListDataSubjectCountsReq struct {
	g.Meta `path:"/data-subjects/counts" method:"get" tags:"DataSystem" summary:"主体档案数量汇总"`
}

type ListDataSubjectCountsRes struct {
	Rows []datasystem.SubjectTypeCount `json:"rows"`
}

type GetDataSubjectReq struct {
	g.Meta `path:"/data-subjects/{id}" method:"get" tags:"DataSystem" summary:"主体档案详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataSubjectRes = DataSubject

type CreateDataSubjectReq struct {
	g.Meta `path:"/data-subjects" method:"post" tags:"DataSystem" summary:"新建主体档案"`
	DataSubjectInput
}
type CreateDataSubjectRes = DataSubject

type UpdateDataSubjectReq struct {
	g.Meta `path:"/data-subjects/{id}" method:"put" tags:"DataSystem" summary:"编辑主体档案"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataSubjectInput
}
type UpdateDataSubjectRes = DataSubject

type RemoveDataSubjectsReq struct {
	g.Meta `path:"/data-subjects" method:"delete" tags:"DataSystem" summary:"删除主体档案"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
}
type RemoveDataSubjectsRes = RemovedRes

type DataRawRecord struct {
	CommonDto
	datasystem.RawRecord
}

type DataRawRecordInput struct {
	SourceId string            `json:"sourceId" p:"数据源 ID" v:"required|max-length:36"`
	Cells    map[string]string `json:"cells" p:"单元格"`
}

type ListDataRawRecordsReq struct {
	g.Meta `path:"/data-raw-records" method:"get" tags:"DataSystem" summary:"原始数据列表"`
	DataPageReq
	SourceId string `json:"sourceId" p:"数据源 ID" v:"required|max-length:36"`
}
type ListDataRawRecordsRes struct {
	Rows  []DataRawRecord `json:"rows"`
	Total int             `json:"total"`
}

type GetDataRawRecordReq struct {
	g.Meta `path:"/data-raw-records/{id}" method:"get" tags:"DataSystem" summary:"原始数据详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataRawRecordRes = DataRawRecord

type CreateDataRawRecordReq struct {
	g.Meta `path:"/data-raw-records" method:"post" tags:"DataSystem" summary:"新建原始数据"`
	DataRawRecordInput
}
type CreateDataRawRecordRes = DataRawRecord

type UpdateDataRawRecordReq struct {
	g.Meta `path:"/data-raw-records/{id}" method:"put" tags:"DataSystem" summary:"编辑原始数据"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataRawRecordInput
}
type UpdateDataRawRecordRes = DataRawRecord

type RemoveDataRawRecordsReq struct {
	g.Meta `path:"/data-raw-records" method:"delete" tags:"DataSystem" summary:"删除原始数据"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
}
type RemoveDataRawRecordsRes = RemovedRes

type ImportDataRawRecordsReq struct {
	g.Meta   `path:"/data-raw-records/imports" method:"post" tags:"DataSystem" summary:"导入原始数据"`
	SourceId string `json:"sourceId" p:"数据源 ID" v:"required|max-length:36"`
	Replace  bool   `json:"replace" p:"是否覆盖"`
	// 原始数据导入放宽到 250 MB:349525336 是它的 base64 长度上限。
	FileName   string `json:"fileName" p:"文件名称" v:"required|max-length:255"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:349525336"`
}
type ImportDataRawRecordsRes = datasystem.RawImportResult

type DataWorkbookInput struct {
	FileName   string `json:"fileName" p:"文件名称" v:"required|max-length:255"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:6990508"`
}

type PreviewDataImportReq struct {
	g.Meta `path:"/data-pipelines/{id}/import-previews" method:"post" tags:"DataSystem" summary:"预览档案变更"`
	Id     string `json:"id" in:"path" p:"治理 ID" v:"required|max-length:36"`
	DataWorkbookInput
}
type PreviewDataImportRes = datasystem.Preview

type ConfirmDataImportReq struct {
	g.Meta `path:"/data-pipelines/{id}/imports" method:"post" tags:"DataSystem" summary:"提交档案变更"`
	Id     string `json:"id" in:"path" p:"治理 ID" v:"required|max-length:36"`
	DataWorkbookInput
	Digest string `json:"digest" p:"预览摘要" v:"required|length:64,64"`
}
type ConfirmDataImportRes = datasystem.ImportResult

type GetDataSubjectRelationsReq struct {
	g.Meta `path:"/data-subjects/{id}/relations" method:"get" tags:"DataSystem" summary:"主体档案关联"`
	Id     string `json:"id" in:"path" p:"主体 ID" v:"required|max-length:36"`
}
type GetDataSubjectRelationsRes = datasystem.SubjectRelations

type ListDataSubjectRecordsReq struct {
	g.Meta   `path:"/data-subjects/{id}/records" method:"get" tags:"DataSystem" summary:"主体档案关联记录"`
	Id       string `json:"id" in:"path" p:"主体 ID" v:"required|max-length:36"`
	Page     int    `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize int    `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
}

type ListDataSubjectRecordsRes struct {
	Rows  []datasystem.SubjectRecord `json:"rows"`
	Total int                        `json:"total"`
}

type GetDataSubjectGeometryReq struct {
	g.Meta `path:"/data-subjects/{id}/geometry" method:"get" tags:"DataSystem" summary:"主体档案的地图几何"`
	Id     string `json:"id" in:"path" p:"主体 ID" v:"required|max-length:36"`
}
type GetDataSubjectGeometryRes = datasystem.SubjectGeometry

type GetDataSubjectProfileReq struct {
	g.Meta `path:"/data-subjects/{id}/profile" method:"get" tags:"DataSystem" summary:"主体档案按来源分组的字段"`
	Id     string `json:"id" in:"path" p:"主体 ID" v:"required|max-length:36"`
}
type GetDataSubjectProfileRes = datasystem.SubjectProfile

type GetDataSubjectFieldHistoryReq struct {
	g.Meta   `path:"/data-subjects/{id}/field-history" method:"get" tags:"DataSystem" summary:"主体字段历史"`
	Id       string `json:"id" in:"path" p:"主体 ID" v:"required|max-length:36"`
	FieldKey string `json:"fieldKey" p:"字段名称" v:"required|max-length:128"`
	Page     int    `json:"page" p:"页码" v:"min:1|max:1000000"`
	PageSize int    `json:"pageSize" p:"每页条数" v:"min:1|max:100"`
}

type GetDataSubjectFieldHistoryRes struct {
	Rows  []datasystem.HistoryEntry `json:"rows"`
	Total int                       `json:"total"`
}

type DataSyncRun struct {
	CommonDto
	datasystem.SyncRun
}

type ListDataSyncRunsReq struct {
	g.Meta `path:"/data-source-syncs" method:"get" tags:"DataSystem" summary:"同步记录"`
	DataPageReq
	SourceID string `json:"sourceId" in:"query" p:"数据源 ID" v:"max-length:36"`
}
type ListDataSyncRunsRes struct {
	Rows  []DataSyncRun `json:"rows"`
	Total int           `json:"total"`
}

type RequestDataSourceSyncReq struct {
	g.Meta    `path:"/data-sources/{id}/syncs" method:"post" tags:"DataSystem" summary:"立即同步"`
	Id        string `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
	MappingId string `json:"mappingId" p:"映射 ID" v:"max-length:36"`
}
type RequestDataSourceSyncRes = DataSyncRun

type HookDataSourceSyncReq struct {
	g.Meta `path:"/data-source-syncs/{id}" method:"post" tags:"DataSystem" summary:"外部推送触发同步"`
	Id     string `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
}
type HookDataSourceSyncRes = DataSyncRun

type CreateDataSourceSyncTokenReq struct {
	g.Meta `path:"/data-sources/{id}/sync-token" method:"post" tags:"DataSystem" summary:"生成推送口令"`
	Id     string `json:"id" in:"path" p:"数据源 ID" v:"required|max-length:36"`
}
type CreateDataSourceSyncTokenRes struct {
	Token string `json:"token"`
}
