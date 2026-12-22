package bi

import (
	"context"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/bi"
)

func biFilterRow(item service.Filter) v1.BiFilterRow {
	return v1.BiFilterRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		Description:   item.Description,
		Config:        item.Config,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func (c *Controller) ListBiFilters(ctx context.Context, req *v1.ListBiFiltersReq) (*v1.ListBiFiltersRes, error) {
	actor, err := biActor(ctx, "", filterPath, metricPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListFilters(ctx, actor, biListFilter(req.BiListQuery, ""))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiFilterRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biFilterRow(item))
	}
	return &v1.ListBiFiltersRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiFilter(ctx context.Context, req *v1.GetBiFilterReq) (*v1.GetBiFilterRes, error) {
	actor, err := biActor(ctx, "", filterPath, metricPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetFilter(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biFilterRow(item)
	return &result, nil
}

func (c *Controller) CreateBiFilter(ctx context.Context, req *v1.CreateBiFilterReq) (*v1.CreateBiFilterRes, error) {
	actor, err := biActor(ctx, "sys:bi_filter:add", filterPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateFilter(ctx, actor, service.FilterInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biFilterRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiFilter(ctx context.Context, req *v1.UpdateBiFilterReq) (*v1.UpdateBiFilterRes, error) {
	actor, err := biActor(ctx, "sys:bi_filter:edit", filterPath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateFilter(ctx, actor, req.Id, service.FilterInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biFilterRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiFilter(ctx context.Context, req *v1.DeleteBiFilterReq) (*v1.DeleteBiFilterRes, error) {
	actor, err := biActor(ctx, "sys:bi_filter:remove", filterPath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveFilter(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiFilterRes{Removed: 1}, nil
}
