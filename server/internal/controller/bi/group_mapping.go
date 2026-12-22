package bi

import (
	"context"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/bi"
)

func biGroupMappingRow(item service.GroupMapping) v1.BiGroupMappingRow {
	return v1.BiGroupMappingRow{
		CommonDto:     v1.NewCommon(item.ID, item.Status, item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt),
		Name:          item.Name,
		Config:        item.Config,
		Share:         item.Share,
		CreatedByName: item.CreatedByName,
		CanManage:     item.CanManage,
	}
}

func (c *Controller) ListBiGroupMappings(ctx context.Context, req *v1.ListBiGroupMappingsReq) (*v1.ListBiGroupMappingsRes, error) {
	actor, err := biActor(ctx, "", mappingPath, metricPath)
	if err != nil {
		return nil, err
	}
	items, total, err := service.ListGroupMappings(ctx, actor, biListFilter(req.BiListQuery, ""))
	if err != nil {
		return nil, err
	}
	rows := make([]v1.BiGroupMappingRow, 0, len(items))
	for _, item := range items {
		rows = append(rows, biGroupMappingRow(item))
	}
	return &v1.ListBiGroupMappingsRes{Rows: rows, Total: total}, nil
}

func (c *Controller) GetBiGroupMapping(ctx context.Context, req *v1.GetBiGroupMappingReq) (*v1.GetBiGroupMappingRes, error) {
	actor, err := biActor(ctx, "", mappingPath, metricPath)
	if err != nil {
		return nil, err
	}
	item, err := service.GetGroupMapping(ctx, actor, req.Id)
	if err != nil {
		return nil, err
	}
	result := biGroupMappingRow(item)
	return &result, nil
}

func (c *Controller) CreateBiGroupMapping(ctx context.Context, req *v1.CreateBiGroupMappingReq) (*v1.CreateBiGroupMappingRes, error) {
	actor, err := biActor(ctx, "sys:bi_mapping:add", mappingPath)
	if err != nil {
		return nil, err
	}
	item, err := service.CreateGroupMapping(ctx, actor, service.GroupMappingInput{
		Name: req.Name, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biGroupMappingRow(item)
	return &result, nil
}

func (c *Controller) UpdateBiGroupMapping(ctx context.Context, req *v1.UpdateBiGroupMappingReq) (*v1.UpdateBiGroupMappingRes, error) {
	actor, err := biActor(ctx, "sys:bi_mapping:edit", mappingPath)
	if err != nil {
		return nil, err
	}
	item, err := service.UpdateGroupMapping(ctx, actor, req.Id, service.GroupMappingInput{
		Name: req.Name, Config: req.Config, Share: req.Share, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	result := biGroupMappingRow(item)
	return &result, nil
}

func (c *Controller) DeleteBiGroupMapping(ctx context.Context, req *v1.DeleteBiGroupMappingReq) (*v1.DeleteBiGroupMappingRes, error) {
	actor, err := biActor(ctx, "sys:bi_mapping:remove", mappingPath)
	if err != nil {
		return nil, err
	}
	if err = service.RemoveGroupMapping(ctx, actor, req.Id); err != nil {
		return nil, err
	}
	return &v1.DeleteBiGroupMappingRes{Removed: 1}, nil
}
