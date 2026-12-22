package bi

import (
	"context"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/bi"
)

func biReportRow(item service.Report) v1.BiReportRow {
	return v1.BiReportRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		Description:   item.Description,
		Config:        item.Config,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func (c *Controller) ListBiReports(ctx context.Context, req *v1.ListBiReportsReq) (*v1.ListBiReportsRes, error) {
	actor, err := biActor(ctx, "", reportPath, sheetPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListReports(ctx, actor, biListFilter(req.BiListQuery, req.Scope))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiReportRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biReportRow(item))
	}
	return &v1.ListBiReportsRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiReport(ctx context.Context, req *v1.GetBiReportReq) (*v1.GetBiReportRes, error) {
	actor, err := biActor(ctx, "", reportPath, sheetPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetReport(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biReportRow(item)
	return &result, nil
}

func (c *Controller) CreateBiReport(ctx context.Context, req *v1.CreateBiReportReq) (*v1.CreateBiReportRes, error) {
	actor, err := biActor(ctx, "sys:bi_report:add", reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateReport(ctx, actor, service.ReportInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biReportRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiReport(ctx context.Context, req *v1.UpdateBiReportReq) (*v1.UpdateBiReportRes, error) {
	actor, err := biActor(ctx, "sys:bi_report:edit", reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateReport(ctx, actor, req.Id, service.ReportInput{
		Name: req.Name, Description: req.Description, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biReportRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiReport(ctx context.Context, req *v1.DeleteBiReportReq) (*v1.DeleteBiReportRes, error) {
	actor, err := biActor(ctx, "sys:bi_report:remove", reportPath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveReport(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiReportRes{Removed: 1}, nil
}

func (c *Controller) CloneBiReport(ctx context.Context, req *v1.CloneBiReportReq) (*v1.CloneBiReportRes, error) {
	actor, err := biActor(ctx, "sys:bi_report:clone", reportPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CloneReport(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biReportRow(item)
	return &result, nil
}
