package datasystem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/service/para"
)

const (
	coordinateWGS84          = "WGS84"
	coordinateSH2000         = "SH2000"
	coordTransformURLKey     = "coord_trans.url"
	coordTransformDefaultURL = "http://127.0.0.1:8000"
)

// 长连接池:48k 行逐点调用本地服务时,默认 MaxIdleConnsPerHost=2 会反复新建连接,
// 很快耗尽本机临时端口;保持足够空闲连接让 16 个治理 worker 复用连接。
var coordTransformClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		MaxIdleConns:        128,
		MaxIdleConnsPerHost: 64,
		MaxConnsPerHost:     64,
		IdleConnTimeout:     90 * time.Second,
	},
}

// 坐标转换服务地址缓存 30 秒,避免几千行数据逐行查参数表。
const coordTransformURLTTL = 30 * time.Second

var (
	coordTransformURLMu     sync.Mutex
	coordTransformURLCached string
	coordTransformURLAt     time.Time
)

func coordinateOperators() []OperatorDef {
	return []OperatorDef{{
		ID:      "transform_coordinate",
		Name:    "坐标转换",
		Summary: "调用 coord-trans 坐标转换服务,在 WGS84(84 经纬度)与上海 2000 平面坐标之间互转;支持 84转上海2000 与 上海2000转84。",
		Type:    "text",
		Params: []OperatorParam{
			{
				Key: "from", Label: "源坐标系", Default: coordinateWGS84,
				Options: []string{coordinateWGS84, coordinateSH2000},
				Hint:    "WGS84 = 84 经纬度(经度/纬度);SH2000 = 上海 2000 平面坐标(米)",
			},
			{
				Key: "to", Label: "目标坐标系", Default: coordinateSH2000,
				Options: []string{coordinateWGS84, coordinateSH2000},
				Hint:    "WGS84 = 84 经纬度(经度/纬度);SH2000 = 上海 2000 平面坐标(米)",
			},
		},
		Inputs:  []OperatorSlot{{Key: "x", Label: "X / 经度"}, {Key: "y", Label: "Y / 纬度"}},
		Outputs: []OperatorSlot{{Key: "x", Label: "X / 经度"}, {Key: "y", Label: "Y / 纬度"}},
		Samples: []map[string]string{{"x": "121.5", "y": "31.1"}},
		Run: func(inputs, params map[string]string) (map[string]string, error) {
			return transformCoordinate(inputs, params)
		},
	}}
}

func transformCoordinate(inputs, params map[string]string) (map[string]string, error) {
	from := strings.ToUpper(strings.TrimSpace(params["from"]))
	to := strings.ToUpper(strings.TrimSpace(params["to"]))
	if from != coordinateWGS84 && from != coordinateSH2000 {
		return nil, fmt.Errorf("不支持的源坐标系「%s」", params["from"])
	}
	if to != coordinateWGS84 && to != coordinateSH2000 {
		return nil, fmt.Errorf("不支持的目标坐标系「%s」", params["to"])
	}
	xText := strings.TrimSpace(inputs["x"])
	yText := strings.TrimSpace(inputs["y"])
	if xText == "" || yText == "" {
		return map[string]string{}, nil
	}
	x, err := strconv.ParseFloat(xText, 64)
	if err != nil || !isFiniteNumber(x) {
		return nil, fmt.Errorf("X / 经度「%s」不是有效数值", xText)
	}
	y, err := strconv.ParseFloat(yText, 64)
	if err != nil || !isFiniteNumber(y) {
		return nil, fmt.Errorf("Y / 纬度「%s」不是有效数值", yText)
	}
	endpoint, err := coordTransformEndpoint()
	if err != nil {
		return nil, err
	}
	return transformCoordinateAt(endpoint, from, to, x, y)
}

func coordTransformEndpoint() (string, error) {
	coordTransformURLMu.Lock()
	defer coordTransformURLMu.Unlock()
	if time.Since(coordTransformURLAt) < coordTransformURLTTL {
		return coordTransformURLCached, nil
	}
	endpoint := ""
	if value, err := para.ByKey(gctx.New(), coordTransformURLKey); err == nil {
		endpoint = strings.TrimSpace(value)
	}
	if endpoint == "" {
		endpoint = coordTransformDefaultURL
	}
	coordTransformURLCached, coordTransformURLAt = endpoint, time.Now()
	return endpoint, nil
}

// transformCoordinateAt 调用 coord-trans 的 POST /api/v1/coordinates/transform。
// 便于测试直接传入 httptest 服务地址。
func transformCoordinateAt(endpoint, from, to string, x, y float64) (map[string]string, error) {
	target := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	if target == "" {
		return nil, fmt.Errorf("坐标转换服务地址为空")
	}
	if !strings.HasSuffix(target, "/api/v1/coordinates/transform") {
		target += "/api/v1/coordinates/transform"
	}
	coordinate := map[string]float64{}
	if from == coordinateWGS84 {
		coordinate["longitude"] = x
		coordinate["latitude"] = y
	} else {
		coordinate["x"] = x
		coordinate["y"] = y
	}
	payload, err := json.Marshal(map[string]any{
		"source": map[string]any{"crs": from, "coordinate": coordinate},
		"target": map[string]any{"crs": to},
	})
	if err != nil {
		return nil, err
	}
	var response *http.Response
	for attempt := 0; attempt < 3; attempt++ {
		request, requestErr := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
		if requestErr != nil {
			return nil, fmt.Errorf("坐标转换服务地址无效:%w", requestErr)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err = coordTransformClient.Do(request)
		if err == nil {
			break
		}
		if attempt < 2 {
			time.Sleep(time.Duration(attempt+1) * 50 * time.Millisecond)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("坐标转换服务不可用:%w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取坐标转换结果失败:%w", err)
	}
	var envelope struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
		Data *struct {
			Target struct {
				Coordinate struct {
					Longitude *float64 `json:"longitude"`
					Latitude  *float64 `json:"latitude"`
					X         *float64 `json:"x"`
					Y         *float64 `json:"y"`
				} `json:"coordinate"`
			} `json:"target"`
		} `json:"data"`
	}
	if err = json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("坐标转换服务响应无法解析:%w", err)
	}
	if response.StatusCode != http.StatusOK || envelope.Code != 0 {
		message := envelope.Msg
		if message == "" {
			message = fmt.Sprintf("HTTP %d", response.StatusCode)
		}
		return nil, fmt.Errorf("坐标转换失败:%s", message)
	}
	if envelope.Data == nil {
		return nil, fmt.Errorf("坐标转换服务没有返回数据")
	}
	coord := envelope.Data.Target.Coordinate
	if to == coordinateWGS84 {
		if coord.Longitude == nil || coord.Latitude == nil {
			return nil, fmt.Errorf("坐标转换结果缺少经纬度")
		}
		return map[string]string{
			"x": formatCoordinateValue(*coord.Longitude, coordinateWGS84),
			"y": formatCoordinateValue(*coord.Latitude, coordinateWGS84),
		}, nil
	}
	if coord.X == nil || coord.Y == nil {
		return nil, fmt.Errorf("坐标转换结果缺少平面 X/Y")
	}
	return map[string]string{
		"x": formatCoordinateValue(*coord.X, coordinateSH2000),
		"y": formatCoordinateValue(*coord.Y, coordinateSH2000),
	}, nil
}

// formatCoordinateValue:经纬度保留 8 位小数(约 1 mm),平面米保留 6 位小数。
func formatCoordinateValue(value float64, crs string) string {
	precision := 6
	if crs == coordinateWGS84 {
		precision = 8
	}
	text := strconv.FormatFloat(value, 'f', precision, 64)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}
	return text
}
