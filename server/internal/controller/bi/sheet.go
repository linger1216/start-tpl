package bi

import (
	"context"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/bi"
)

func biSheetRow(item service.Sheet) v1.BiSheetRow {
	return v1.BiSheetRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		Description:   item.Description,
		Config:        item.Config,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func (c *Controller) ListBiSheets(ctx context.Context, req *v1.ListBiSheetsReq) (*v1.ListBiSheetsRes, error) {
	actor, err := biActor(ctx, "", sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListSheets(ctx, actor, biListFilter(req.BiListQuery, req.Scope))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiSheetRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biSheetRow(item))
	}
	return &v1.ListBiSheetsRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiSheet(ctx context.Context, req *v1.GetBiSheetReq) (*v1.GetBiSheetRes, error) {
	actor, err := biActor(ctx, "", sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetSheet(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biSheetRow(item)
	return &result, nil
}

func (c *Controller) CreateBiSheet(ctx context.Context, req *v1.CreateBiSheetReq) (*v1.CreateBiSheetRes, error) {
	actor, err := biActor(ctx, "sys:bi_sheet:add", sheetPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateSheet(ctx, actor, service.SheetInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biSheetRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiSheet(ctx context.Context, req *v1.UpdateBiSheetReq) (*v1.UpdateBiSheetRes, error) {
	actor, err := biActor(ctx, "sys:bi_sheet:edit", sheetPath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateSheet(ctx, actor, req.Id, service.SheetInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biSheetRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiSheet(ctx context.Context, req *v1.DeleteBiSheetReq) (*v1.DeleteBiSheetRes, error) {
	actor, err := biActor(ctx, "sys:bi_sheet:remove", sheetPath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveSheet(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiSheetRes{Removed: 1}, nil
}

func (c *Controller) PreviewBiSheet(ctx context.Context, req *v1.PreviewBiSheetReq) (*v1.PreviewBiSheetRes, error) {
	actor, err := biActor(ctx, "", sheetPath, reportPath, sharePath)
	if err != nil {
		return nil, err
	}
	result := service.PreviewSheet(ctx, actor, req.Columns, req.Total)
	return &result, nil
}

func (c *Controller) GetBiSheetCompat(ctx context.Context, req *v1.GetBiSheetCompatReq) (*v1.GetBiSheetCompatRes, error) {
	actor, err := biActor(ctx, "", sheetPath, reportPath)
	if err != nil {
		return nil, err
	}
	result, err := service.CheckSheetCompat(ctx, actor, req.Id, req.NewMetricId)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
