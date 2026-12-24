// Package gis 暴露 GIS 基础数据的查询、编辑与重新采集接口。
package gis

import (
	"context"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	v1 "stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/convert"
	svc "stacktpl/server/internal/service/gis"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

var collectors = map[string]func(context.Context, int) (bool, string, error){
	"grids":       svc.CollectGrid,
	"communities": svc.CollectCommunity,
	"buildings":   svc.CollectBuilding,
	"pois":        svc.CollectPoi,
	"villages":    svc.CollectVillage,
}

var deleters = map[string]func(context.Context, int) error{
	"grids":       svc.DeleteGrid,
	"communities": svc.DeleteCommunity,
	"buildings":   svc.DeleteBuilding,
	"pois":        svc.DeletePoi,
	"villages":    svc.DeleteVillage,
}

func parseId(value string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || id <= 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "无效的 ID")
	}
	return id, nil
}

func requireView(ctx context.Context) error {
	_, err := guard.Require(ctx, "page:gis:view")
	return err
}

func (c *Controller) Summary(ctx context.Context, _ *v1.GisSummaryReq) (*v1.GisSummaryRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	data, err := svc.SummaryOf(ctx)
	if err != nil {
		return nil, err
	}
	out, err := convert.MapStruct[v1.GisSummary](data)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Controller) Grids(ctx context.Context, req *v1.GisGridsReq) (*v1.GisGridsRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	rows, err := svc.Grids(ctx, svc.GridFilter{Keyword: req.Keyword, Kind: req.Kind, Jiedao: req.Jiedao})
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisGrid](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisGridsRes{Rows: items}, nil
}

func (c *Controller) Grid(ctx context.Context, req *v1.GisGridReq) (*v1.GisGridRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	return gridResponse(ctx, id)
}

func (c *Controller) UpdateGrid(ctx context.Context, req *v1.GisUpdateGridReq) (*v1.GisUpdateGridRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:edit")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	input := svc.GridInput{
		Kind: req.Kind, Level: req.Level, Code: req.Code, Name: req.Name,
		ParentCode: req.ParentCode, Jiedao: req.Jiedao, Ztype: req.Ztype,
		AreaMeters: req.AreaMeters, CenterLng: req.CenterLng, CenterLat: req.CenterLat,
		Geometry: req.Geometry, Attrs: req.Attrs,
	}
	err = svc.UpdateGrid(ctx, id, input)
	writeAudit(ctx, identity.ID, identity.Name, "gis.grid.update", "编辑网格", strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return gridResponse(ctx, id)
}

func (c *Controller) Collect(ctx context.Context, req *v1.GisCollectReq) (*v1.GisCollectRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:collect")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	collect, exists := collectors[req.Kind]
	if !exists {
		return nil, gerror.NewCode(consts.CodeBadRequest, "不支持的数据类型")
	}
	ok, message, collectErr := collect(ctx, id)
	target := req.Kind + "/" + strconv.Itoa(id)
	writeAudit(ctx, identity.ID, identity.Name, "gis."+req.Kind+".collect", "重新采集 GIS 数据", target, collectErr)
	if collectErr != nil {
		return nil, collectErr
	}
	return &v1.GisCollectRes{Ok: ok, Message: message}, nil
}

func (c *Controller) Delete(ctx context.Context, req *v1.GisDeleteReq) (*v1.GisDeleteRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:remove")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	remove, exists := deleters[req.Kind]
	if !exists {
		return nil, gerror.NewCode(consts.CodeBadRequest, "不支持的数据类型")
	}
	err = remove(ctx, id)
	writeAudit(ctx, identity.ID, identity.Name, "gis."+req.Kind+".remove", "删除 GIS 数据", req.Kind+"/"+strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return &v1.GisDeleteRes{Removed: 1}, nil
}

func (c *Controller) Communities(ctx context.Context, req *v1.GisCommunitiesReq) (*v1.GisCommunitiesRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	rows, err := svc.Communities(ctx, svc.CommunityFilter{Keyword: req.Keyword, Jiedao: req.Jiedao})
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisCommunity](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisCommunitiesRes{Rows: items}, nil
}

func (c *Controller) Community(ctx context.Context, req *v1.GisCommunityReq) (*v1.GisCommunityRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	return communityResponse(ctx, id)
}

func (c *Controller) UpdateCommunity(ctx context.Context, req *v1.GisUpdateCommunityReq) (*v1.GisUpdateCommunityRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:edit")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	name := req.Name
	input := svc.CommunityInput{
		Name: &name, RegionXq: req.RegionXq, Jiedao: req.Jiedao, TypeName: req.TypeName,
		Source: req.Source, Addresses: req.Addresses, CenterLng: req.CenterLng, CenterLat: req.CenterLat,
		Geometry: req.Geometry, GridName: req.GridName, GridCode: req.GridCode,
		Alias: req.Alias, RegionJw: req.RegionJw,
	}
	err = svc.UpdateCommunity(ctx, id, input)
	writeAudit(ctx, identity.ID, identity.Name, "gis.communities.update", "编辑小区", strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return communityResponse(ctx, id)
}

func (c *Controller) Buildings(ctx context.Context, req *v1.GisBuildingsReq) (*v1.GisBuildingsRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	rows, err := svc.BuildingsByCommunity(ctx, id, req.Keyword)
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisBuilding](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisBuildingsRes{Rows: items}, nil
}

func (c *Controller) Building(ctx context.Context, req *v1.GisBuildingReq) (*v1.GisBuildingRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	return buildingResponse(ctx, id)
}

func (c *Controller) UpdateBuilding(ctx context.Context, req *v1.GisUpdateBuildingReq) (*v1.GisUpdateBuildingRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:edit")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	input := svc.BuildingInput{
		Uid: req.Uid, BuildingNo: req.BuildingNo, TypeName: req.TypeName,
		CenterLng: req.CenterLng, CenterLat: req.CenterLat, Geometry: req.Geometry,
		GridName: req.GridName, GridCode: req.GridCode, CommunityId: req.CommunityId,
		CommunityName: req.CommunityName, VillageId: req.VillageId, VillageName: req.VillageName,
	}
	err = svc.UpdateBuilding(ctx, id, input)
	writeAudit(ctx, identity.ID, identity.Name, "gis.buildings.update", "编辑楼栋", strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return buildingResponse(ctx, id)
}

func (c *Controller) Pois(ctx context.Context, req *v1.GisPoisReq) (*v1.GisPoisRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	rows, err := svc.Pois(ctx, svc.PoiFilter{
		Keyword: req.Keyword, Exttype: req.Exttype, Jiedao: req.Jiedao,
		TypeName: req.TypeName, Community: req.Community, Village: req.Village,
	})
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisPoi](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisPoisRes{Rows: items}, nil
}

func (c *Controller) Poi(ctx context.Context, req *v1.GisPoiReq) (*v1.GisPoiRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	return poiResponse(ctx, id)
}

func (c *Controller) UpdatePoi(ctx context.Context, req *v1.GisUpdatePoiReq) (*v1.GisUpdatePoiRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:edit")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	input := svc.PoiInput{
		Name: req.Name, TypeName: req.TypeName, Exttype: req.Exttype,
		Addresses: req.Addresses, Alias: req.Alias, Jiedao: req.Jiedao, RegionJw: req.RegionJw,
		GridCode: req.GridCode, GridName: req.GridName, Lng: req.Lng, Lat: req.Lat,
		PointX: req.PointX, PointY: req.PointY, CommunityId: req.CommunityId,
		CommunityName: req.CommunityName, VillageId: req.VillageId, VillageName: req.VillageName,
	}
	err = svc.UpdatePoi(ctx, id, input)
	writeAudit(ctx, identity.ID, identity.Name, "gis.pois.update", "编辑 POI", strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return poiResponse(ctx, id)
}

func (c *Controller) Villages(ctx context.Context, req *v1.GisVillagesReq) (*v1.GisVillagesRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	rows, err := svc.Villages(ctx, svc.VillageFilter{Keyword: req.Keyword, Jiedao: req.Jiedao})
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisVillage](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisVillagesRes{Rows: items}, nil
}

func (c *Controller) Village(ctx context.Context, req *v1.GisVillageReq) (*v1.GisVillageRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	return villageResponse(ctx, id)
}

func (c *Controller) UpdateVillage(ctx context.Context, req *v1.GisUpdateVillageReq) (*v1.GisUpdateVillageRes, error) {
	identity, err := guard.Require(ctx, "sys:gis:edit")
	if err != nil {
		return nil, err
	}
	id, err := parseId(req.Id)
	if err != nil {
		return nil, err
	}
	name := req.Name
	input := svc.VillageInput{
		Name: &name, Jiedao: req.Jiedao, TypeName: req.TypeName, Source: req.Source,
		Addresses: req.Addresses, CenterLng: req.CenterLng, CenterLat: req.CenterLat,
		Geometry: req.Geometry, GridName: req.GridName, GridCode: req.GridCode,
		Alias: req.Alias, RegionJw: req.RegionJw,
	}
	err = svc.UpdateVillage(ctx, id, input)
	writeAudit(ctx, identity.ID, identity.Name, "gis.villages.update", "编辑村", strconv.Itoa(id), err)
	if err != nil {
		return nil, err
	}
	return villageResponse(ctx, id)
}

func (c *Controller) Geometries(ctx context.Context, req *v1.GisGeometriesReq) (*v1.GisGeometriesRes, error) {
	if err := requireView(ctx); err != nil {
		return nil, err
	}
	ids, err := svc.ParseIds(req.Ids)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	rows, err := svc.Geometries(ctx, req.Kind, ids)
	if err != nil {
		return nil, err
	}
	items, err := convert.MapStructs[*v1.GisGeometry](rows)
	if err != nil {
		return nil, err
	}
	return &v1.GisGeometriesRes{Rows: items}, nil
}

func gridResponse(ctx context.Context, id int) (*v1.GisGrid, error) {
	row, err := svc.GetGrid(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "网格不存在")
	}
	item, err := convert.MapStruct[v1.GisGrid](*row)
	return &item, err
}

func communityResponse(ctx context.Context, id int) (*v1.GisCommunity, error) {
	row, err := svc.GetCommunity(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "小区不存在")
	}
	item, err := convert.MapStruct[v1.GisCommunity](*row)
	return &item, err
}

func buildingResponse(ctx context.Context, id int) (*v1.GisBuilding, error) {
	row, err := svc.GetBuilding(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "楼栋不存在")
	}
	item, err := convert.MapStruct[v1.GisBuilding](*row)
	return &item, err
}

func poiResponse(ctx context.Context, id int) (*v1.GisPoi, error) {
	row, err := svc.GetPoi(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "POI 不存在")
	}
	item, err := convert.MapStruct[v1.GisPoi](*row)
	return &item, err
}

func villageResponse(ctx context.Context, id int) (*v1.GisVillage, error) {
	row, err := svc.GetVillage(ctx, id)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "村不存在")
	}
	item, err := convert.MapStruct[v1.GisVillage](*row)
	return &item, err
}

func writeAudit(ctx context.Context, operatorID, operatorName, path, label, target string, err error) {
	audit.Write(ctx, audit.Entry{
		Path:         path,
		Label:        label,
		OperatorID:   operatorID,
		OperatorName: operatorName,
		Target:       target,
		Err:          err,
	})
}
