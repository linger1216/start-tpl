// Package datasystem exposes the data system through the application REST API.
package datasystem

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/session"
	service "stacktpl/server/internal/service/datasystem"
	"stacktpl/server/internal/service/permission"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

const (
	sourcePath   = "/data-system/sources"
	operatorPath = "/data-system/operators"
	rawPath      = "/data-system/raw"
	pipelinePath = "/data-system/pipelines"
	mappingPath  = "/data-system/mappings"
	subjectPath  = "/data-system/subjects"
)

func dataActor(ctx context.Context, action string, paths ...string) (service.Actor, error) {
	var identity *session.Identity
	var err error
	if action == "" {
		identity, err = guard.Identity(ctx)
	} else {
		identity, err = guard.Require(ctx, action)
	}
	if err != nil {
		return service.Actor{}, err
	}
	if err = requireDataPages(ctx, identity.ID, action != "", paths); err != nil {
		return service.Actor{}, err
	}
	admin, err := permission.IsAdmin(ctx, identity.ID)
	return service.Actor{ID: identity.ID, Admin: admin}, err
}

func requireDataPages(ctx context.Context, actorID string, all bool, paths []string) error {
	for _, path := range paths {
		allowed, _, err := permission.CanViewPath(ctx, actorID, path)
		if err != nil {
			return err
		}
		if !all && allowed {
			return nil
		}
		if all && !allowed {
			return gerror.NewCode(consts.CodeForbidden, "没有该数据系统页面的访问权限")
		}
	}
	if all {
		return nil
	}
	return gerror.NewCode(consts.CodeForbidden, "没有该数据系统页面的访问权限")
}

func dataListFilter(req v1.DataPageReq, parentID, subjectType string) service.ListFilter {
	return service.ListFilter{Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword,
		Status: req.Status, ParentID: parentID, SubjectType: subjectType}
}

func inputStatus(status *int) int {
	if status != nil {
		return *status
	}
	return 1
}

func dataRemoveIDs(value string) ([]string, error) {
	ids := strings.Split(value, ",")
	if len(ids) > 100 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "一次最多删除 100 条记录")
	}
	for i, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || len(id) > 36 {
			return nil, gerror.NewCode(consts.CodeBadRequest, "ID 列表无效")
		}
		ids[i] = id
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

func dataItems[T, V any](rows []T, wrap func(T) V) []V {
	result := make([]V, 0, len(rows))
	for _, row := range rows {
		result = append(result, wrap(row))
	}
	return result
}

func dataSource(item service.Source) v1.DataSource {
	return v1.DataSource{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		Source:    item,
	}
}

func (c *Controller) ListDataSources(ctx context.Context, req *v1.ListDataSourcesReq) (*v1.ListDataSourcesRes, error) {
	actor, err := dataActor(ctx, "", sourcePath, pipelinePath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListSources(ctx, actor, dataListFilter(req.DataPageReq, "", ""))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataSourcesRes{Rows: dataItems(items, dataSource), Total: total}, nil
}

func (c *Controller) GetDataSource(ctx context.Context, req *v1.GetDataSourceReq) (*v1.GetDataSourceRes, error) {
	actor, err := dataActor(ctx, "", sourcePath, pipelinePath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetSource(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataSource(item)
	return &result, nil
}

func (c *Controller) CreateDataSource(ctx context.Context, req *v1.CreateDataSourceReq) (*v1.CreateDataSourceRes, error) {
	return saveDataSource(ctx, "add", "", req.DataSourceInput)
}

func (c *Controller) UpdateDataSource(ctx context.Context, req *v1.UpdateDataSourceReq) (*v1.UpdateDataSourceRes, error) {
	return saveDataSource(ctx, "edit", req.Id, req.DataSourceInput)
}

func saveDataSource(ctx context.Context, action, id string, input v1.DataSourceInput) (*v1.DataSource, error) {
	actor, err := dataActor(ctx, "sys:data_source:"+action, sourcePath)
	if err != nil {
		return nil, err
	}
	item, err := service.SaveSource(ctx, actor, service.Source{
		ID: id, Status: inputStatus(input.Status),
		SourceType: input.SourceType, Name: input.Name, Config: input.Config, Share: input.Share,
	})
	if err != nil {
		return nil, err
	}
	result := dataSource(item)
	return &result, nil
}

func (c *Controller) RemoveDataSources(ctx context.Context, req *v1.RemoveDataSourcesReq) (*v1.RemoveDataSourcesRes, error) {
	actor, err := dataActor(ctx, "sys:data_source:remove", sourcePath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemoveSources(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataSourcesRes{Removed: removed}, nil
}

func dataRawRecord(item service.RawRecord) v1.DataRawRecord {
	return v1.DataRawRecord{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		RawRecord: item,
	}
}

func (c *Controller) ListDataRawRecords(ctx context.Context, req *v1.ListDataRawRecordsReq) (*v1.ListDataRawRecordsRes, error) {
	actor, err := dataActor(ctx, "", rawPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListRawRecords(ctx, actor, req.SourceId, dataListFilter(req.DataPageReq, "", ""))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataRawRecordsRes{Rows: dataItems(items, dataRawRecord), Total: total}, nil
}

func (c *Controller) GetDataRawRecord(ctx context.Context, req *v1.GetDataRawRecordReq) (*v1.GetDataRawRecordRes, error) {
	actor, err := dataActor(ctx, "", rawPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetRawRecord(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataRawRecord(item)
	return &result, nil
}

func (c *Controller) CreateDataRawRecord(ctx context.Context, req *v1.CreateDataRawRecordReq) (*v1.CreateDataRawRecordRes, error) {
	return saveDataRawRecord(ctx, "add", "", req.DataRawRecordInput)
}

func (c *Controller) UpdateDataRawRecord(ctx context.Context, req *v1.UpdateDataRawRecordReq) (*v1.UpdateDataRawRecordRes, error) {
	return saveDataRawRecord(ctx, "edit", req.Id, req.DataRawRecordInput)
}

func saveDataRawRecord(ctx context.Context, action, id string, input v1.DataRawRecordInput) (*v1.DataRawRecord, error) {
	actor, err := dataActor(ctx, "sys:data_raw:"+action, rawPath)
	if err != nil {
		return nil, err
	}
	item, err := service.SaveRawRecord(ctx, actor, service.RawRecord{
		ID: id, Status: inputStatus(input.Status),
		SourceID: input.SourceId, SourceRow: input.SourceRow, Cells: input.Cells,
	})
	if err != nil {
		return nil, err
	}
	result := dataRawRecord(item)
	return &result, nil
}

func (c *Controller) RemoveDataRawRecords(ctx context.Context, req *v1.RemoveDataRawRecordsReq) (*v1.RemoveDataRawRecordsRes, error) {
	actor, err := dataActor(ctx, "sys:data_raw:remove", rawPath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemoveRawRecords(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataRawRecordsRes{Removed: removed}, nil
}

func (c *Controller) ImportDataRawRecords(ctx context.Context, req *v1.ImportDataRawRecordsReq) (*v1.ImportDataRawRecordsRes, error) {
	actor, err := dataActor(ctx, "sys:data_raw:import", rawPath, sourcePath)
	if err != nil {
		return nil, err
	}
	result, err := service.ImportRawRecords(ctx, actor, req.SourceId, req.FileName, req.FileBase64, req.Replace)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func dataOperator(item service.Operator) v1.DataOperator {
	return v1.DataOperator{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		Operator:  item,
	}
}

func (c *Controller) ListDataOperators(ctx context.Context, req *v1.ListDataOperatorsReq) (*v1.ListDataOperatorsRes, error) {
	actor, err := dataActor(ctx, "", operatorPath, pipelinePath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListOperators(ctx, actor, dataListFilter(req.DataPageReq, "", ""))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataOperatorsRes{Rows: dataItems(items, dataOperator), Total: total}, nil
}

func (c *Controller) GetDataOperator(ctx context.Context, req *v1.GetDataOperatorReq) (*v1.GetDataOperatorRes, error) {
	actor, err := dataActor(ctx, "", operatorPath, pipelinePath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetOperator(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataOperator(item)
	return &result, nil
}

func (c *Controller) CreateDataOperator(ctx context.Context, req *v1.CreateDataOperatorReq) (*v1.CreateDataOperatorRes, error) {
	return saveDataOperator(ctx, "add", "", req.DataOperatorInput)
}

func (c *Controller) UpdateDataOperator(ctx context.Context, req *v1.UpdateDataOperatorReq) (*v1.UpdateDataOperatorRes, error) {
	return saveDataOperator(ctx, "edit", req.Id, req.DataOperatorInput)
}

func saveDataOperator(ctx context.Context, action, id string, input v1.DataOperatorInput) (*v1.DataOperator, error) {
	actor, err := dataActor(ctx, "sys:data_operator:"+action, operatorPath)
	if err != nil {
		return nil, err
	}
	item, err := service.SaveOperator(ctx, actor, service.Operator{
		ID: id, Status: inputStatus(input.Status),
		Name: input.Name, Op: input.Op, Params: input.Params, Share: input.Share,
	})
	if err != nil {
		return nil, err
	}
	result := dataOperator(item)
	return &result, nil
}

func (c *Controller) PreviewDataOperator(ctx context.Context, req *v1.PreviewDataOperatorReq) (*v1.PreviewDataOperatorRes, error) {
	actor, err := dataActor(ctx, "", operatorPath, pipelinePath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetOperator(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	samples, err := service.PreviewOperator(item, req.Samples)
	if err != nil {
		return nil, err
	}
	return &v1.PreviewDataOperatorRes{Samples: samples}, nil
}

func (c *Controller) RemoveDataOperators(ctx context.Context, req *v1.RemoveDataOperatorsReq) (*v1.RemoveDataOperatorsRes, error) {
	actor, err := dataActor(ctx, "sys:data_operator:remove", operatorPath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemoveOperators(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataOperatorsRes{Removed: removed}, nil
}

func dataPipeline(item service.Pipeline) v1.DataPipeline {
	return v1.DataPipeline{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		Pipeline:  item,
	}
}

func (c *Controller) ListDataPipelines(ctx context.Context, req *v1.ListDataPipelinesReq) (*v1.ListDataPipelinesRes, error) {
	actor, err := dataActor(ctx, "", pipelinePath, mappingPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListPipelines(ctx, actor, dataListFilter(req.DataPageReq, req.SourceId, ""))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataPipelinesRes{Rows: dataItems(items, dataPipeline), Total: total}, nil
}

func (c *Controller) GetDataPipeline(ctx context.Context, req *v1.GetDataPipelineReq) (*v1.GetDataPipelineRes, error) {
	actor, err := dataActor(ctx, "", pipelinePath, mappingPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetPipeline(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataPipeline(item)
	return &result, nil
}

func (c *Controller) CreateDataPipeline(ctx context.Context, req *v1.CreateDataPipelineReq) (*v1.CreateDataPipelineRes, error) {
	return saveDataPipeline(ctx, "add", "", req.DataPipelineInput)
}

func (c *Controller) UpdateDataPipeline(ctx context.Context, req *v1.UpdateDataPipelineReq) (*v1.UpdateDataPipelineRes, error) {
	return saveDataPipeline(ctx, "edit", req.Id, req.DataPipelineInput)
}

func saveDataPipeline(ctx context.Context, action, id string, input v1.DataPipelineInput) (*v1.DataPipeline, error) {
	actor, err := dataActor(ctx, "sys:data_pipeline:"+action, pipelinePath)
	if err != nil {
		return nil, err
	}
	item, err := service.SavePipeline(ctx, actor, service.Pipeline{
		ID: id, Status: inputStatus(input.Status),
		Name: input.Name, SourceID: input.SourceId, Steps: input.Steps, Output: input.Output, Share: input.Share,
	})
	if err != nil {
		return nil, err
	}
	result := dataPipeline(item)
	return &result, nil
}

func (c *Controller) RemoveDataPipelines(ctx context.Context, req *v1.RemoveDataPipelinesReq) (*v1.RemoveDataPipelinesRes, error) {
	actor, err := dataActor(ctx, "sys:data_pipeline:remove", pipelinePath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemovePipelines(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataPipelinesRes{Removed: removed}, nil
}

func dataMapping(item service.Mapping) v1.DataMapping {
	return v1.DataMapping{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		Mapping:   item,
	}
}

func (c *Controller) ListDataMappings(ctx context.Context, req *v1.ListDataMappingsReq) (*v1.ListDataMappingsRes, error) {
	actor, err := dataActor(ctx, "", mappingPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListMappings(ctx, actor, dataListFilter(req.DataPageReq, req.PipelineId, req.SubjectType))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataMappingsRes{Rows: dataItems(items, dataMapping), Total: total}, nil
}

func (c *Controller) GetDataMapping(ctx context.Context, req *v1.GetDataMappingReq) (*v1.GetDataMappingRes, error) {
	actor, err := dataActor(ctx, "", mappingPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetMapping(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataMapping(item)
	return &result, nil
}

func (c *Controller) CreateDataMapping(ctx context.Context, req *v1.CreateDataMappingReq) (*v1.CreateDataMappingRes, error) {
	return saveDataMapping(ctx, "add", "", req.DataMappingInput)
}

func (c *Controller) UpdateDataMapping(ctx context.Context, req *v1.UpdateDataMappingReq) (*v1.UpdateDataMappingRes, error) {
	return saveDataMapping(ctx, "edit", req.Id, req.DataMappingInput)
}

func saveDataMapping(ctx context.Context, action, id string, input v1.DataMappingInput) (*v1.DataMapping, error) {
	actor, err := dataActor(ctx, "sys:data_mapping:"+action, mappingPath)
	if err != nil {
		return nil, err
	}
	item, err := service.SaveMapping(ctx, actor, service.Mapping{
		ID: id, Status: inputStatus(input.Status),
		Name: input.Name, PipelineID: input.PipelineId, TargetSubjectType: input.TargetSubjectType, Mapping: input.Mapping,
	})
	if err != nil {
		return nil, err
	}
	result := dataMapping(item)
	return &result, nil
}

func (c *Controller) RemoveDataMappings(ctx context.Context, req *v1.RemoveDataMappingsReq) (*v1.RemoveDataMappingsRes, error) {
	actor, err := dataActor(ctx, "sys:data_mapping:remove", mappingPath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemoveMappings(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataMappingsRes{Removed: removed}, nil
}

func dataSubject(item service.Subject) v1.DataSubject {
	return v1.DataSubject{
		CommonDto: v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.Metadata.UpdatedAt),
		Subject:   item,
	}
}

func (c *Controller) ListDataSubjects(ctx context.Context, req *v1.ListDataSubjectsReq) (*v1.ListDataSubjectsRes, error) {
	_, err := dataActor(ctx, "", subjectPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListSubjects(ctx, dataListFilter(req.DataPageReq, "", req.SubjectType))
	if err != nil {
		return nil, err
	}
	return &v1.ListDataSubjectsRes{Rows: dataItems(items, dataSubject), Total: total}, nil
}

func (c *Controller) GetDataSubject(ctx context.Context, req *v1.GetDataSubjectReq) (*v1.GetDataSubjectRes, error) {
	_, err := dataActor(ctx, "", subjectPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetSubject(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	result := dataSubject(item)
	return &result, nil
}

func (c *Controller) CreateDataSubject(ctx context.Context, req *v1.CreateDataSubjectReq) (*v1.CreateDataSubjectRes, error) {
	return saveDataSubject(ctx, "add", "", req.DataSubjectInput)
}

func (c *Controller) UpdateDataSubject(ctx context.Context, req *v1.UpdateDataSubjectReq) (*v1.UpdateDataSubjectRes, error) {
	return saveDataSubject(ctx, "edit", req.Id, req.DataSubjectInput)
}

func saveDataSubject(ctx context.Context, action, id string, input v1.DataSubjectInput) (*v1.DataSubject, error) {
	actor, err := dataActor(ctx, "sys:data_subject:"+action, subjectPath)
	if err != nil {
		return nil, err
	}
	// Decode the enclosing object so an explicit JSON null stays distinct from an omitted value.
	var attrs map[string]service.Attribute
	if len(input.Attrs) > 0 {
		if err := json.Unmarshal(input.Attrs, &attrs); err != nil {
			return nil, gerror.NewCode(consts.CodeBadRequest, "档案字段配置格式无效")
		}
	}
	item, err := service.SaveSubject(ctx, actor, service.Subject{
		ID: id, Status: inputStatus(input.Status),
		SubjectName: input.SubjectName, SubjectType: input.SubjectType, Attrs: attrs,
	})
	if err != nil {
		return nil, err
	}
	result := dataSubject(item)
	return &result, nil
}

func (c *Controller) RemoveDataSubjects(ctx context.Context, req *v1.RemoveDataSubjectsReq) (*v1.RemoveDataSubjectsRes, error) {
	_, err := dataActor(ctx, "sys:data_subject:remove", subjectPath)
	if err != nil {
		return nil, err
	}
	ids, err := dataRemoveIDs(req.Ids)
	if err != nil {
		return nil, err
	}
	removed, err := service.RemoveSubjects(ctx, ids)
	if err != nil {
		return nil, err
	}
	return &v1.RemoveDataSubjectsRes{Removed: removed}, nil
}

func (c *Controller) PreviewDataImport(ctx context.Context, req *v1.PreviewDataImportReq) (*v1.PreviewDataImportRes, error) {
	actor, err := dataActor(ctx, "sys:data_pipeline:import", pipelinePath, mappingPath, subjectPath)
	if err != nil {
		return nil, err
	}
	preview, err := service.PreviewImport(ctx, actor, req.Id, req.FileName, req.FileBase64)
	if err != nil {
		return nil, err
	}
	return &preview, nil
}

func (c *Controller) ConfirmDataImport(ctx context.Context, req *v1.ConfirmDataImportReq) (*v1.ConfirmDataImportRes, error) {
	actor, err := dataActor(ctx, "sys:data_pipeline:import", pipelinePath, mappingPath, subjectPath)
	if err != nil {
		return nil, err
	}
	result, err := service.ConfirmImport(ctx, actor, req.Id, req.FileName, req.FileBase64, req.Digest)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Controller) GetDataSubjectFieldHistory(ctx context.Context, req *v1.GetDataSubjectFieldHistoryReq) (*v1.GetDataSubjectFieldHistoryRes, error) {
	if _, err := dataActor(ctx, "", subjectPath); err != nil {
		return nil, err
	}
	rows, total, err := service.FieldHistory(ctx, req.Id, req.FieldKey, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	return &v1.GetDataSubjectFieldHistoryRes{Rows: rows, Total: total}, nil
}
