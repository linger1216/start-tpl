// Package gis 读取并维护 gis_ 开头的空间基础数据表。
//
// 这些表由外部同步脚本写入，字段口径与 geometry 项目保持一致；
// 这里只做查询、局部维护，以及从一张图按名称重新采集点位/面。
package gis

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/library/convert"
)

type Summary struct {
	Grids       int `json:"grids"`
	AreaGrids   int `json:"areaGrids"`
	FireGrids   int `json:"fireGrids"`
	DutyGrids   int `json:"dutyGrids"`
	Communities int `json:"communities"`
	Buildings   int `json:"buildings"`
	Pois        int `json:"pois"`
	Villages    int `json:"villages"`
}

type Grid struct {
	Id          int      `json:"id"`
	Kind        string   `json:"kind"`
	Level       int      `json:"level"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	ParentCode  *string  `json:"parentCode"`
	Jiedao      string   `json:"jiedao"`
	Ztype       *string  `json:"ztype"`
	AreaMeters  *float64 `json:"areaMeters"`
	CenterLng   *float64 `json:"centerLng"`
	CenterLat   *float64 `json:"centerLat"`
	Geometry    string   `json:"geometry,omitempty"`
	Attrs       *string  `json:"attrs,omitempty"`
	HasGeometry bool     `json:"hasGeometry"`
}

type Community struct {
	Id            int      `json:"id"`
	Name          string   `json:"name"`
	RegionXq      *string  `json:"regionXq"`
	Jiedao        *string  `json:"jiedao"`
	TypeName      string   `json:"typeName"`
	Source        *string  `json:"source"`
	Addresses     []string `json:"addresses"`
	CenterLng     *float64 `json:"centerLng"`
	CenterLat     *float64 `json:"centerLat"`
	Geometry      string   `json:"geometry,omitempty"`
	GridName      *string  `json:"gridName"`
	GridCode      *string  `json:"gridCode"`
	Alias         []string `json:"alias"`
	RegionJw      *string  `json:"regionJw"`
	UpdatedAt     string   `json:"updatedAt"`
	HasGeometry   bool     `json:"hasGeometry"`
	BuildingCount int      `json:"buildingCount"`
	PoiCount      int      `json:"poiCount"`
}

type Building struct {
	Id            int      `json:"id"`
	Uid           string   `json:"uid"`
	BuildingNo    *string  `json:"buildingNo"`
	TypeName      string   `json:"typeName"`
	CenterLng     *float64 `json:"centerLng"`
	CenterLat     *float64 `json:"centerLat"`
	Geometry      string   `json:"geometry,omitempty"`
	GridName      *string  `json:"gridName"`
	GridCode      *string  `json:"gridCode"`
	CommunityId   *int     `json:"communityId"`
	VillageId     *int     `json:"villageId"`
	VillageName   *string  `json:"villageName"`
	CommunityName *string  `json:"communityName"`
	UpdatedAt     string   `json:"updatedAt"`
	HasGeometry   bool     `json:"hasGeometry"`
}

type Poi struct {
	Id            int      `json:"id"`
	Uid           string   `json:"uid"`
	Name          *string  `json:"name"`
	TypeName      *string  `json:"typeName"`
	Exttype       *string  `json:"exttype"`
	Addresses     []string `json:"addresses"`
	Alias         []string `json:"alias"`
	Jiedao        *string  `json:"jiedao"`
	RegionJw      *string  `json:"regionJw"`
	GridCode      *string  `json:"gridCode"`
	GridName      *string  `json:"gridName"`
	Lng           *float64 `json:"lng"`
	Lat           *float64 `json:"lat"`
	PointX        *float64 `json:"pointX"`
	PointY        *float64 `json:"pointY"`
	CommunityId   *int     `json:"communityId"`
	CommunityName *string  `json:"communityName"`
	VillageId     *int     `json:"villageId"`
	VillageName   *string  `json:"villageName"`
	Address       *string  `json:"address,omitempty"`
	UpdatedAt     string   `json:"updatedAt"`
}

type Village struct {
	Id          int      `json:"id"`
	Name        string   `json:"name"`
	Jiedao      *string  `json:"jiedao"`
	TypeName    string   `json:"typeName"`
	Source      *string  `json:"source"`
	Addresses   []string `json:"addresses"`
	CenterLng   *float64 `json:"centerLng"`
	CenterLat   *float64 `json:"centerLat"`
	Geometry    string   `json:"geometry,omitempty"`
	GridName    *string  `json:"gridName"`
	GridCode    *string  `json:"gridCode"`
	Alias       []string `json:"alias"`
	RegionJw    *string  `json:"regionJw"`
	UpdatedAt   string   `json:"updatedAt"`
	HasGeometry bool     `json:"hasGeometry"`
	PoiCount    int      `json:"poiCount"`
}

type Geometry struct {
	Id        int      `json:"id"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Geometry  string   `json:"geometry"`
	CenterLng *float64 `json:"centerLng"`
	CenterLat *float64 `json:"centerLat"`
}

type GridFilter struct {
	Keyword string
	Kind    string
	Jiedao  string
}

type CommunityFilter struct {
	Keyword string
	Jiedao  string
}

type PoiFilter struct {
	Keyword   string
	Exttype   string
	Jiedao    string
	TypeName  string
	Community int
	Village   int
}

type VillageFilter struct {
	Keyword string
	Jiedao  string
}

// where 收集查询条件，避免每个列表函数重复拼 "1 = 1" 与 args。
type where struct {
	clauses []string
	args    []any
}

func (w *where) add(clause string, args ...any) {
	w.clauses = append(w.clauses, clause)
	w.args = append(w.args, args...)
}

func (w *where) addLike(keyword string, columns ...string) {
	value := strings.TrimSpace(keyword)
	if value == "" {
		return
	}
	like := "%" + convert.EscapeLike(value) + "%"
	parts := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, column+" LIKE ? ESCAPE '!'")
		args = append(args, like)
	}
	w.add("("+strings.Join(parts, " OR ")+")", args...)
}

func (w *where) sql() string {
	if len(w.clauses) == 0 {
		return "1 = 1"
	}
	return strings.Join(w.clauses, " AND ")
}

func SummaryOf(ctx context.Context) (Summary, error) {
	var out Summary
	queries := []struct {
		target *int
		sql    string
	}{
		{&out.Grids, "SELECT COUNT(*) FROM gis_grid"},
		{&out.AreaGrids, "SELECT COUNT(*) FROM gis_grid WHERE kind = '片区网格' OR level = 1"},
		{&out.FireGrids, "SELECT COUNT(*) FROM gis_grid WHERE kind = '消防网格'"},
		{&out.DutyGrids, "SELECT COUNT(*) FROM gis_grid WHERE kind = '责任网格'"},
		{&out.Communities, "SELECT COUNT(*) FROM gis_community"},
		{&out.Buildings, "SELECT COUNT(*) FROM gis_building"},
		{&out.Pois, "SELECT COUNT(*) FROM gis_poi"},
		{&out.Villages, "SELECT COUNT(*) FROM gis_village"},
	}
	for _, query := range queries {
		value, err := g.DB().GetValue(ctx, query.sql)
		if err != nil {
			return out, err
		}
		*query.target = value.Int()
	}
	return out, nil
}

func stringField(record gdb.Record, key string) string {
	if record[key] == nil || record[key].IsNil() {
		return ""
	}
	return record[key].String()
}

func optionalString(record gdb.Record, key string) *string {
	value := stringField(record, key)
	if value == "" {
		return nil
	}
	return &value
}

func optionalFloat(record gdb.Record, key string) *float64 {
	if record[key] == nil || record[key].IsNil() {
		return nil
	}
	value := record[key].Float64()
	return &value
}

func optionalInt(record gdb.Record, key string) *int {
	if record[key] == nil || record[key].IsNil() {
		return nil
	}
	value := record[key].Int()
	return &value
}

func decodeStrings(record gdb.Record, key string) []string {
	raw := strings.TrimSpace(stringField(record, key))
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func hasGeometry(record gdb.Record) bool {
	return record["has_geometry"] != nil && record["has_geometry"].Int() > 0
}

func mapGrid(record gdb.Record) Grid {
	return Grid{
		Id:          record["id"].Int(),
		Kind:        record["kind"].String(),
		Level:       record["level"].Int(),
		Code:        record["code"].String(),
		Name:        record["name"].String(),
		ParentCode:  optionalString(record, "parent_code"),
		Jiedao:      record["jiedao"].String(),
		Ztype:       optionalString(record, "ztype"),
		AreaMeters:  optionalFloat(record, "area_meters"),
		CenterLng:   optionalFloat(record, "center_lng"),
		CenterLat:   optionalFloat(record, "center_lat"),
		Geometry:    stringField(record, "geometry"),
		Attrs:       optionalString(record, "attrs"),
		HasGeometry: hasGeometry(record),
	}
}

func mapCommunity(record gdb.Record) Community {
	return Community{
		Id:            record["id"].Int(),
		Name:          record["name"].String(),
		RegionXq:      optionalString(record, "region_xq"),
		Jiedao:        optionalString(record, "jiedao"),
		TypeName:      record["type_name"].String(),
		Source:        optionalString(record, "source"),
		Addresses:     decodeStrings(record, "addresses"),
		CenterLng:     optionalFloat(record, "center_lng"),
		CenterLat:     optionalFloat(record, "center_lat"),
		Geometry:      stringField(record, "geometry"),
		GridName:      optionalString(record, "grid_name"),
		GridCode:      optionalString(record, "grid_code"),
		Alias:         decodeStrings(record, "alias"),
		RegionJw:      optionalString(record, "region_jw"),
		UpdatedAt:     stringField(record, "updated_at"),
		HasGeometry:   hasGeometry(record),
		BuildingCount: record["building_count"].Int(),
		PoiCount:      record["poi_count"].Int(),
	}
}

func mapBuilding(record gdb.Record) Building {
	return Building{
		Id:            record["id"].Int(),
		Uid:           record["uid"].String(),
		BuildingNo:    optionalString(record, "building_no"),
		TypeName:      record["type_name"].String(),
		CenterLng:     optionalFloat(record, "center_lng"),
		CenterLat:     optionalFloat(record, "center_lat"),
		Geometry:      stringField(record, "geometry"),
		GridName:      optionalString(record, "grid_name"),
		GridCode:      optionalString(record, "grid_code"),
		CommunityId:   optionalInt(record, "community_id"),
		CommunityName: optionalString(record, "community_name"),
		VillageId:     optionalInt(record, "village_id"),
		VillageName:   optionalString(record, "village_name"),
		UpdatedAt:     stringField(record, "updated_at"),
		HasGeometry:   hasGeometry(record),
	}
}

func mapPoi(record gdb.Record, withDetail bool) Poi {
	item := Poi{
		Id:            record["id"].Int(),
		Uid:           record["uid"].String(),
		Name:          optionalString(record, "name"),
		TypeName:      optionalString(record, "type_name"),
		Exttype:       optionalString(record, "exttype"),
		Jiedao:        optionalString(record, "jiedao"),
		RegionJw:      optionalString(record, "region_jw"),
		GridCode:      optionalString(record, "grid_code"),
		GridName:      optionalString(record, "grid_name"),
		Lng:           optionalFloat(record, "lng"),
		Lat:           optionalFloat(record, "lat"),
		PointX:        optionalFloat(record, "point_x"),
		PointY:        optionalFloat(record, "point_y"),
		CommunityId:   optionalInt(record, "community_id"),
		CommunityName: optionalString(record, "community_name"),
		VillageId:     optionalInt(record, "village_id"),
		VillageName:   optionalString(record, "village_name"),
		Address:       optionalString(record, "address"),
		UpdatedAt:     stringField(record, "updated_at"),
		Addresses:     []string{},
		Alias:         []string{},
	}
	if withDetail {
		item.Addresses = decodeStrings(record, "addresses")
		item.Alias = decodeStrings(record, "alias")
	}
	return item
}

func mapVillage(record gdb.Record) Village {
	return Village{
		Id:          record["id"].Int(),
		Name:        record["name"].String(),
		Jiedao:      optionalString(record, "jiedao"),
		TypeName:    record["type_name"].String(),
		Source:      optionalString(record, "source"),
		Addresses:   decodeStrings(record, "addresses"),
		CenterLng:   optionalFloat(record, "center_lng"),
		CenterLat:   optionalFloat(record, "center_lat"),
		Geometry:    stringField(record, "geometry"),
		GridName:    optionalString(record, "grid_name"),
		GridCode:    optionalString(record, "grid_code"),
		Alias:       decodeStrings(record, "alias"),
		RegionJw:    optionalString(record, "region_jw"),
		UpdatedAt:   stringField(record, "updated_at"),
		HasGeometry: hasGeometry(record),
		PoiCount:    record["poi_count"].Int(),
	}
}

func getByID[T any](ctx context.Context, sql string, id int, mapper func(gdb.Record) T) (*T, error) {
	record, err := g.DB().GetOne(ctx, sql, id)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	item := mapper(record)
	return &item, nil
}

func Grids(ctx context.Context, filter GridFilter) ([]Grid, error) {
	var conditions where
	if value := strings.TrimSpace(filter.Kind); value != "" {
		conditions.add("kind = ?", value)
	}
	if value := strings.TrimSpace(filter.Jiedao); value != "" {
		conditions.add("jiedao = ?", value)
	}
	conditions.addLike(filter.Keyword, "name", "code", "jiedao", "COALESCE(ztype,'')")
	sql := `SELECT id, kind, level, code, name, parent_code, jiedao, ztype, area_meters, center_lng, center_lat,
		(geometry IS NOT NULL AND geometry <> '') AS has_geometry
		FROM gis_grid WHERE ` + conditions.sql() + ` ORDER BY jiedao, level, code, id`
	records, err := g.DB().GetAll(ctx, sql, conditions.args...)
	if err != nil {
		return nil, err
	}
	out := make([]Grid, 0, len(records))
	for _, record := range records {
		out = append(out, mapGrid(record))
	}
	return out, nil
}

func GetGrid(ctx context.Context, id int) (*Grid, error) {
	return getByID(ctx, `SELECT id, kind, level, code, name, parent_code, jiedao, ztype, area_meters, center_lng, center_lat,
		COALESCE(geometry,'') AS geometry, attrs,
		(geometry IS NOT NULL AND geometry <> '') AS has_geometry
		FROM gis_grid WHERE id = ?`, id, mapGrid)
}

func Communities(ctx context.Context, filter CommunityFilter) ([]Community, error) {
	var conditions where
	if value := strings.TrimSpace(filter.Jiedao); value != "" {
		conditions.add("c.jiedao = ?", value)
	}
	conditions.addLike(filter.Keyword,
		"c.name", "COALESCE(c.region_xq,'')", "COALESCE(c.jiedao,'')", "COALESCE(c.grid_name,'')",
		"COALESCE(c.grid_code,'')", "COALESCE(c.region_jw,'')",
		"CAST(COALESCE(c.addresses,'[]') AS CHAR)", "CAST(COALESCE(c.alias,'[]') AS CHAR)")
	sql := `SELECT c.id, c.name, c.region_xq, c.jiedao, c.type_name, c.source, c.addresses, c.center_lng, c.center_lat,
		c.grid_name, c.grid_code, c.alias, c.region_jw, c.updated_at,
		(c.geometry IS NOT NULL AND c.geometry <> '') AS has_geometry,
		(SELECT COUNT(*) FROM gis_building b WHERE b.community_id = c.id) AS building_count,
		(SELECT COUNT(*) FROM gis_poi p WHERE p.community_id = c.id) AS poi_count
		FROM gis_community c WHERE ` + conditions.sql() + ` ORDER BY c.jiedao, c.name`
	records, err := g.DB().GetAll(ctx, sql, conditions.args...)
	if err != nil {
		return nil, err
	}
	out := make([]Community, 0, len(records))
	for _, record := range records {
		out = append(out, mapCommunity(record))
	}
	return out, nil
}

func GetCommunity(ctx context.Context, id int) (*Community, error) {
	return getByID(ctx, `SELECT c.id, c.name, c.region_xq, c.jiedao, c.type_name, c.source, c.addresses, c.center_lng, c.center_lat,
		COALESCE(c.geometry,'') AS geometry, c.grid_name, c.grid_code, c.alias, c.region_jw, c.updated_at,
		(c.geometry IS NOT NULL AND c.geometry <> '') AS has_geometry,
		(SELECT COUNT(*) FROM gis_building b WHERE b.community_id = c.id) AS building_count,
		(SELECT COUNT(*) FROM gis_poi p WHERE p.community_id = c.id) AS poi_count
		FROM gis_community c WHERE c.id = ?`, id, mapCommunity)
}

func BuildingsByCommunity(ctx context.Context, communityID int, keyword string) ([]Building, error) {
	conditions := where{}
	conditions.add("community_id = ?", communityID)
	conditions.addLike(keyword, "COALESCE(building_no,'')", "uid", "COALESCE(community_name,'')", "COALESCE(grid_name,'')")
	sql := `SELECT id, uid, building_no, type_name, center_lng, center_lat, grid_name, grid_code,
		community_id, community_name, village_id, village_name, updated_at,
		(geometry IS NOT NULL AND geometry <> '') AS has_geometry
		FROM gis_building WHERE ` + conditions.sql() + ` ORDER BY id`
	records, err := g.DB().GetAll(ctx, sql, conditions.args...)
	if err != nil {
		return nil, err
	}
	out := make([]Building, 0, len(records))
	for _, record := range records {
		out = append(out, mapBuilding(record))
	}
	return out, nil
}

func GetBuilding(ctx context.Context, id int) (*Building, error) {
	return getByID(ctx, `SELECT id, uid, building_no, type_name, center_lng, center_lat,
		COALESCE(geometry,'') AS geometry, grid_name, grid_code, community_id, community_name, village_id, village_name, updated_at,
		(geometry IS NOT NULL AND geometry <> '') AS has_geometry
		FROM gis_building WHERE id = ?`, id, mapBuilding)
}

func Pois(ctx context.Context, filter PoiFilter) ([]Poi, error) {
	var conditions where
	if value := strings.TrimSpace(filter.Exttype); value != "" {
		conditions.add("exttype = ?", value)
	}
	if value := strings.TrimSpace(filter.Jiedao); value != "" {
		conditions.add("jiedao = ?", value)
	}
	if value := strings.TrimSpace(filter.TypeName); value != "" {
		conditions.add("(type_name = ? OR type_name LIKE ? ESCAPE '!')", value, convert.EscapeLike(value)+"|%")
	}
	if filter.Community > 0 {
		conditions.add("community_id = ?", filter.Community)
	}
	if filter.Village > 0 {
		conditions.add("village_id = ?", filter.Village)
	}
	conditions.addLike(filter.Keyword,
		"COALESCE(name,'')", "COALESCE(type_name,'')", "COALESCE(exttype,'')", "COALESCE(jiedao,'')",
		"COALESCE(community_name,'')", "COALESCE(village_name,'')", "COALESCE(grid_name,'')",
		"CAST(COALESCE(addresses,'[]') AS CHAR)")
	sql := `SELECT id, uid, name, type_name, exttype, jiedao, region_jw, grid_code, grid_name, lng, lat, point_x, point_y,
		community_id, community_name, village_id, village_name, updated_at,
		JSON_UNQUOTE(JSON_EXTRACT(addresses, '$[0]')) AS address
		FROM gis_poi WHERE ` + conditions.sql() + ` ORDER BY jiedao, name, id`
	records, err := g.DB().GetAll(ctx, sql, conditions.args...)
	if err != nil {
		return nil, err
	}
	out := make([]Poi, 0, len(records))
	for _, record := range records {
		out = append(out, mapPoi(record, false))
	}
	return out, nil
}

func GetPoi(ctx context.Context, id int) (*Poi, error) {
	return getByID(ctx, `SELECT id, uid, name, type_name, exttype, addresses, alias, jiedao, region_jw,
		grid_code, grid_name, lng, lat, point_x, point_y, community_id, community_name, village_id, village_name, updated_at,
		JSON_UNQUOTE(JSON_EXTRACT(addresses, '$[0]')) AS address
		FROM gis_poi WHERE id = ?`, id, func(record gdb.Record) Poi { return mapPoi(record, true) })
}

func Villages(ctx context.Context, filter VillageFilter) ([]Village, error) {
	conditions := where{}
	if value := strings.TrimSpace(filter.Jiedao); value != "" {
		conditions.add("v.jiedao = ?", value)
	}
	conditions.addLike(filter.Keyword,
		"v.name", "COALESCE(v.jiedao,'')", "COALESCE(v.region_jw,'')", "COALESCE(v.grid_name,'')",
		"COALESCE(v.grid_code,'')", "CAST(COALESCE(v.addresses,'[]') AS CHAR)", "CAST(COALESCE(v.alias,'[]') AS CHAR)")
	sql := `SELECT v.id, v.name, v.jiedao, v.type_name, v.source, v.addresses, v.center_lng, v.center_lat,
		v.grid_name, v.grid_code, v.alias, v.region_jw, v.updated_at,
		(v.geometry IS NOT NULL AND v.geometry <> '') AS has_geometry,
		(SELECT COUNT(*) FROM gis_poi p WHERE p.village_id = v.id) AS poi_count
		FROM gis_village v WHERE ` + conditions.sql() + ` ORDER BY v.jiedao, v.name`
	records, err := g.DB().GetAll(ctx, sql, conditions.args...)
	if err != nil {
		return nil, err
	}
	out := make([]Village, 0, len(records))
	for _, record := range records {
		out = append(out, mapVillage(record))
	}
	return out, nil
}

func GetVillage(ctx context.Context, id int) (*Village, error) {
	return getByID(ctx, `SELECT v.id, v.name, v.jiedao, v.type_name, v.source, v.addresses, v.center_lng, v.center_lat,
		COALESCE(v.geometry,'') AS geometry, v.grid_name, v.grid_code, v.alias, v.region_jw, v.updated_at,
		(v.geometry IS NOT NULL AND v.geometry <> '') AS has_geometry,
		(SELECT COUNT(*) FROM gis_poi p WHERE p.village_id = v.id) AS poi_count
		FROM gis_village v WHERE v.id = ?`, id, mapVillage)
}

// Geometries 按 kind + ids 批量取面；ids 为空时返回空。
func Geometries(ctx context.Context, kind string, ids []int) ([]Geometry, error) {
	if len(ids) == 0 {
		return []Geometry{}, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	in := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	var query string
	switch kind {
	case "grid":
		query = `SELECT id, kind, name, COALESCE(geometry,'') AS geometry, center_lng, center_lat FROM gis_grid WHERE id IN (` + in + `)`
	case "community":
		query = `SELECT id, name, COALESCE(geometry,'') AS geometry, center_lng, center_lat FROM gis_community WHERE id IN (` + in + `)`
	case "building":
		query = `SELECT id, TRIM(CONCAT(COALESCE(community_name,''), COALESCE(building_no,''))) AS name,
			COALESCE(geometry,'') AS geometry, center_lng, center_lat FROM gis_building WHERE id IN (` + in + `)`
	case "village":
		query = `SELECT id, name, COALESCE(geometry,'') AS geometry, center_lng, center_lat FROM gis_village WHERE id IN (` + in + `)`
	default:
		return []Geometry{}, nil
	}
	records, err := g.DB().GetAll(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	out := make([]Geometry, 0, len(records))
	for _, record := range records {
		out = append(out, Geometry{
			Id:        record["id"].Int(),
			Kind:      kind,
			Name:      record["name"].String(),
			Geometry:  stringField(record, "geometry"),
			CenterLng: optionalFloat(record, "center_lng"),
			CenterLat: optionalFloat(record, "center_lat"),
		})
	}
	return out, nil
}

func ParseIds(value string) ([]int, error) {
	if strings.TrimSpace(value) == "" {
		return []int{}, nil
	}
	parts := strings.Split(value, ",")
	out := make([]int, 0, len(parts))
	seen := map[int]bool{}
	for _, part := range parts {
		text := strings.TrimSpace(part)
		if text == "" {
			continue
		}
		id, err := strconv.Atoi(text)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("无效的 ID: %s", text)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}
