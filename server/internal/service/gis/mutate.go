package gis

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type GridInput struct {
	Kind       *string
	Level      *int
	Code       *string
	Name       *string
	ParentCode *string
	Jiedao     *string
	Ztype      *string
	AreaMeters *float64
	CenterLng  *float64
	CenterLat  *float64
	Geometry   *string
	Attrs      *string
}

type CommunityInput struct {
	Name      *string
	RegionXq  *string
	Jiedao    *string
	TypeName  *string
	Source    *string
	Addresses *[]string
	CenterLng *float64
	CenterLat *float64
	Geometry  *string
	GridName  *string
	GridCode  *string
	Alias     *[]string
	RegionJw  *string
}

type BuildingInput struct {
	Uid           *string
	BuildingNo    *string
	TypeName      *string
	CenterLng     *float64
	CenterLat     *float64
	Geometry      *string
	GridName      *string
	GridCode      *string
	CommunityId   *int
	CommunityName *string
	VillageId     *int
	VillageName   *string
}

type PoiInput struct {
	Name          *string
	TypeName      *string
	Exttype       *string
	Addresses     *[]string
	Alias         *[]string
	Jiedao        *string
	RegionJw      *string
	GridCode      *string
	GridName      *string
	Lng           *float64
	Lat           *float64
	PointX        *float64
	PointY        *float64
	CommunityId   *int
	CommunityName *string
	VillageId     *int
	VillageName   *string
}

type VillageInput struct {
	Name      *string
	Jiedao    *string
	TypeName  *string
	Source    *string
	Addresses *[]string
	CenterLng *float64
	CenterLat *float64
	Geometry  *string
	GridName  *string
	GridCode  *string
	Alias     *[]string
	RegionJw  *string
}

func nullableText(value string) any {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return gdb.Raw("NULL")
	}
	return trimmed
}

func setText(data map[string]any, column string, value *string, nullable bool) {
	if value == nil {
		return
	}
	if nullable {
		data[column] = nullableText(*value)
		return
	}
	data[column] = strings.TrimSpace(*value)
}

func setJSON(data map[string]any, column string, value *[]string) {
	if value == nil {
		return
	}
	items := *value
	if items == nil {
		items = []string{}
	}
	raw, _ := json.Marshal(items)
	data[column] = string(raw)
}

func setFloat(data map[string]any, column string, value *float64) {
	if value != nil {
		data[column] = *value
	}
}

func setIntID(data map[string]any, column string, value *int) {
	if value == nil {
		return
	}
	if *value <= 0 {
		data[column] = gdb.Raw("NULL")
		return
	}
	data[column] = *value
}

func updateRow(ctx context.Context, table string, id int, data map[string]any) error {
	if len(data) == 0 {
		return nil
	}
	_, err := g.DB().Model(table).Ctx(ctx).Where("id", id).Data(data).Update()
	return err
}

func UpdateGrid(ctx context.Context, id int, input GridInput) error {
	data := map[string]any{}
	setText(data, "kind", input.Kind, false)
	if input.Level != nil {
		data["level"] = *input.Level
	}
	setText(data, "code", input.Code, false)
	setText(data, "name", input.Name, false)
	setText(data, "parent_code", input.ParentCode, true)
	setText(data, "jiedao", input.Jiedao, false)
	setText(data, "ztype", input.Ztype, true)
	setFloat(data, "area_meters", input.AreaMeters)
	setFloat(data, "center_lng", input.CenterLng)
	setFloat(data, "center_lat", input.CenterLat)
	setText(data, "geometry", input.Geometry, true)
	setText(data, "attrs", input.Attrs, true)
	return updateRow(ctx, "gis_grid", id, data)
}

func UpdateCommunity(ctx context.Context, id int, input CommunityInput) error {
	data := map[string]any{}
	setText(data, "name", input.Name, false)
	setText(data, "region_xq", input.RegionXq, true)
	setText(data, "jiedao", input.Jiedao, true)
	setText(data, "type_name", input.TypeName, false)
	setText(data, "source", input.Source, true)
	setJSON(data, "addresses", input.Addresses)
	setFloat(data, "center_lng", input.CenterLng)
	setFloat(data, "center_lat", input.CenterLat)
	setText(data, "geometry", input.Geometry, true)
	setText(data, "grid_name", input.GridName, true)
	setText(data, "grid_code", input.GridCode, true)
	setJSON(data, "alias", input.Alias)
	setText(data, "region_jw", input.RegionJw, true)
	return updateRow(ctx, "gis_community", id, data)
}

func UpdateBuilding(ctx context.Context, id int, input BuildingInput) error {
	data := map[string]any{}
	setText(data, "uid", input.Uid, false)
	setText(data, "building_no", input.BuildingNo, true)
	setText(data, "type_name", input.TypeName, false)
	setFloat(data, "center_lng", input.CenterLng)
	setFloat(data, "center_lat", input.CenterLat)
	setText(data, "geometry", input.Geometry, true)
	setText(data, "grid_name", input.GridName, true)
	setText(data, "grid_code", input.GridCode, true)
	setIntID(data, "community_id", input.CommunityId)
	setText(data, "community_name", input.CommunityName, true)
	setIntID(data, "village_id", input.VillageId)
	setText(data, "village_name", input.VillageName, true)
	return updateRow(ctx, "gis_building", id, data)
}

func UpdatePoi(ctx context.Context, id int, input PoiInput) error {
	data := map[string]any{}
	setText(data, "name", input.Name, true)
	setText(data, "type_name", input.TypeName, true)
	setText(data, "exttype", input.Exttype, true)
	setJSON(data, "addresses", input.Addresses)
	setJSON(data, "alias", input.Alias)
	setText(data, "jiedao", input.Jiedao, true)
	setText(data, "region_jw", input.RegionJw, true)
	setText(data, "grid_code", input.GridCode, true)
	setText(data, "grid_name", input.GridName, true)
	setFloat(data, "lng", input.Lng)
	setFloat(data, "lat", input.Lat)
	setFloat(data, "point_x", input.PointX)
	setFloat(data, "point_y", input.PointY)
	setIntID(data, "community_id", input.CommunityId)
	setText(data, "community_name", input.CommunityName, true)
	setIntID(data, "village_id", input.VillageId)
	setText(data, "village_name", input.VillageName, true)
	return updateRow(ctx, "gis_poi", id, data)
}

func UpdateVillage(ctx context.Context, id int, input VillageInput) error {
	data := map[string]any{}
	setText(data, "name", input.Name, false)
	setText(data, "jiedao", input.Jiedao, true)
	setText(data, "type_name", input.TypeName, false)
	setText(data, "source", input.Source, true)
	setJSON(data, "addresses", input.Addresses)
	setFloat(data, "center_lng", input.CenterLng)
	setFloat(data, "center_lat", input.CenterLat)
	setText(data, "geometry", input.Geometry, true)
	setText(data, "grid_name", input.GridName, true)
	setText(data, "grid_code", input.GridCode, true)
	setJSON(data, "alias", input.Alias)
	setText(data, "region_jw", input.RegionJw, true)
	return updateRow(ctx, "gis_village", id, data)
}

func DeleteGrid(ctx context.Context, id int) error {
	_, err := g.DB().Model("gis_grid").Ctx(ctx).Where("id", id).Delete()
	return err
}

func DeleteCommunity(ctx context.Context, id int) error {
	if _, err := g.DB().Exec(ctx,
		"UPDATE gis_poi SET community_id = NULL, community_name = NULL WHERE community_id = ?", id); err != nil {
		return err
	}
	if _, err := g.DB().Exec(ctx,
		"UPDATE gis_building SET community_id = NULL, community_name = NULL WHERE community_id = ?", id); err != nil {
		return err
	}
	_, err := g.DB().Model("gis_community").Ctx(ctx).Where("id", id).Delete()
	return err
}

func DeleteBuilding(ctx context.Context, id int) error {
	_, err := g.DB().Model("gis_building").Ctx(ctx).Where("id", id).Delete()
	return err
}

func DeletePoi(ctx context.Context, id int) error {
	_, err := g.DB().Model("gis_poi").Ctx(ctx).Where("id", id).Delete()
	return err
}

func DeleteVillage(ctx context.Context, id int) error {
	if _, err := g.DB().Exec(ctx,
		"UPDATE gis_poi SET village_id = NULL, village_name = NULL WHERE village_id = ?", id); err != nil {
		return err
	}
	if _, err := g.DB().Exec(ctx,
		"UPDATE gis_building SET village_id = NULL, village_name = NULL WHERE village_id = ?", id); err != nil {
		return err
	}
	_, err := g.DB().Model("gis_village").Ctx(ctx).Where("id", id).Delete()
	return err
}
