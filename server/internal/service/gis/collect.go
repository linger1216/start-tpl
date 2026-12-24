package gis

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/service/para"
)

const (
	defaultSearchURL = "https://mhcgmh.shmh.gov.cn/onemap-services/trans/bp/bs/search"
	defaultRegion    = "310112"
	defaultMapKey    = "a05e090041eb4bff8f3fb672e02e945b"
)

var (
	onemapRingRe = regexp.MustCompile(`\(([^()]+)\)`)
)

type onemapShape struct {
	EntityType string `json:"entity_type"`
	Extinfo84  string `json:"extinfo_84"`
}

type onemapItem struct {
	Uid        string  `json:"uid"`
	Name       string  `json:"name"`
	Alias      string  `json:"alias"`
	Address    string  `json:"address"`
	StdAddress string  `json:"std_address"`
	TypeName   string  `json:"type_name"`
	Exttype    string  `json:"exttype"`
	PointX     float64 `json:"point_x"`
	PointY     float64 `json:"point_y"`
	Location   struct {
		Lng float64 `json:"lng"`
		Lat float64 `json:"lat"`
	} `json:"location"`
	ShData  []onemapShape  `json:"sh_data"`
	ExtData map[string]any `json:"ext_data"`
}

type onemapPage struct {
	Status int               `json:"status"`
	Total  int               `json:"total"`
	Result []json.RawMessage `json:"result"`
}

func onemapConfig(ctx context.Context) (endpoint, region, mapKey string) {
	endpoint = strings.TrimSpace(mustPara(ctx, "geocode.url"))
	if endpoint == "" {
		endpoint = defaultSearchURL
	}
	region = strings.TrimSpace(mustPara(ctx, "geocode.region"))
	if region == "" {
		region = defaultRegion
	}
	mapKey = strings.TrimSpace(mustPara(ctx, "geocode.map_key"))
	if mapKey == "" {
		mapKey = defaultMapKey
	}
	return endpoint, region, mapKey
}

func mustPara(ctx context.Context, key string) string {
	value, err := para.ByKey(ctx, key)
	if err != nil {
		return ""
	}
	return value
}

func buildURL(endpoint string, values url.Values) string {
	if strings.Contains(endpoint, "?") {
		return endpoint + "&" + values.Encode()
	}
	return endpoint + "?" + values.Encode()
}

func fetchOnemap(ctx context.Context, query string) ([]onemapItem, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("查询关键字不能为空")
	}
	endpoint, region, mapKey := onemapConfig(ctx)
	client := &http.Client{Timeout: 90 * time.Second}
	var items []onemapItem
	for page := 1; page <= 50; page++ {
		values := url.Values{}
		values.Set("query", query)
		values.Set("region", region)
		values.Set("page_num", fmt.Sprint(page))
		values.Set("page_size", "200")
		values.Set("infos", "0")
		values.Set("onemap-mapkey", mapKey)
		target := buildURL(endpoint, values)
		var body []byte
		var lastErr error
		for attempt := 0; attempt < 2; attempt++ {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
			if err != nil {
				return items, err
			}
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
			_ = resp.Body.Close()
			if readErr != nil {
				lastErr = readErr
				continue
			}
			if resp.StatusCode != http.StatusOK {
				lastErr = fmt.Errorf("一张图接口返回 %d", resp.StatusCode)
				continue
			}
			body = raw
			lastErr = nil
			break
		}
		if lastErr != nil {
			return items, fmt.Errorf("请求一张图接口失败:%w", lastErr)
		}
		var payload onemapPage
		if err := json.Unmarshal(body, &payload); err != nil {
			return items, fmt.Errorf("解析一张图响应失败:%w", err)
		}
		if payload.Status != 0 {
			return items, fmt.Errorf("一张图接口返回 status=%d", payload.Status)
		}
		for _, raw := range payload.Result {
			var item onemapItem
			if err := json.Unmarshal(raw, &item); err != nil {
				continue
			}
			items = append(items, item)
		}
		if len(payload.Result) == 0 || page*200 >= payload.Total {
			break
		}
	}
	return items, nil
}

func wktParts(wkt string) string {
	index := strings.Index(wkt, "(")
	if index < 0 {
		return ""
	}
	return strings.TrimSpace(wkt[index:])
}

func ringsOf(part string) [][][2]float64 {
	var out [][][2]float64
	for _, match := range onemapRingRe.FindAllStringSubmatch(part, -1) {
		var ring [][2]float64
		for _, pair := range strings.Split(match[1], ",") {
			fields := strings.Fields(pair)
			if len(fields) != 2 {
				continue
			}
			var x, y float64
			if _, err := fmt.Sscan(fields[0], &x); err != nil {
				continue
			}
			if _, err := fmt.Sscan(fields[1], &y); err != nil {
				continue
			}
			ring = append(ring, [2]float64{x, y})
		}
		if len(ring) >= 3 {
			out = append(out, ring)
		}
	}
	return out
}

func inRing(x, y float64, ring [][2]float64) bool {
	inside := false
	n := len(ring)
	for i := 0; i < n; i++ {
		x1, y1 := ring[i][0], ring[i][1]
		x2, y2 := ring[(i+1)%n][0], ring[(i+1)%n][1]
		if (y1 > y) != (y2 > y) {
			if x < x1+(y-y1)*(x2-x1)/(y2-y1) {
				inside = !inside
			}
		}
	}
	return inside
}

func centroidOf(ring [][2]float64) (float64, float64) {
	var sx, sy float64
	for _, point := range ring {
		sx += point[0]
		sy += point[1]
	}
	if len(ring) == 0 {
		return 0, 0
	}
	return sx / float64(len(ring)), sy / float64(len(ring))
}

func pickFace(parts []string, pts [][2]float64) []string {
	if len(parts) <= 1 || len(pts) == 0 {
		return parts
	}
	best, bestHit := "", 0
	for _, part := range parts {
		rings := ringsOf(part)
		hit := 0
		for _, point := range pts {
			for _, ring := range rings {
				if inRing(point[0], point[1], ring) {
					hit++
					break
				}
			}
		}
		if hit > bestHit {
			best, bestHit = part, hit
		}
	}
	if best == "" {
		return parts
	}
	return []string{best}
}

func topValue(counts map[string]int) string {
	best, bestCount := "", 0
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if counts[key] > bestCount {
			best, bestCount = key, counts[key]
		}
	}
	return best
}

func topValues(counts map[string]int, limit int) []string {
	type entry struct {
		key   string
		count int
	}
	list := make([]entry, 0, len(counts))
	for key, count := range counts {
		if key != "" {
			list = append(list, entry{key, count})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].key < list[j].key
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		out = append(out, item.key)
	}
	return out
}

func extText(item onemapItem, key string) string {
	if item.ExtData == nil {
		return ""
	}
	value, ok := item.ExtData[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func shapeParts(item onemapItem, entity string) []string {
	var out []string
	for _, shape := range item.ShData {
		if !strings.EqualFold(shape.EntityType, entity) {
			continue
		}
		if part := wktParts(shape.Extinfo84); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func appendUnique(seen map[string]bool, out []string, items ...string) []string {
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func geometryOf(parts []string) (string, *float64, *float64) {
	if len(parts) == 0 {
		return "", nil, nil
	}
	geometry := "MULTIPOLYGON (" + strings.Join(parts, ", ") + ")"
	var best [][2]float64
	for _, part := range parts {
		for _, ring := range ringsOf(part) {
			if len(ring) > len(best) {
				best = ring
			}
		}
	}
	if len(best) == 0 {
		return geometry, nil, nil
	}
	lng, lat := centroidOf(best)
	return geometry, &lng, &lat
}

// CollectCommunity 按名称重新请求一张图，更新小区面、中心点与基础属性。
func CollectCommunity(ctx context.Context, id int) (bool, string, error) {
	item, err := GetCommunity(ctx, id)
	if err != nil {
		return false, "", err
	}
	if item == nil {
		return false, "", fmt.Errorf("小区不存在: id=%d", id)
	}
	raws, err := fetchOnemap(ctx, item.Name)
	if err != nil {
		return false, "", err
	}
	if len(raws) == 0 && item.RegionXq != nil && strings.TrimSpace(*item.RegionXq) != "" && strings.TrimSpace(*item.RegionXq) != item.Name {
		raws, err = fetchOnemap(ctx, *item.RegionXq)
		if err != nil {
			return false, "", err
		}
	}
	if len(raws) == 0 {
		return false, fmt.Sprintf("一张图没有查到「%s」", item.Name), nil
	}

	filtered := raws
	targetXq := ""
	if item.RegionXq != nil {
		targetXq = strings.TrimSpace(*item.RegionXq)
	}
	if targetXq != "" {
		var matched []onemapItem
		for _, raw := range raws {
			if extText(raw, "region_xq") == targetXq {
				matched = append(matched, raw)
			}
		}
		if len(matched) > 0 {
			filtered = matched
		}
	}

	seenParts := map[string]bool{}
	var parts []string
	var pts [][2]float64
	addressCounts := map[string]int{}
	aliasCounts := map[string]int{}
	jdCounts := map[string]int{}
	jwCounts := map[string]int{}
	gcCounts := map[string]int{}
	gnCounts := map[string]int{}
	for _, raw := range filtered {
		parts = appendUnique(seenParts, parts, shapeParts(raw, "aoi")...)
		if !strings.EqualFold(raw.Exttype, "AOI") {
			if raw.Location.Lng != 0 || raw.Location.Lat != 0 {
				pts = append(pts, [2]float64{raw.Location.Lng, raw.Location.Lat})
			}
			if value := strings.TrimSpace(raw.StdAddress); value != "" {
				addressCounts[value]++
			} else if value := strings.TrimSpace(raw.Address); value != "" {
				addressCounts[value]++
			}
		}
		for _, alias := range strings.Split(raw.Alias, "|") {
			if value := strings.TrimSpace(alias); value != "" && value != item.Name {
				aliasCounts[value]++
			}
		}
		if value := extText(raw, "region_jd"); value != "" {
			jdCounts[value]++
		}
		if value := extText(raw, "region_jw"); value != "" {
			jwCounts[value]++
		}
		if value := extText(raw, "grid_code"); value != "" {
			gcCounts[value]++
		}
		if value := extText(raw, "grid_name"); value != "" {
			gnCounts[value]++
		}
	}
	parts = pickFace(parts, pts)
	if len(parts) == 0 {
		return false, fmt.Sprintf("抓到 %d 条，但没有可用的 AOI 面数据", len(raws)), nil
	}
	geometry, lng, lat := geometryOf(parts)
	input := CommunityInput{
		Geometry:  &geometry,
		CenterLng: lng,
		CenterLat: lat,
	}
	if addresses := topValues(addressCounts, 10); len(addresses) > 0 {
		input.Addresses = &addresses
	}
	if aliases := topValues(aliasCounts, 20); len(aliases) > 0 {
		input.Alias = &aliases
	}
	if jd := topValue(jdCounts); jd != "" {
		input.Jiedao = &jd
	}
	if jw := topValue(jwCounts); jw != "" {
		input.RegionJw = &jw
	}
	if gc := topValue(gcCounts); gc != "" {
		input.GridCode = &gc
	}
	if gn := topValue(gnCounts); gn != "" {
		input.GridName = &gn
	}
	if err := UpdateCommunity(ctx, id, input); err != nil {
		return false, "", err
	}
	return true, fmt.Sprintf("抓到 %d 条，已更新小区面数据", len(raws)), nil
}

// normalizeBuildingName 去掉空白并统一大小写，用来比对「小区名 + 楼栋号」。
func normalizeBuildingName(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), ""))
}

// matchBuildingRecords 只挑出属于这栋楼的记录：优先按 uid，其次按完整名称精确匹配。
// 一张图按「小区+楼栋号」搜索会返回整个小区甚至周边 200 多条记录，不能把它们的 bld 面都拼进来。
func matchBuildingRecords(raws []onemapItem, uid, communityName, buildingNo string) []onemapItem {
	targetName := normalizeBuildingName(communityName + buildingNo)
	var matched []onemapItem
	for _, raw := range raws {
		if uid != "" && raw.Uid == uid {
			matched = append(matched, raw)
			continue
		}
		if targetName != "" && normalizeBuildingName(raw.Name) == targetName {
			matched = append(matched, raw)
		}
	}
	return matched
}

// CollectBuilding 按「小区名 + 楼栋号」重新请求一张图，只更新目标楼栋的面与中心点。
func CollectBuilding(ctx context.Context, id int) (bool, string, error) {
	item, err := GetBuilding(ctx, id)
	if err != nil {
		return false, "", err
	}
	if item == nil {
		return false, "", fmt.Errorf("楼栋不存在: id=%d", id)
	}
	buildingNo := ""
	if item.BuildingNo != nil {
		buildingNo = strings.TrimSpace(*item.BuildingNo)
	}
	communityName := ""
	if item.CommunityName != nil {
		communityName = strings.TrimSpace(*item.CommunityName)
	}
	// 只按「小区名 + 楼栋号」查，再按 uid/完整名称精确过滤，避免把同小区其它楼栋面拼进来。
	queries := make([]string, 0, 2)
	if communityName != "" && buildingNo != "" {
		queries = append(queries, communityName+buildingNo, communityName+" "+buildingNo)
	} else {
		return false, "缺少所属小区或楼栋编号，无法精准重新采集楼栋面", nil
	}

	var matched []onemapItem
	var rawCount int
	for _, query := range queries {
		raws, fetchErr := fetchOnemap(ctx, query)
		if fetchErr != nil {
			return false, "", fetchErr
		}
		rawCount = len(raws)
		matched = matchBuildingRecords(raws, item.Uid, communityName, buildingNo)
		if len(matched) > 0 {
			break
		}
	}
	if len(matched) == 0 {
		return false, fmt.Sprintf("一张图抓到 %d 条，但没有匹配到「%s%s」", rawCount, communityName, buildingNo), nil
	}
	seenParts := map[string]bool{}
	var parts []string
	for _, raw := range matched {
		parts = appendUnique(seenParts, parts, shapeParts(raw, "bld")...)
	}
	if len(parts) == 0 {
		return false, fmt.Sprintf("匹配到 %d 条「%s%s」，但该楼栋没有 bld 面数据（未改动现有面）", len(matched), communityName, buildingNo), nil
	}
	geometry, lng, lat := geometryOf(parts)
	input := BuildingInput{Geometry: &geometry, CenterLng: lng, CenterLat: lat}
	if err := UpdateBuilding(ctx, id, input); err != nil {
		return false, "", err
	}
	return true, fmt.Sprintf("匹配到 %d 条，已更新「%s%s」楼栋面数据", len(matched), communityName, buildingNo), nil
}

// CollectVillage 从自治网格补村面（一张图接口不直接返回村界）。
func CollectVillage(ctx context.Context, id int) (bool, string, error) {
	item, err := GetVillage(ctx, id)
	if err != nil {
		return false, "", err
	}
	if item == nil {
		return false, "", fmt.Errorf("村不存在: id=%d", id)
	}
	gridCode := ""
	if item.GridCode != nil {
		gridCode = strings.TrimSpace(*item.GridCode)
	}
	regionJw := ""
	if item.RegionJw != nil {
		regionJw = strings.TrimSpace(*item.RegionJw)
	}
	record, err := g.DB().GetOne(ctx, `SELECT id, name, COALESCE(geometry,'') AS geometry, center_lng, center_lat
		FROM gis_grid
		WHERE level = 3 AND geometry IS NOT NULL AND geometry <> ''
		  AND (code = ? OR (? <> '' AND name = ?) OR name LIKE ?)
		ORDER BY CASE WHEN code = ? THEN 0 WHEN (? <> '' AND name = ?) THEN 1 ELSE 2 END, id
		LIMIT 1`,
		gridCode, regionJw, regionJw, item.Name+"%", gridCode, regionJw, regionJw)
	if err != nil {
		return false, "", err
	}
	if record.IsEmpty() {
		return false, fmt.Sprintf("没有找到与「%s」匹配的自治网格面", item.Name), nil
	}
	geometry := record["geometry"].String()
	if strings.TrimSpace(geometry) == "" {
		return false, "匹配到的自治网格没有面数据", nil
	}
	lng := optionalFloat(record, "center_lng")
	lat := optionalFloat(record, "center_lat")
	input := VillageInput{Geometry: &geometry, CenterLng: lng, CenterLat: lat}
	if err := UpdateVillage(ctx, id, input); err != nil {
		return false, "", err
	}
	return true, fmt.Sprintf("已从自治网格「%s」更新村面数据", record["name"].String()), nil
}

type geocodeHit struct {
	Name  string
	Lng   float64
	Lat   float64
	X2000 float64
	Y2000 float64
}

func geocodeQuery(ctx context.Context, query string) (*geocodeHit, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	endpoint, region, mapKey := onemapConfig(ctx)
	values := url.Values{}
	values.Set("query", query)
	if region != "" {
		values.Set("region", region)
	}
	values.Set("page_num", "1")
	values.Set("page_size", "1")
	values.Set("infos", "0")
	if mapKey != "" {
		values.Set("onemap-mapkey", mapKey)
	}
	target := buildURL(endpoint, values)
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("地理编码服务不可用:%w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, fmt.Errorf("读取地理编码结果失败:%w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("地理编码服务返回 %d", resp.StatusCode)
	}
	var payload struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Result  []struct {
			Name     string `json:"name"`
			Location struct {
				Lng float64 `json:"lng"`
				Lat float64 `json:"lat"`
			} `json:"location"`
			PointX float64 `json:"point_x"`
			PointY float64 `json:"point_y"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("地理编码服务响应无法解析:%w", err)
	}
	if payload.Status != 0 {
		return nil, fmt.Errorf("地理编码失败:%s", payload.Message)
	}
	if len(payload.Result) == 0 {
		return nil, nil
	}
	hit := payload.Result[0]
	if hit.Location.Lng == 0 && hit.Location.Lat == 0 {
		return nil, nil
	}
	return &geocodeHit{
		Name:  hit.Name,
		Lng:   hit.Location.Lng,
		Lat:   hit.Location.Lat,
		X2000: hit.PointX,
		Y2000: hit.PointY,
	}, nil
}

// CollectPoi 按地址（没有地址时用名称）重新地理编码，更新点位坐标。
func CollectPoi(ctx context.Context, id int) (bool, string, error) {
	item, err := GetPoi(ctx, id)
	if err != nil {
		return false, "", err
	}
	if item == nil {
		return false, "", fmt.Errorf("POI 不存在: id=%d", id)
	}
	candidates := make([]string, 0, 2)
	for _, address := range item.Addresses {
		if value := strings.TrimSpace(address); value != "" {
			candidates = append(candidates, value)
			break
		}
	}
	name := ""
	if item.Name != nil {
		name = strings.TrimSpace(*item.Name)
	}
	if name != "" && (len(candidates) == 0 || candidates[0] != name) {
		candidates = append(candidates, name)
	}
	for _, query := range candidates {
		hit, err := geocodeQuery(ctx, query)
		if err != nil {
			return false, "", err
		}
		if hit == nil {
			continue
		}
		input := PoiInput{Lng: &hit.Lng, Lat: &hit.Lat}
		if hit.X2000 != 0 || hit.Y2000 != 0 {
			input.PointX = &hit.X2000
			input.PointY = &hit.Y2000
		}
		if err := UpdatePoi(ctx, id, input); err != nil {
			return false, "", err
		}
		return true, fmt.Sprintf("已匹配「%s」，更新点位为 %.6f, %.6f", hit.Name, hit.Lng, hit.Lat), nil
	}
	return false, fmt.Sprintf("没有查到「%s」的坐标", strings.Join(candidates, " / ")), nil
}

func CollectGrid(_ context.Context, _ int) (bool, string, error) {
	return false, "网格几何来自一张图网格数据，暂不支持自动重新采集；可在地图上手工编辑。", nil
}
