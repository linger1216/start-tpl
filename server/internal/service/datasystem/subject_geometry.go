package datasystem

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/datasystem"
	"stacktpl/server/internal/model/entity"
)

// 地图几何:档案自身的点/面,以及盖在它上面的上层面(小区、网格)。
//
// 上层面不从档案表里现取,而是复用同步时已经算好的关联:
// 一条原始数据往往同时关联到「本档案」和「命中的面档案」——
// 原始数据是同一个点位,面档案是把点位装进去的那一层。
// 所以「档案 → 自己的原始数据 → 同源的其它档案」就是上层面。
const (
	// geometryFaceTypes 是参与展示的面类型:小区、片区网格、责任网格。
	geometryFaceTypes = "community,grid_area,grid_owner"
	// geometryFaceTypeLimit 是上层面数量上限:同一点位可能落在多个网格里,
	// 详情页只画最贴心的几层,免得地图糊成一片。
	geometryFaceTypeLimit = 12
)

// SubjectGeometryOf 读档案的地图几何:自身的点与面,以及盖在它上面的上层面。
func SubjectGeometryOf(ctx context.Context, id string) (datasystem.SubjectGeometry, error) {
	row, err := dataRecord[entity.DataSubject](
		dao.DataSubject.Ctx(ctx).FieldsEx("history_json").Where("id", id), "主体档案")
	if err != nil {
		return datasystem.SubjectGeometry{}, err
	}
	subject, err := decodeSubject(row)
	if err != nil {
		return datasystem.SubjectGeometry{}, err
	}
	result := datasystem.SubjectGeometry{
		SubjectID:   subject.ID,
		SubjectType: subject.SubjectType,
		Name:        subject.SubjectName,
		Layers:      []datasystem.SubjectGeometryLayer{},
	}
	if point, ok := subjectGeometryPoint(subject.Attrs); ok {
		result.Point = &point
	}
	if face, ok := subjectGeometryFace(subject.Attrs); ok {
		result.Face = &face
	}
	layers, err := subjectGeometryLayers(ctx, subject)
	if err != nil {
		return datasystem.SubjectGeometry{}, err
	}
	if layers != nil {
		result.Layers = layers
	}
	return result, nil
}

// subjectGeometryPoint 取档案自己的点:档案坐标统一存经度/纬度,
// 网格档案存的是中心经度/中心纬度,两套键都认。
func subjectGeometryPoint(attrs map[string]Attribute) (datasystem.SubjectGeometryPoint, bool) {
	lng, lngOK := subjectGeometryNumber(attrs, "jing_du", "center_lng")
	lat, latOK := subjectGeometryNumber(attrs, "wei_du", "center_lat")
	if !lngOK || !latOK {
		return datasystem.SubjectGeometryPoint{}, false
	}
	return datasystem.SubjectGeometryPoint{Lng: lng, Lat: lat}, true
}

// subjectGeometryFace 取档案自己的面:字段键固定为 boundary(边界)。
func subjectGeometryFace(attrs map[string]Attribute) (datasystem.SubjectGeometryFace, bool) {
	geometry, ok := subjectBoundaryGeometry(attrs)
	if !ok {
		return datasystem.SubjectGeometryFace{}, false
	}
	return datasystem.SubjectGeometryFace{Polygons: geometryFacePolygons(geometry)}, true
}

// subjectBoundaryGeometry 解析档案的 boundary 面;同一份 WKT 会被多个档案反复用到,
// 走空间解析缓存,避免每次都重新扫一遍这段文本。
func subjectBoundaryGeometry(attrs map[string]Attribute) (*spatialGeometry, bool) {
	attr, exists := attrs["boundary"]
	if !exists {
		return nil, false
	}
	geometry, err := parseSpatialGeometryCached(attr.Value)
	if err != nil || geometry == nil {
		return nil, false
	}
	return geometry, true
}

// geometryFacePolygons 把解析出的多边形按「外环 + 洞」分组,供前端直接画到地图上。
func geometryFacePolygons(geometry *spatialGeometry) []datasystem.SubjectGeometryPolygon {
	if geometry == nil {
		return nil
	}
	polygons := make([]datasystem.SubjectGeometryPolygon, 0, len(geometry.Polygons))
	for _, polygon := range geometry.Polygons {
		outer := geometryRingPoints(polygon.Outer)
		if len(outer) < 3 {
			continue
		}
		holes := make([][][]float64, 0, len(polygon.Holes))
		for _, hole := range polygon.Holes {
			if holePoints := geometryRingPoints(hole); len(holePoints) >= 3 {
				holes = append(holes, holePoints)
			}
		}
		polygons = append(polygons, datasystem.SubjectGeometryPolygon{Outer: outer, Holes: holes})
	}
	return polygons
}

func geometryRingPoints(ring spatialRing) [][]float64 {
	points := make([][]float64, 0, len(ring))
	for _, point := range ring {
		points = append(points, []float64{point.X, point.Y})
	}
	return points
}

// subjectGeometryLayers 取盖在本档案上面的面。
//
// 关系来自同步时写下的 data_subject_link:同一批原始数据既建了这份档案,
// 也命中了小区/网格面档案。先分出「属于本档案自己」的原始记录
// (原始记录关联型映射),再取共享这些原始记录的面。
func subjectGeometryLayers(ctx context.Context, subject Subject) ([]datasystem.SubjectGeometryLayer, error) {
	rawIDs, err := subjectOwnRawRecords(ctx, subject)
	if err != nil || len(rawIDs) == 0 {
		return nil, err
	}
	var links []entity.DataSubjectLink
	if err = dao.DataSubjectLink.Ctx(ctx).
		WhereIn("raw_record_id", rawIDs).
		WhereNot("subject_id", subject.ID).
		WhereNull("deleted_at").
		Where("status", 1).
		Scan(&links); err != nil {
		return nil, err
	}
	subjectIDs := make([]string, 0, len(links))
	for _, link := range links {
		subjectIDs = append(subjectIDs, link.SubjectId)
	}
	if len(subjectIDs) == 0 {
		return nil, nil
	}
	var rows []entity.DataSubject
	if err = dao.DataSubject.Ctx(ctx).
		WhereIn("id", subjectIDs).
		Where("status", 1).
		WhereNull("deleted_at").
		Scan(&rows); err != nil {
		return nil, err
	}
	layers := make([]datasystem.SubjectGeometryLayer, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, row := range rows {
		if seen[row.Id] {
			continue
		}
		seen[row.Id] = true
		other, err := decodeSubject(row)
		if err != nil {
			continue
		}
		// 只留更粗一层:小区上面是网格,责任网格上面是片区网格。
		if geometryLayerRank(other.SubjectType) <= geometryLayerRank(subject.SubjectType) {
			continue
		}
		face, ok := subjectGeometryFace(other.Attrs)
		if !ok || len(face.Polygons) == 0 {
			continue
		}
		// 关联只是候选:真正决定「上层」的是面与本档案几何的包含关系。
		faceGeometry, _ := subjectBoundaryGeometry(other.Attrs)
		if !subjectGeometryCovers(faceGeometry, subject) {
			continue
		}
		layers = append(layers, datasystem.SubjectGeometryLayer{
			SubjectID:   other.ID,
			SubjectType: other.SubjectType,
			Name:        other.SubjectName,
			Face:        face,
		})
	}
	sortGeometryLayers(layers)
	if len(layers) > geometryFaceTypeLimit {
		layers = layers[:geometryFaceTypeLimit]
	}
	return layers, nil
}

// subjectGeometryCovers 判断一个面是否盖住本档案。
//
// 档案有点就按点位判:同步时的空间关联也是按点位算的(面的中心点落在面里),
// 用整面去套会漏掉很多真实关系(小区很少整个都在某个责任网格里)。
// 只有没有点位时才退回按面判(面套面)。
func subjectGeometryCovers(faceGeometry *spatialGeometry, target Subject) bool {
	if faceGeometry == nil {
		return false
	}
	if point, ok := subjectGeometryPoint(target.Attrs); ok {
		return geometryCoversPoint(faceGeometry, spatialPoint{X: point.Lng, Y: point.Lat})
	}
	targetGeometry, ok := subjectBoundaryGeometry(target.Attrs)
	if !ok || len(targetGeometry.Polygons) == 0 {
		return false
	}
	return geometryCoversPolygon(faceGeometry, targetGeometry.Polygons[0])
}

// subjectOwnRawRecords 找出属于这份档案自己的原始记录。
//
// data_subject_link 里既有「原始记录关联」型映射(本档案自己的那一行),
// 也有「空间关联」型映射(命中面档案的那一行)。前者按业务键相等匹配,
// 后者按面包含匹配:只有按业务键定位到的才是本档案自己的记录。
func subjectOwnRawRecords(ctx context.Context, subject Subject) ([]string, error) {
	mappingIDs, err := subjectIdentityMappings(ctx, subject.SubjectType)
	if err != nil || len(mappingIDs) == 0 {
		return nil, err
	}
	values, err := dao.DataSubjectLink.Ctx(ctx).
		Where("subject_id", subject.ID).
		WhereIn("mapping_id", mappingIDs).
		WhereNull("deleted_at").
		Where("status", 1).
		Fields("raw_record_id").
		Array()
	if err != nil {
		return nil, err
	}
	rawIDs := make([]string, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		rawID := strings.TrimSpace(value.String())
		if rawID == "" || seen[rawID] {
			continue
		}
		seen[rawID] = true
		rawIDs = append(rawIDs, rawID)
	}
	return rawIDs, nil
}

// subjectIdentityMappings 找出「按业务键定位档案」的关联映射 id:
// 只有这类映射挂上的原始记录才算档案自己的;按面包含匹配的空间关联不算。
func subjectIdentityMappings(ctx context.Context, subjectType string) ([]string, error) {
	var rows []entity.DataMapping
	if err := dao.DataMapping.Ctx(ctx).
		Where("target_subject_type", subjectType).
		Fields("id, mapping_json").
		Scan(&rows); err != nil {
		return nil, err
	}
	mappingIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		var config MappingConfig
		if err := json.Unmarshal([]byte(row.MappingJson), &config); err != nil {
			continue
		}
		if subjectMappingIsIdentity(config) {
			mappingIDs = append(mappingIDs, row.Id)
		}
	}
	return mappingIDs, nil
}

// subjectMappingIsIdentity 判断一个映射是不是按业务键相等来定位档案。
func subjectMappingIsIdentity(config MappingConfig) bool {
	for _, strategy := range config.MatchStrategies {
		for target := range strategy.Match {
			if target == "boundary" {
				continue
			}
			if isSpatialMatchMode(matchModeOf(strategy, target)) {
				continue
			}
			return true
		}
	}
	return false
}

// geometryLayerRank 是上下面层的粗细次序:点状档案最细,片区网格最粗。
// 一份档案只叠比自己粗的面,免得把内层小区画成责任网格的上层。
func geometryLayerRank(subjectType string) int {
	switch subjectType {
	case "community":
		return 1
	case "grid_owner":
		return 2
	case "grid_area":
		return 3
	}
	return 0
}

func isGeometryFaceType(subjectType string) bool {
	return geometryLayerRank(subjectType) > 0
}

// sortGeometryLayers 按面从小到大排:小面后画,压在大面上面,层次才看得出来。
func sortGeometryLayers(layers []datasystem.SubjectGeometryLayer) {
	area := func(layer datasystem.SubjectGeometryLayer) float64 {
		total := 0.0
		for _, polygon := range layer.Face.Polygons {
			if len(polygon.Outer) == 0 {
				continue
			}
			minX, minY := polygon.Outer[0][0], polygon.Outer[0][1]
			maxX, maxY := minX, minY
			for _, point := range polygon.Outer[1:] {
				minX = min(minX, point[0])
				maxX = max(maxX, point[0])
				minY = min(minY, point[1])
				maxY = max(maxY, point[1])
			}
			total += (maxX - minX) * (maxY - minY)
		}
		return total
	}
	sort.SliceStable(layers, func(i, j int) bool { return area(layers[i]) < area(layers[j]) })
}

// subjectGeometryNumber 按候选键顺序取一个数值型字段值。
func subjectGeometryNumber(attrs map[string]Attribute, keys ...string) (float64, bool) {
	for _, key := range keys {
		attr, exists := attrs[key]
		if !exists {
			continue
		}
		text, ok := subjectGeometryText(attr.Value)
		if !ok {
			continue
		}
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			continue
		}
		return number, true
	}
	return 0, false
}

// subjectGeometryText 把属性值取成文本:档案里的值都是 JSON 字符串。
func subjectGeometryText(value json.RawMessage) (string, bool) {
	trimmed := strings.TrimSpace(string(value))
	if trimmed == "" || trimmed == "null" {
		return "", false
	}
	var text string
	if err := json.Unmarshal(value, &text); err == nil {
		return strings.TrimSpace(text), text != ""
	}
	return trimmed, true
}
