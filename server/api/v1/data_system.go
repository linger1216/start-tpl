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
	SourceType string                  `json:"sourceType" p:"数据源类型" v:"in:excel"`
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
}
type RemoveDataSourcesRes = RemovedRes

type DataOperator struct {
	CommonDto
	datasystem.Operator
}

type DataOperatorInput struct {
	Name   string                `json:"name" p:"名称" v:"required|max-length:128"`
	Op     string                `json:"op" p:"操作" v:"required|in:trim,normalize_date,split_contact"`
	Params datasystem.StepParams `json:"params" p:"参数"`
	Share  int                   `json:"share" p:"共享" v:"in:0,1"`
	Status *int                  `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataOperatorsReq struct {
	g.Meta `path:"/data-operators" method:"get" tags:"DataSystem" summary:"治理算子列表"`
	DataPageReq
}
type ListDataOperatorsRes struct {
	Rows  []DataOperator `json:"rows"`
	Total int            `json:"total"`
}

type GetDataOperatorReq struct {
	g.Meta `path:"/data-operators/{id}" method:"get" tags:"DataSystem" summary:"治理算子详情"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
}
type GetDataOperatorRes = DataOperator

type CreateDataOperatorReq struct {
	g.Meta `path:"/data-operators" method:"post" tags:"DataSystem" summary:"新建治理算子"`
	DataOperatorInput
}
type CreateDataOperatorRes = DataOperator

type UpdateDataOperatorReq struct {
	g.Meta `path:"/data-operators/{id}" method:"put" tags:"DataSystem" summary:"编辑治理算子"`
	Id     string `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	DataOperatorInput
}
type UpdateDataOperatorRes = DataOperator

type PreviewDataOperatorReq struct {
	g.Meta  `path:"/data-operators/{id}/previews" method:"post" tags:"DataSystem" summary:"预览治理算子效果"`
	Id      string   `json:"id" in:"path" p:"ID" v:"required|max-length:36"`
	Samples []string `json:"samples" p:"样例输入" v:"max-length:20"`
}
type PreviewDataOperatorRes struct {
	Samples []datasystem.OperatorSample `json:"samples"`
}

type RemoveDataOperatorsReq struct {
	g.Meta `path:"/data-operators" method:"delete" tags:"DataSystem" summary:"删除治理算子"`
	Ids    string `json:"ids" in:"query" p:"ID 列表" v:"required|max-length:3699"`
}
type RemoveDataOperatorsRes = RemovedRes

type DataPipeline struct {
	CommonDto
	datasystem.Pipeline
}

type DataPipelineInput struct {
	Name     string                  `json:"name" p:"名称" v:"required|max-length:128"`
	SourceId string                  `json:"sourceId" p:"数据源 ID" v:"required|max-length:36"`
	Steps    []datasystem.Step       `json:"steps" p:"治理步骤"`
	Output   datasystem.OutputSchema `json:"output" p:"治理输出"`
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
	SubjectName string          `json:"subjectName" p:"主体名称" v:"required|max-length:128"`
	SubjectType string          `json:"subjectType" p:"主体类型" v:"required|max-length:36"`
	Attrs       json.RawMessage `json:"attrs" p:"档案字段"`
	Status      *int            `json:"status" p:"状态" v:"in:0,1"`
}

type ListDataSubjectsReq struct {
	g.Meta `path:"/data-subjects" method:"get" tags:"DataSystem" summary:"主体档案列表"`
	DataPageReq
	SubjectType string `json:"subjectType" p:"主体类型" v:"max-length:36"`
}
type ListDataSubjectsRes struct {
	Rows  []DataSubject `json:"rows"`
	Total int           `json:"total"`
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
	Status   *int              `json:"status" p:"状态" v:"in:0,1"`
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
	// 原始数据导入放宽到 50 MB:69905068 是它的 base64 长度上限。
	FileName   string `json:"fileName" p:"文件名称" v:"required|max-length:255"`
	FileBase64 string `json:"fileBase64" p:"文件内容" v:"required|max-length:69905068"`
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
