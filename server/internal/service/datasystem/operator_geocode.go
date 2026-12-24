package datasystem

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/service/para"
)

// 地理编码服务在「参数管理」里的配置键:地址、区域码(上海 310112 = 闵行区)、地图 key。
const (
	geocodeURLKey    = "geocode.url"
	geocodeRegionKey = "geocode.region"
	geocodeMapKeyKey = "geocode.map_key"
)

// geocodeOperators 返回调用闵行一张图地理编码服务的算子:
// 输入一条地址,输出经纬度与上海 2000 平面坐标。
func geocodeOperators() []OperatorDef {
	return []OperatorDef{{
		ID:      "geocode",
		Name:    "地理编码",
		Summary: "调用一张图地理编码服务,把地址解析成经纬度与上海 2000 坐标;服务地址与区域码在「参数管理」的 geocode.url / geocode.region / geocode.map_key 配置。",
		Type:    "text",
		Inputs:  []OperatorSlot{{Key: "value", Label: "地址"}},
		Outputs: []OperatorSlot{
			{Key: "lng", Label: "经度"},
			{Key: "lat", Label: "纬度"},
			{Key: "x2000", Label: "上海2000 X"},
			{Key: "y2000", Label: "上海2000 Y"},
			{Key: "name", Label: "匹配到的地点"},
		},
		Samples: []map[string]string{{"value": "闵行区浦锦街道浦鸥路186弄景舒苑八村38号"}},
		Run: func(inputs, _ map[string]string) (map[string]string, error) {
			return geocodeAddress(strings.TrimSpace(inputs["value"]))
		},
	}}
}

// 地理编码结果缓存:台账里相同地址重复出现时不再重复请求;一次导入几千行时
// 治理按行并发执行,同步批量请求远快于逐条 0.5 秒的网络往返。
const (
	geocodeCacheTTL   = 30 * time.Minute
	geocodeCacheLimit = 20000
)

type geocodeCacheEntry struct {
	outputs map[string]string
	at      time.Time
}

var (
	geocodeCacheMu sync.Mutex
	geocodeCache   = map[string]geocodeCacheEntry{}
)

// geocodeAddress 从参数管理读服务配置后调用;地址查不到时返回空结果而不是报错,
// 一条查不到的地址不该让整轮同步失败。
func geocodeAddress(address string) (map[string]string, error) {
	if address == "" {
		return nil, nil
	}
	ctx := gctx.New()
	endpoint, err := para.ByKey(ctx, geocodeURLKey)
	if err != nil {
		return nil, fmt.Errorf("读取地理编码服务地址失败:%w", err)
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil, fmt.Errorf("未配置地理编码服务地址,请在「参数管理」设置 %s", geocodeURLKey)
	}
	region, _ := para.ByKey(ctx, geocodeRegionKey)
	mapKey, _ := para.ByKey(ctx, geocodeMapKeyKey)
	region, mapKey = strings.TrimSpace(region), strings.TrimSpace(mapKey)
	cacheKey := endpoint + "\x00" + region + "\x00" + mapKey + "\x00" + address
	geocodeCacheMu.Lock()
	entry, cached := geocodeCache[cacheKey]
	if cached && time.Since(entry.at) < geocodeCacheTTL {
		geocodeCacheMu.Unlock()
		return entry.outputs, nil
	}
	geocodeCacheMu.Unlock()
	outputs, err := geocodeAt(endpoint, region, mapKey, address)
	if err != nil {
		return nil, err
	}
	geocodeCacheMu.Lock()
	if len(geocodeCache) >= geocodeCacheLimit {
		geocodeCache = map[string]geocodeCacheEntry{}
	}
	geocodeCache[cacheKey] = geocodeCacheEntry{outputs: outputs, at: time.Now()}
	geocodeCacheMu.Unlock()
	return outputs, nil
}

// geocodeAt 是去掉配置读取的部分,便于用 httptest 测解析与空结果分支。
func geocodeAt(endpoint, region, mapKey, address string) (map[string]string, error) {
	query := url.Values{}
	query.Set("query", address)
	if region != "" {
		query.Set("region", region)
	}
	query.Set("page_num", "1")
	query.Set("page_size", "1")
	query.Set("infos", "0")
	if mapKey != "" {
		query.Set("onemap-mapkey", mapKey)
	}
	target := endpoint
	if strings.Contains(endpoint, "?") {
		target += "&" + query.Encode()
	} else {
		target += "?" + query.Encode()
	}
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Get(target)
	if err != nil {
		return nil, fmt.Errorf("地理编码服务不可用:%w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取地理编码结果失败:%w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("地理编码服务返回 %d", response.StatusCode)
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
	if err = json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("地理编码服务响应无法解析:%w", err)
	}
	if payload.Status != 0 {
		message := payload.Message
		if message == "" {
			message = "未知错误"
		}
		return nil, fmt.Errorf("地理编码失败:%s", message)
	}
	if len(payload.Result) == 0 {
		return map[string]string{}, nil
	}
	hit := payload.Result[0]
	return map[string]string{
		"lng":   formatCoord(hit.Location.Lng),
		"lat":   formatCoord(hit.Location.Lat),
		"x2000": formatCoord(hit.PointX),
		"y2000": formatCoord(hit.PointY),
		"name":  hit.Name,
	}, nil
}

// formatCoord 保留 6 位小数并去掉多余的 0;精度够用,又不会写出 121.48569894000001。
func formatCoord(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", value), "0"), ".")
}
