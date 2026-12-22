package bi

import (
	"context"

	"stacktpl/server/api/v1"
	bimodel "stacktpl/server/internal/model/bi"
	service "stacktpl/server/internal/service/bi"
)

func biDataSourceRow(item service.DataSource) v1.BiDataSourceRow {
	return v1.BiDataSourceRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		SourceType:    item.SourceType,
		RefID:         item.RefID,
		RefName:       item.RefName,
		Connection:    item.Connection,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func biConnectionFromInput(input *v1.BiDataSourceConnectionInput) bimodel.Connection {
	if input == nil {
		return bimodel.Connection{}
	}
	return bimodel.Connection{
		Host:     input.Host,
		Port:     input.Port,
		Database: input.Database,
		Username: input.Username,
		Password: input.Password,
	}
}

func (c *Controller) ListBiDataSources(ctx context.Context, req *v1.ListBiDataSourcesReq) (*v1.ListBiDataSourcesRes, error) {
	actor, err := biActor(ctx, "", sourcePath, metricPath, filterPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListDataSources(ctx, actor, biListFilter(req.BiListQuery, ""))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiDataSourceRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biDataSourceRow(item))
	}
	return &v1.ListBiDataSourcesRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiDataSource(ctx context.Context, req *v1.GetBiDataSourceReq) (*v1.GetBiDataSourceRes, error) {
	actor, err := biActor(ctx, "", sourcePath, metricPath, filterPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetDataSource(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biDataSourceRow(item)
	return &result, nil
}

func (c *Controller) CreateBiDataSource(ctx context.Context, req *v1.CreateBiDataSourceReq) (*v1.CreateBiDataSourceRes, error) {
	actor, err := biActor(ctx, "sys:bi_datasource:add", sourcePath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateDataSource(ctx, actor, service.DataSourceInput{
		Name:       req.Name,
		SourceType: req.SourceType,
		Connection: req.Connection,
		Share:      req.Share,
		Status:     req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biDataSourceRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiDataSource(ctx context.Context, req *v1.UpdateBiDataSourceReq) (*v1.UpdateBiDataSourceRes, error) {
	actor, err := biActor(ctx, "sys:bi_datasource:edit", sourcePath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateDataSource(ctx, actor, req.Id, service.DataSourceInput{
		Name:       req.Name,
		SourceType: req.SourceType,
		Connection: biConnectionFromInput(req.Connection),
		Share:      req.Share,
		Status:     req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biDataSourceRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiDataSource(ctx context.Context, req *v1.DeleteBiDataSourceReq) (*v1.DeleteBiDataSourceRes, error) {
	actor, err := biActor(ctx, "sys:bi_datasource:remove", sourcePath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveDataSource(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiDataSourceRes{Removed: 1}, nil
}

func (c *Controller) ProbeBiDataSource(ctx context.Context, req *v1.ProbeBiDataSourceReq) (*v1.ProbeBiDataSourceRes, error) {
	actor, err := biActor(ctx, "", sourcePath, metricPath, filterPath)
	if err != nil {
		return nil, err
	}
	result := service.ProbeDataSource(ctx, actor, service.ProbeInput{
		ID:         req.Id,
		SourceType: req.SourceType,
		Connection: biConnectionFromInput(req.Connection),
	})
	return &result, nil
}

func (c *Controller) GetBiDataSourceSchema(ctx context.Context, req *v1.GetBiDataSourceSchemaReq) (*v1.GetBiDataSourceSchemaRes, error) {
	actor, err := biActor(ctx, "", sourcePath, metricPath, filterPath)
	if err != nil {
		return nil, err
	}
	result, err := service.SchemaDataSource(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Controller) ListBiDataSourceFieldValues(ctx context.Context, req *v1.ListBiDataSourceFieldValuesReq) (*v1.ListBiDataSourceFieldValuesRes, error) {
	actor, err := biActor(ctx, "", sourcePath, mappingPath, metricPath, filterPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	limit := 0
	if req.Limit != nil {
		limit = *req.Limit
	}
	result, err := service.ListDataSourceFieldValues(ctx, actor, req.Id, req.TableName, req.Field, limit)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Controller) ListBiImportableDataSources(ctx context.Context, _ *v1.ImportableBiDataSourcesReq) (*v1.ImportableBiDataSourcesRes, error) {
	actor, err := biActor(ctx, "", sourcePath, metricPath, filterPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	result, err := service.ListImportableDataSources(ctx, actor)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Controller) ImportBiDataSources(ctx context.Context, req *v1.ImportBiDataSourcesReq) (*v1.ImportBiDataSourcesRes, error) {
	actor, err := biActor(ctx, "sys:bi_datasource:add", sourcePath)
	if err != nil {
		return nil, err
	}
	items := make([]service.ImportDataSourceItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, service.ImportDataSourceItem{Kind: item.Kind, RefID: item.RefId})
	}
	result, err := service.ImportDataSources(ctx, actor, items)
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiDataSourceRow, 0, len(result.Rows))
	for _, item := range result.Rows {
		rows = append(rows, biDataSourceRow(item))
	}
	skipped := make([]v1.BiDataSourceImportSkipped, 0, len(result.Skipped))
	for _, item := range result.Skipped {
		skipped = append(skipped, v1.BiDataSourceImportSkipped{RefId: item.RefID, Reason: item.Reason})
	}
	return &v1.ImportBiDataSourcesRes{Rows: rows, Skipped: skipped}, nil
}
