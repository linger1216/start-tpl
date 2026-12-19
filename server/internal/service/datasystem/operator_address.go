package datasystem

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/service/para"
)

// addressServiceURLKey 是地址标准化服务地址在「系统设置 / 参数管理」里的参数名。
const addressServiceURLKey = "std_address.url"

// addressElementSlots 是算子输出的地址要素槽:与标准地址库的要素字段同名,
// 标准地址服务没认出来的要素留空。
var addressElementSlots = []OperatorSlot{
	{Key: "std", Label: "标准地址"},
	{Key: "province", Label: "省份"},
	{Key: "city", Label: "城市"},
	{Key: "district", Label: "区县"},
	{Key: "street", Label: "街道"},
	{Key: "town", Label: "镇"},
	{Key: "community", Label: "小区"},
	{Key: "village", Label: "村"},
	{Key: "subarea", Label: "子区域"},
	{Key: "road", Label: "路"},
	{Key: "lane", Label: "弄"},
	{Key: "alley", Label: "巷"},
	{Key: "subLane", Label: "支弄"},
	{Key: "roadNumber", Label: "路号"},
	{Key: "building", Label: "楼栋"},
	{Key: "unit", Label: "单元"},
	{Key: "team", Label: "队"},
	{Key: "groupField", Label: "组"},
	{Key: "zhai", Label: "宅"},
	{Key: "floor", Label: "楼层"},
	{Key: "room", Label: "室号"},
	{Key: "direction", Label: "方向"},
	{Key: "expressway", Label: "快速路"},
	{Key: "highway", Label: "高速公路"},
	{Key: "locationType", Label: "位置类型"},
	{Key: "poi", Label: "兴趣点"},
	{Key: "other", Label: "其他"},
	{Key: "neighborhood", Label: "居村委"},
}

// addressOperators 返回调用标准地址库(tRPC stdAddress.standardize)的算子。
// 服务地址不写死:从参数管理读取,换环境只改参数。
func addressOperators() []OperatorDef {
	return []OperatorDef{{
		ID:      "normalize_address",
		Name:    "地址标准化",
		Summary: "调用标准地址库把一条地址解析成标准地址与全部 27 个地址要素(省/市/区县/街道/镇/小区/村/路/弄/巷/支弄/路号/楼栋/单元/队/组/宅/楼层/室号/兴趣点等);服务地址在「参数管理」的 std_address.url 配置。",
		Type:    "text",
		Inputs:  []OperatorSlot{{Key: "value", Label: "地址"}},
		Outputs: addressElementSlots,
		Samples: []map[string]string{{"value": "闵行区七宝镇七宝华庭14栋17102室"}},
		Run: func(inputs, _ map[string]string) (map[string]string, error) {
			address := strings.TrimSpace(inputs["value"])
			outputs, err := standardizeAddress(address)
			// 标准地址服务不可用或解析失败时至少保留原始地址,
			// 否则整组地址输出会被清空,档案地址看起来像从来没写过。
			return addressOutputsWithFallback(address, outputs, err), nil
		},
	}}
}

// addressOutputsWithFallback 在标准化失败时把原始地址作为标准地址输出,
// 保证治理链仍能把用户已经填写的地址写进档案。
func addressOutputsWithFallback(address string, outputs map[string]string, err error) map[string]string {
	if address == "" {
		return nil
	}
	if err != nil || strings.TrimSpace(outputs["std"]) == "" {
		return map[string]string{"std": address}
	}
	return outputs
}

// standardizeAddress 调标准地址库的 tRPC 接口。
// 返回体形如 [{"result":{"data":{"json":{"ok":true,"stdAddress":"…","fields":{…}}}}]。
func standardizeAddress(address string) (map[string]string, error) {
	if address == "" {
		return nil, nil
	}
	url, err := addressServiceURL()
	if err != nil {
		return nil, err
	}
	return standardizeAddressAt(url, address)
}

// 地址标准化一轮要调用几万次,不能每次都查参数表;配置改完最多等这么久生效。
const addressURLTTL = 30 * time.Second

var (
	addressURLMu     sync.Mutex
	addressURLCached string
	addressURLAt     time.Time
)

func addressServiceURL() (string, error) {
	addressURLMu.Lock()
	defer addressURLMu.Unlock()
	if addressURLCached != "" && time.Since(addressURLAt) < addressURLTTL {
		return addressURLCached, nil
	}
	url, err := para.ByKey(gctx.New(), addressServiceURLKey)
	if err != nil {
		return "", fmt.Errorf("读取地址标准化服务地址失败:%w", err)
	}
	url = strings.TrimSpace(url)
	if url == "" {
		return "", fmt.Errorf("未配置地址标准化服务地址,请在「参数管理」设置 %s", addressServiceURLKey)
	}
	addressURLCached, addressURLAt = url, time.Now()
	return url, nil
}

// standardizeAddressAt 是去掉配置读取的部分,便于用 httptest 测解析与错误分支。
func standardizeAddressAt(url, address string) (map[string]string, error) {
	payload, err := json.Marshal(map[string]any{"0": map[string]any{"json": map[string]any{"rawAddress": address, "force": true}}})
	if err != nil {
		return nil, err
	}
	target := strings.TrimRight(url, "/") + "/api/trpc/stdAddress.standardize?batch=1"
	request, err := http.NewRequest(http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("地址标准化服务地址无效:%w", err)
	}
	request.Header.Set("content-type", "application/json")
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("地址标准化服务不可用:%w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取地址标准化结果失败:%w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("地址标准化服务返回 %d", response.StatusCode)
	}
	var envelope []struct {
		Result *struct {
			Data struct {
				JSON struct {
					OK         bool              `json:"ok"`
					Error      string            `json:"error"`
					StdAddress string            `json:"stdAddress"`
					Fields     map[string]string `json:"fields"`
				} `json:"json"`
			} `json:"data"`
		} `json:"result"`
		Error *struct {
			JSON struct {
				Message string `json:"message"`
			} `json:"json"`
		} `json:"error"`
	}
	if err = json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("地址标准化服务响应无法解析:%w", err)
	}
	if len(envelope) == 0 {
		return nil, fmt.Errorf("地址标准化服务没有返回结果")
	}
	if envelope[0].Error != nil {
		return nil, fmt.Errorf("地址标准化服务报错:%s", envelope[0].Error.JSON.Message)
	}
	if envelope[0].Result == nil {
		return nil, fmt.Errorf("地址标准化服务没有返回结果")
	}
	data := envelope[0].Result.Data.JSON
	if !data.OK {
		if data.Error == "" {
			data.Error = "未知错误"
		}
		return nil, fmt.Errorf("地址标准化失败:%s", data.Error)
	}
	outputs := map[string]string{"std": data.StdAddress}
	for _, slot := range addressElementSlots[1:] {
		if value := data.Fields[slot.Key]; value != "" {
			outputs[slot.Key] = value
		}
	}
	return outputs, nil
}
