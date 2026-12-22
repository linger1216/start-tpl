package bi

import (
	"context"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/bi"
)

func biMetricRow(item service.Metric) v1.BiMetricRow {
	return v1.BiMetricRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		Description:   item.Description,
		Config:        item.Config,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func (c *Controller) ListBiMetrics(ctx context.Context, req *v1.ListBiMetricsReq) (*v1.ListBiMetricsRes, error) {
	actor, err := biActor(ctx, "", metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListMetrics(ctx, actor, biListFilter(req.BiListQuery, req.Scope))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiMetricRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biMetricRow(item))
	}
	return &v1.ListBiMetricsRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiMetric(ctx context.Context, req *v1.GetBiMetricReq) (*v1.GetBiMetricRes, error) {
	actor, err := biActor(ctx, "", metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetMetric(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biMetricRow(item)
	return &result, nil
}

func (c *Controller) CreateBiMetric(ctx context.Context, req *v1.CreateBiMetricReq) (*v1.CreateBiMetricRes, error) {
	actor, err := biActor(ctx, "sys:bi_metric:add", metricPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateMetric(ctx, actor, service.MetricInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biMetricRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiMetric(ctx context.Context, req *v1.UpdateBiMetricReq) (*v1.UpdateBiMetricRes, error) {
	actor, err := biActor(ctx, "sys:bi_metric:edit", metricPath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateMetric(ctx, actor, req.Id, service.MetricInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biMetricRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiMetric(ctx context.Context, req *v1.DeleteBiMetricReq) (*v1.DeleteBiMetricRes, error) {
	actor, err := biActor(ctx, "sys:bi_metric:remove", metricPath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveMetric(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiMetricRes{Removed: 1}, nil
}

func (c *Controller) PreviewBiMetric(ctx context.Context, req *v1.PreviewBiMetricReq) (*v1.PreviewBiMetricRes, error) {
	actor, err := biActor(ctx, "", metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	result, err := service.PreviewMetricConfig(ctx, actor, req.Config, service.MetricView{
		TimeRange: req.TimeRange, Page: req.Page, PageSize: req.PageSize, GroupValue: req.GroupValue,
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Controller) QueryBiMetric(ctx context.Context, req *v1.QueryBiMetricReq) (*v1.QueryBiMetricRes, error) {
	actor, err := biActor(ctx, "", metricPath, sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	result, err := service.QueryMetric(ctx, actor, req.Id, service.MetricView{
		TimeRange: req.TimeRange, Page: req.Page, PageSize: req.PageSize, GroupValue: req.GroupValue,
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}
