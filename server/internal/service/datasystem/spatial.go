package datasystem

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// 匹配方式:方向以数据源字段为左、主体字段为右。
// contains = 数据源包含主体;within = 数据源被主体包含(例如案件坐标点落入小区 GeoJSON 面)。
const (
	matchModeValue    = "value"
	matchModeContains = "contains"
	matchModeWithin   = "within"
)

func matchModeOf(strategy MatchStrategy, target string) string {
	mode := strings.TrimSpace(strategy.Modes[target])
	if mode == "" {
		return matchModeValue
	}
	return mode
}

func isSpatialMatchMode(mode string) bool {
	return mode == matchModeContains || mode == matchModeWithin
}

const spatialEpsilon = 1e-9

type spatialPoint struct {
	X float64
	Y float64
}

type spatialRing []spatialPoint

type spatialBBox struct {
	MinX float64
	MinY float64
	MaxX float64
	MaxY float64
	Set  bool
}

type spatialPolygon struct {
	Outer spatialRing
	Holes []spatialRing
	BBox  spatialBBox
}

type spatialGeometry struct {
	Points   []spatialPoint
	Polygons []spatialPolygon
	BBox     spatialBBox
}

type spatialSubject struct {
	Subject  *Subject
	Geometry *spatialGeometry
}

var (
	spatialCacheMu    sync.Mutex
	spatialCache      = map[string]*spatialGeometry{}
	spatialCacheLimit = 12000
)

// parseSpatialGeometryCached 解析主体字段里的 GeoJSON;同一份 GeoJSON 在分批同步里
// 会被反复编译,按原文缓存解析结果,缓存有上限,避免无限增长。
func parseSpatialGeometryCached(raw json.RawMessage) (*spatialGeometry, error) {
	trimmed := bytes.TrimSpace(raw)
	if EmptyValue(trimmed) {
		return nil, errors.New("空间字段为空")
	}
	key := string(trimmed)
	spatialCacheMu.Lock()
	cached, ok := spatialCache[key]
	spatialCacheMu.Unlock()
	if ok {
		return cached, nil
	}
	geometry, err := parseSpatialGeometryValue(trimmed)
	if err != nil {
		return nil, err
	}
	spatialCacheMu.Lock()
	if len(spatialCache) >= spatialCacheLimit {
		spatialCache = map[string]*spatialGeometry{}
	}
	spatialCache[key] = geometry
	spatialCacheMu.Unlock()
	return geometry, nil
}

// parseSpatialGeometryValue 读取 GeoJSON 几何/Feature/FeatureCollection/GeometryCollection,
// 以及社区/网格库表里的 WKT 面文本(含省略 MULTIPOLYGON 关键字的裸括号坐标)。
// 属性值可能是已解码对象,也可能是文本字段里的 JSON 字符串或 WKT 文本。
func parseSpatialGeometryValue(raw json.RawMessage) (*spatialGeometry, error) {
	trimmed := bytes.TrimSpace(raw)
	if EmptyValue(trimmed) {
		return nil, errors.New("GeoJSON 为空")
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		// 直接传入 WKT 原始文本时也尝试按 WKT 解析。
		if geometry, wktErr := parseWKTLiteral(string(trimmed)); wktErr == nil {
			return geometry, nil
		}
		return nil, fmt.Errorf("GeoJSON 不是有效 JSON")
	}
	if text, ok := value.(string); ok {
		text = strings.TrimSpace(text)
		if text == "" {
			return nil, errors.New("GeoJSON 为空")
		}
		if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
			if err := json.Unmarshal([]byte(text), &value); err != nil {
				return nil, fmt.Errorf("GeoJSON 不是有效 JSON")
			}
		} else {
			return parseWKTLiteral(text)
		}
	}
	return parseGeoJSONObject(value)
}

// parseSpatialSourceGeometry 解析数据源里的坐标字段:
// 支持单个字段里的 "x,y"、[x,y]、{"x":..,"y":..}、GeoJSON 文本/对象;
// 也支持分别提供 X/Y 两个字段(见 parseSpatialPointPair)。
func parseSpatialSourceGeometry(raw json.RawMessage) (*spatialGeometry, error) {
	trimmed := bytes.TrimSpace(raw)
	if EmptyValue(trimmed) {
		return nil, errors.New("坐标字段为空")
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return nil, fmt.Errorf("坐标不是有效值")
	}
	switch item := value.(type) {
	case string:
		text := strings.TrimSpace(item)
		if text == "" {
			return nil, errors.New("坐标字段为空")
		}
		if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
			var nested any
			if err := json.Unmarshal([]byte(text), &nested); err == nil {
				return parseSpatialSourceValue(nested)
			}
		}
		if isWKTPolygonText(text) {
			return parseWKTLiteral(text)
		}
		if point, err := parseCoordinateText(text); err == nil {
			return pointGeometry(point), nil
		}
		return nil, fmt.Errorf("坐标格式无法识别")
	case map[string]any, []any:
		return parseSpatialSourceValue(item)
	default:
		return nil, fmt.Errorf("坐标格式无法识别")
	}
}

func parseSpatialSourceValue(value any) (*spatialGeometry, error) {
	switch item := value.(type) {
	case map[string]any:
		if _, ok := item["type"]; ok {
			geometry, err := parseGeoJSONObject(item)
			if err != nil {
				return nil, err
			}
			return geometry, nil
		}
		point, ok := spatialPointFromMap(item)
		if !ok {
			return nil, fmt.Errorf("坐标对象缺少 x/y")
		}
		return pointGeometry(point), nil
	case []any:
		if len(item) == 2 {
			x, xOK := spatialNumber(item[0])
			y, yOK := spatialNumber(item[1])
			if xOK && yOK {
				return pointGeometry(spatialPoint{X: x, Y: y}), nil
			}
		}
		return nil, fmt.Errorf("坐标数组应为 [x,y]")
	default:
		return nil, fmt.Errorf("坐标格式无法识别")
	}
}

// isWKTPolygonText 判断是否是以 WKT 面关键字开头的文本。
func isWKTPolygonText(text string) bool {
	upper := strings.ToUpper(strings.TrimSpace(text))
	return strings.HasPrefix(upper, "MULTIPOLYGON") || strings.HasPrefix(upper, "POLYGON")
}

// parseWKTLiteral 解析 WKT 面:
//   - 标准 WKT: MULTIPOLYGON (((x y, ...))), POLYGON ((x y, ...))
//   - geo 库里的裸坐标: (((x y, ...))) —— 省略了 MULTIPOLYGON 关键字的嵌套坐标
func parseWKTLiteral(text string) (*spatialGeometry, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, errors.New("WKT 为空")
	}
	upper := strings.ToUpper(trimmed)
	kind := ""
	rest := trimmed
	for _, candidate := range []string{"MULTIPOLYGON", "POLYGON"} {
		if !strings.HasPrefix(upper, candidate) {
			continue
		}
		after := strings.TrimSpace(trimmed[len(candidate):])
		if after == "" {
			continue
		}
		first := after[0]
		if first == '(' || first == 'Z' || first == 'z' || first == 'M' || first == 'm' {
			kind = candidate
			rest = after
			break
		}
	}
	rest = strings.TrimSpace(rest)
	if len(rest) > 0 && (rest[0] == 'Z' || rest[0] == 'z' || rest[0] == 'M' || rest[0] == 'm') {
		if index := strings.IndexByte(rest, '('); index > 0 {
			rest = strings.TrimSpace(rest[index:])
		}
	}
	if rest == "" || rest[0] != '(' {
		return nil, errors.New("WKT 坐标结构无效")
	}
	parser := &wktParser{text: rest}
	root, err := parser.parseGroup()
	if err != nil {
		return nil, err
	}
	parser.skipSpace()
	if parser.pos != len(parser.text) {
		return nil, errors.New("WKT 包含多余内容")
	}
	if kind == "" {
		switch nestedArrayDepth(root) {
		case 4:
			kind = "MULTIPOLYGON"
		case 3:
			kind = "POLYGON"
		default:
			return nil, errors.New("不支持的 WKT 几何")
		}
	}
	geometryType := "Polygon"
	if kind == "MULTIPOLYGON" {
		geometryType = "MultiPolygon"
	}
	return parseGeoJSONObject(map[string]any{"type": geometryType, "coordinates": root})
}

type wktParser struct {
	text string
	pos  int
}

func (p *wktParser) skipSpace() {
	for p.pos < len(p.text) {
		switch p.text[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func (p *wktParser) parseGroup() (any, error) {
	p.skipSpace()
	if p.pos >= len(p.text) || p.text[p.pos] != '(' {
		return nil, errors.New("WKT 缺少左括号")
	}
	p.pos++
	items := make([]any, 0)
	for {
		p.skipSpace()
		if p.pos >= len(p.text) {
			return nil, errors.New("WKT 缺少右括号")
		}
		if p.text[p.pos] == ')' {
			p.pos++
			return items, nil
		}
		var item any
		var err error
		if p.text[p.pos] == '(' {
			item, err = p.parseGroup()
		} else {
			item, err = p.parsePoint()
		}
		if err != nil {
			return nil, err
		}
		items = append(items, item)
		p.skipSpace()
		if p.pos >= len(p.text) {
			return nil, errors.New("WKT 缺少右括号")
		}
		switch p.text[p.pos] {
		case ',':
			p.pos++
		case ')':
			p.pos++
			return items, nil
		default:
			return nil, errors.New("WKT 坐标分隔符无效")
		}
	}
}

func (p *wktParser) parsePoint() ([]any, error) {
	numbers := make([]float64, 0, 2)
	for {
		p.skipSpace()
		if p.pos >= len(p.text) {
			break
		}
		switch p.text[p.pos] {
		case ',', ')', '(':
			goto done
		}
		start := p.pos
		for p.pos < len(p.text) {
			c := p.text[p.pos]
			if (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.' || c == 'e' || c == 'E' {
				p.pos++
				continue
			}
			break
		}
		if p.pos == start {
			return nil, errors.New("WKT 坐标不是数字")
		}
		number, err := strconv.ParseFloat(p.text[start:p.pos], 64)
		if err != nil || !isFiniteNumber(number) {
			return nil, errors.New("WKT 坐标不是数字")
		}
		numbers = append(numbers, number)
	}
done:
	if len(numbers) < 2 {
		return nil, errors.New("WKT 坐标点无效")
	}
	return []any{numbers[0], numbers[1]}, nil
}

func nestedArrayDepth(value any) int {
	items, ok := value.([]any)
	if !ok {
		return 0
	}
	maxChild := 0
	for _, item := range items {
		if depth := nestedArrayDepth(item); depth > maxChild {
			maxChild = depth
		}
	}
	return maxChild + 1
}

// parseSpatialPointPair 解析两个独立坐标字段 X/Y;字段值可以是数字或数字文本。
func parseSpatialPointPair(xRaw, yRaw json.RawMessage) (*spatialGeometry, error) {
	x, err := spatialNumberFromRaw(xRaw)
	if err != nil {
		return nil, fmt.Errorf("X 坐标无效")
	}
	y, err := spatialNumberFromRaw(yRaw)
	if err != nil {
		return nil, fmt.Errorf("Y 坐标无效")
	}
	return pointGeometry(spatialPoint{X: x, Y: y}), nil
}

func spatialNumberFromRaw(raw json.RawMessage) (float64, error) {
	trimmed := bytes.TrimSpace(raw)
	if EmptyValue(trimmed) {
		return 0, errors.New("数值为空")
	}
	var value any
	if err := json.Unmarshal(trimmed, &value); err != nil {
		return 0, err
	}
	if number, ok := spatialNumber(value); ok {
		return number, nil
	}
	if text, ok := value.(string); ok {
		return parseCoordinateNumber(text)
	}
	return 0, errors.New("不是数字")
}

func spatialNumber(value any) (float64, bool) {
	switch item := value.(type) {
	case float64:
		return item, isFiniteNumber(item)
	case json.Number:
		number, err := item.Float64()
		if err != nil || !isFiniteNumber(number) {
			return 0, false
		}
		return number, true
	case int:
		return float64(item), true
	case string:
		number, err := parseCoordinateNumber(item)
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}

func parseCoordinateNumber(text string) (float64, error) {
	number, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !isFiniteNumber(number) {
		return 0, errors.New("不是有效数值")
	}
	return number, nil
}

func parseCoordinateText(text string) (spatialPoint, error) {
	cleaned := strings.TrimSpace(text)
	upper := strings.ToUpper(cleaned)
	if strings.HasPrefix(upper, "POINT") {
		cleaned = strings.TrimSpace(cleaned[len("POINT"):])
		cleaned = strings.TrimSuffix(strings.TrimPrefix(cleaned, "("), ")")
	}
	fields := strings.FieldsFunc(cleaned, func(r rune) bool {
		switch r {
		case ',', '，', ';', '；', ' ', '\t', '\n', '\r':
			return true
		}
		return false
	})
	if len(fields) != 2 {
		return spatialPoint{}, errors.New("坐标应为两个数字")
	}
	x, err := parseCoordinateNumber(fields[0])
	if err != nil {
		return spatialPoint{}, err
	}
	y, err := parseCoordinateNumber(fields[1])
	if err != nil {
		return spatialPoint{}, err
	}
	return spatialPoint{X: x, Y: y}, nil
}

func spatialPointFromMap(item map[string]any) (spatialPoint, bool) {
	xValue, xOK := spatialMapValue(item, "x", "lng", "lon", "longitude", "经度")
	yValue, yOK := spatialMapValue(item, "y", "lat", "latitude", "纬度")
	if !xOK || !yOK {
		return spatialPoint{}, false
	}
	x, xNumber := spatialNumber(xValue)
	y, yNumber := spatialNumber(yValue)
	if !xNumber || !yNumber {
		return spatialPoint{}, false
	}
	return spatialPoint{X: x, Y: y}, true
}

func spatialMapValue(item map[string]any, keys ...string) (any, bool) {
	for _, key := range keys {
		if value, ok := item[key]; ok {
			return value, true
		}
	}
	return nil, false
}

func pointGeometry(point spatialPoint) *spatialGeometry {
	return &spatialGeometry{Points: []spatialPoint{point}, BBox: bboxOfPoints([]spatialPoint{point})}
}

func parseGeoJSONObject(value any) (*spatialGeometry, error) {
	if value == nil {
		return nil, errors.New("GeoJSON 为空")
	}
	result := &spatialGeometry{}
	switch item := value.(type) {
	case map[string]any:
		typeName, _ := item["type"].(string)
		switch strings.ToLower(strings.TrimSpace(typeName)) {
		case "feature":
			geometry, _ := item["geometry"]
			return parseGeoJSONObject(geometry)
		case "featurecollection":
			features, ok := item["features"].([]any)
			if !ok {
				return nil, errors.New("FeatureCollection 缺少 features")
			}
			for _, feature := range features {
				parsed, err := parseGeoJSONObject(feature)
				if err != nil {
					continue
				}
				mergeSpatialGeometry(result, parsed)
			}
		case "geometrycollection":
			geometries, ok := item["geometries"].([]any)
			if !ok {
				return nil, errors.New("GeometryCollection 缺少 geometries")
			}
			for _, geometry := range geometries {
				parsed, err := parseGeoJSONObject(geometry)
				if err != nil {
					continue
				}
				mergeSpatialGeometry(result, parsed)
			}
		case "point":
			point, err := parseGeoJSONPoint(item["coordinates"])
			if err != nil {
				return nil, err
			}
			result.Points = append(result.Points, point)
		case "multipoint":
			points, err := parseGeoJSONPoints(item["coordinates"])
			if err != nil {
				return nil, err
			}
			result.Points = append(result.Points, points...)
		case "polygon":
			polygon, err := parseGeoJSONPolygon(item["coordinates"])
			if err != nil {
				return nil, err
			}
			result.Polygons = append(result.Polygons, polygon)
		case "multipolygon":
			polygons, err := parseGeoJSONMultiPolygon(item["coordinates"])
			if err != nil {
				return nil, err
			}
			result.Polygons = append(result.Polygons, polygons...)
		default:
			if typeName == "" {
				return nil, errors.New("GeoJSON 缺少 type")
			}
			return nil, fmt.Errorf("不支持的 GeoJSON 类型「%s」", typeName)
		}
	case []any:
		// 裸坐标只接受点,面必须带 GeoJSON type。
		point, err := parseGeoJSONPoint(item)
		if err != nil {
			return nil, err
		}
		result.Points = append(result.Points, point)
	default:
		return nil, errors.New("GeoJSON 结构无效")
	}
	finalizeSpatialGeometry(result)
	if len(result.Points) == 0 && len(result.Polygons) == 0 {
		return nil, errors.New("GeoJSON 没有可用几何")
	}
	return result, nil
}

func mergeSpatialGeometry(target, source *spatialGeometry) {
	target.Points = append(target.Points, source.Points...)
	target.Polygons = append(target.Polygons, source.Polygons...)
}

func parseGeoJSONPoint(value any) (spatialPoint, error) {
	array, ok := value.([]any)
	if !ok || len(array) < 2 {
		return spatialPoint{}, errors.New("GeoJSON 点坐标无效")
	}
	x, xOK := spatialNumber(array[0])
	y, yOK := spatialNumber(array[1])
	if !xOK || !yOK {
		return spatialPoint{}, errors.New("GeoJSON 点坐标不是数字")
	}
	return spatialPoint{X: x, Y: y}, nil
}

func parseGeoJSONPoints(value any) ([]spatialPoint, error) {
	array, ok := value.([]any)
	if !ok {
		return nil, errors.New("GeoJSON 多点坐标无效")
	}
	points := make([]spatialPoint, 0, len(array))
	for _, item := range array {
		point, err := parseGeoJSONPoint(item)
		if err != nil {
			return nil, err
		}
		points = append(points, point)
	}
	return points, nil
}

func parseGeoJSONPolygon(value any) (spatialPolygon, error) {
	rings, ok := value.([]any)
	if !ok || len(rings) == 0 {
		return spatialPolygon{}, errors.New("GeoJSON 面缺少坐标")
	}
	result := spatialPolygon{}
	for index, item := range rings {
		ring, err := parseGeoJSONRing(item)
		if err != nil {
			return spatialPolygon{}, err
		}
		if index == 0 {
			result.Outer = ring
		} else {
			result.Holes = append(result.Holes, ring)
		}
	}
	result.BBox = bboxOfPoints(result.Outer)
	return result, nil
}

func parseGeoJSONMultiPolygon(value any) ([]spatialPolygon, error) {
	polygons, ok := value.([]any)
	if !ok || len(polygons) == 0 {
		return nil, errors.New("GeoJSON 多面缺少坐标")
	}
	results := make([]spatialPolygon, 0, len(polygons))
	for _, item := range polygons {
		polygon, err := parseGeoJSONPolygon(item)
		if err != nil {
			return nil, err
		}
		results = append(results, polygon)
	}
	return results, nil
}

func parseGeoJSONRing(value any) (spatialRing, error) {
	array, ok := value.([]any)
	if !ok || len(array) < 3 {
		return nil, errors.New("GeoJSON 环至少需要三个点")
	}
	ring := make(spatialRing, 0, len(array))
	for _, item := range array {
		point, err := parseGeoJSONPoint(item)
		if err != nil {
			return nil, err
		}
		if len(ring) > 0 && pointsEqual(ring[len(ring)-1], point) {
			continue
		}
		ring = append(ring, point)
	}
	if len(ring) < 3 {
		return nil, errors.New("GeoJSON 环有效点不足")
	}
	if !pointsEqual(ring[0], ring[len(ring)-1]) {
		ring = append(ring, ring[0])
	}
	return ring, nil
}

func finalizeSpatialGeometry(geometry *spatialGeometry) {
	geometry.BBox = spatialBBox{}
	for _, point := range geometry.Points {
		geometry.BBox.include(point)
	}
	for _, polygon := range geometry.Polygons {
		for _, point := range polygon.Outer {
			geometry.BBox.include(point)
		}
	}
}

func bboxOfPoints(points []spatialPoint) spatialBBox {
	box := spatialBBox{}
	for _, point := range points {
		box.include(point)
	}
	return box
}

func (box *spatialBBox) include(point spatialPoint) {
	if !box.Set {
		box.MinX, box.MaxX = point.X, point.X
		box.MinY, box.MaxY = point.Y, point.Y
		box.Set = true
		return
	}
	box.MinX = min(box.MinX, point.X)
	box.MaxX = max(box.MaxX, point.X)
	box.MinY = min(box.MinY, point.Y)
	box.MaxY = max(box.MaxY, point.Y)
}

func (box spatialBBox) contains(point spatialPoint) bool {
	return box.Set &&
		point.X >= box.MinX-spatialEpsilon && point.X <= box.MaxX+spatialEpsilon &&
		point.Y >= box.MinY-spatialEpsilon && point.Y <= box.MaxY+spatialEpsilon
}

func (box spatialBBox) containsBox(other spatialBBox) bool {
	return !other.Set || (box.Set && box.contains(spatialPoint{X: other.MinX, Y: other.MinY}) &&
		box.contains(spatialPoint{X: other.MaxX, Y: other.MaxY}))
}

func geometryContains(outer, inner *spatialGeometry) bool {
	if outer == nil || inner == nil {
		return false
	}
	if len(outer.Points) == 0 && len(outer.Polygons) == 0 {
		return false
	}
	for _, point := range inner.Points {
		if !geometryCoversPoint(outer, point) {
			return false
		}
	}
	for _, polygon := range inner.Polygons {
		if !geometryCoversPolygon(outer, polygon) {
			return false
		}
	}
	return true
}

func geometryCoversPoint(geometry *spatialGeometry, point spatialPoint) bool {
	if geometry == nil || !geometry.BBox.contains(point) {
		return false
	}
	for _, candidate := range geometry.Points {
		if pointsEqual(candidate, point) {
			return true
		}
	}
	for _, polygon := range geometry.Polygons {
		if !polygon.BBox.contains(point) {
			continue
		}
		if pointInPolygon(point, polygon) {
			return true
		}
	}
	return false
}

func geometryCoversPolygon(geometry *spatialGeometry, polygon spatialPolygon) bool {
	if geometry == nil || len(geometry.Polygons) == 0 || !geometry.BBox.containsBox(polygon.BBox) {
		return false
	}
	for _, candidate := range geometry.Polygons {
		if polygonCoversPolygon(candidate, polygon) {
			return true
		}
	}
	return false
}

func polygonCoversPolygon(outer, inner spatialPolygon) bool {
	if !outer.BBox.containsBox(inner.BBox) {
		return false
	}
	rings := append([]spatialRing{inner.Outer}, inner.Holes...)
	for _, ring := range rings {
		for _, point := range ring {
			if !pointInPolygon(point, outer) {
				return false
			}
		}
	}
	outerEdges := polygonEdges(outer)
	innerEdges := polygonEdges(inner)
	for _, left := range innerEdges {
		for _, right := range outerEdges {
			if segmentsProperlyIntersect(left[0], left[1], right[0], right[1]) {
				return false
			}
		}
	}
	// 内面覆盖了外环的洞 = 超出外环允许范围。
	for _, hole := range outer.Holes {
		for _, point := range hole {
			if pointInPolygonResult(point, inner) == 1 {
				return false
			}
		}
	}
	return true
}

type spatialSegment [2]spatialPoint

func polygonEdges(polygon spatialPolygon) []spatialSegment {
	edges := make([]spatialSegment, 0, 8)
	for _, ring := range append([]spatialRing{polygon.Outer}, polygon.Holes...) {
		for index := 0; index+1 < len(ring); index++ {
			edges = append(edges, spatialSegment{ring[index], ring[index+1]})
		}
	}
	return edges
}

func pointInPolygon(point spatialPoint, polygon spatialPolygon) bool {
	return pointInPolygonResult(point, polygon) >= 0
}

// pointInPolygonResult: 1 在面内,0 在边界上,-1 在面外;洞内算面外。
func pointInPolygonResult(point spatialPoint, polygon spatialPolygon) int {
	outer := pointInRing(point, polygon.Outer)
	if outer < 0 {
		return -1
	}
	if outer == 0 {
		return 0
	}
	for _, hole := range polygon.Holes {
		result := pointInRing(point, hole)
		if result > 0 {
			return -1
		}
		if result == 0 {
			return 0
		}
	}
	return 1
}

func pointInRing(point spatialPoint, ring spatialRing) int {
	if len(ring) < 3 {
		return -1
	}
	inside := false
	for index := 0; index+1 < len(ring); index++ {
		start, end := ring[index], ring[index+1]
		if pointOnSegment(point, start, end) {
			return 0
		}
		if (start.Y > point.Y) != (end.Y > point.Y) {
			xAtY := (end.X-start.X)*(point.Y-start.Y)/(end.Y-start.Y) + start.X
			if point.X < xAtY {
				inside = !inside
			}
		}
	}
	if inside {
		return 1
	}
	return -1
}

func ringBBox(ring spatialRing) spatialBBox {
	return bboxOfPoints(ring)
}
func pointOnSegment(point, start, end spatialPoint) bool {
	dx, dy := end.X-start.X, end.Y-start.Y
	length := math.Hypot(dx, dy)
	if length <= spatialEpsilon {
		return pointsEqual(point, start)
	}
	cross := math.Abs((point.X-start.X)*dy - (point.Y-start.Y)*dx)
	if cross > spatialEpsilon*math.Max(1, length) {
		return false
	}
	dot := (point.X-start.X)*dx + (point.Y-start.Y)*dy
	return dot >= -spatialEpsilon && dot <= length*length+spatialEpsilon
}

func segmentsProperlyIntersect(a, b, c, d spatialPoint) bool {
	o1 := crossProduct(a, b, c)
	o2 := crossProduct(a, b, d)
	o3 := crossProduct(c, d, a)
	o4 := crossProduct(c, d, b)
	return oppositeSigns(o1, o2) && oppositeSigns(o3, o4)
}

func crossProduct(a, b, c spatialPoint) float64 {
	return (b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)
}

func oppositeSigns(left, right float64) bool {
	return (left > spatialEpsilon && right < -spatialEpsilon) ||
		(left < -spatialEpsilon && right > spatialEpsilon)
}

func pointsEqual(left, right spatialPoint) bool {
	return absFloat(left.X-right.X) <= spatialEpsilon && absFloat(left.Y-right.Y) <= spatialEpsilon
}

func absFloat(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func isFiniteNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func spatialRelationMatch(mode string, source, subject *spatialGeometry) bool {
	switch mode {
	case matchModeContains:
		return geometryContains(source, subject)
	case matchModeWithin:
		return geometryContains(subject, source)
	default:
		return false
	}
}

func bboxIntersects(left, right spatialBBox) bool {
	if !left.Set || !right.Set {
		return false
	}
	return left.MinX <= right.MaxX+spatialEpsilon && left.MaxX >= right.MinX-spatialEpsilon &&
		left.MinY <= right.MaxY+spatialEpsilon && left.MaxY >= right.MinY-spatialEpsilon
}

// spatialGridIndex 是按包围盒格子分桶的空间索引:6600+ 网格面逐点匹配时只查命中格子的候选。
type spatialGridIndex struct {
	MinX, MinY, MaxX, MaxY float64
	CellW, CellH           float64
	Cols, Rows             int
	Cells                  [][]int
}

const (
	spatialGridCols = 64
	spatialGridRows = 64
)

func buildSpatialGridIndex(subjects []spatialSubject) *spatialGridIndex {
	if len(subjects) == 0 {
		return nil
	}
	box := spatialBBox{}
	for _, item := range subjects {
		if item.Geometry == nil || !item.Geometry.BBox.Set {
			continue
		}
		box.include(spatialPoint{X: item.Geometry.BBox.MinX, Y: item.Geometry.BBox.MinY})
		box.include(spatialPoint{X: item.Geometry.BBox.MaxX, Y: item.Geometry.BBox.MaxY})
	}
	if !box.Set {
		return nil
	}
	width := box.MaxX - box.MinX
	height := box.MaxY - box.MinY
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}
	grid := &spatialGridIndex{
		MinX: box.MinX, MinY: box.MinY, MaxX: box.MaxX, MaxY: box.MaxY,
		CellW: width / spatialGridCols, CellH: height / spatialGridRows,
		Cols: spatialGridCols, Rows: spatialGridRows,
		Cells: make([][]int, spatialGridCols*spatialGridRows),
	}
	for index, item := range subjects {
		if item.Geometry == nil || !item.Geometry.BBox.Set {
			continue
		}
		c0, c1, r0, r1 := grid.cellRange(item.Geometry.BBox)
		for row := r0; row <= r1; row++ {
			for col := c0; col <= c1; col++ {
				cell := row*grid.Cols + col
				grid.Cells[cell] = append(grid.Cells[cell], index)
			}
		}
	}
	return grid
}

func (g *spatialGridIndex) clampCell(value, count int) int {
	if value < 0 {
		return 0
	}
	if value >= count {
		return count - 1
	}
	return value
}

func (g *spatialGridIndex) cellRange(box spatialBBox) (c0, c1, r0, r1 int) {
	c0 = g.clampCell(int(math.Floor((box.MinX-g.MinX)/g.CellW)), g.Cols)
	c1 = g.clampCell(int(math.Floor((box.MaxX-g.MinX)/g.CellW)), g.Cols)
	r0 = g.clampCell(int(math.Floor((box.MinY-g.MinY)/g.CellH)), g.Rows)
	r1 = g.clampCell(int(math.Floor((box.MaxY-g.MinY)/g.CellH)), g.Rows)
	return c0, c1, r0, r1
}

// forEachCandidate 遍历可能与查询包围盒相交的格子;同一个主体面跨多个格子时去重。
func (g *spatialGridIndex) forEachCandidate(box spatialBBox, visit func(index int) bool) {
	if g == nil || !box.Set {
		return
	}
	if box.MaxX < g.MinX || box.MinX > g.MaxX || box.MaxY < g.MinY || box.MinY > g.MaxY {
		return
	}
	c0, c1, r0, r1 := g.cellRange(box)
	if c0 == c1 && r0 == r1 {
		for _, index := range g.Cells[r0*g.Cols+c0] {
			if !visit(index) {
				return
			}
		}
		return
	}
	seen := make(map[int]struct{}, 16)
	for row := r0; row <= r1; row++ {
		for col := c0; col <= c1; col++ {
			for _, index := range g.Cells[row*g.Cols+col] {
				if _, ok := seen[index]; ok {
					continue
				}
				seen[index] = struct{}{}
				if !visit(index) {
					return
				}
			}
		}
	}
}
