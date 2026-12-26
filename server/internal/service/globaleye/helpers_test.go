package globaleye

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestToRowsMapping(t *testing.T) {
	orgs := []map[string]any{
		{"id": "org-1", "name": "总部"},
		{"id": "org-2", "parentId": "org-1", "orgName": "分部"},
		{"id": "org-3", "parentId": "missing", "name": ""},
		{"name": "无 id 组织"},
	}
	devices := []map[string]any{
		{"deviceCode": "dev-1", "orgCode": "org-1", "deviceName": "设备1"},
		{"id": "dev-2", "parentId": "org-2", "name": "设备2"},
		{"deviceCode": "dev-3", "name": "设备3"},
		{},
	}
	channels := []map[string]any{
		{"channelId": "ch-1", "deviceId": "dev-1", "channelName": "通道1", "isOnline": float64(1)},
		{"id": "ch-2", "deviceCode": "dev-2", "name": "通道2", "isOnline": "TRUE"},
		{"channelId": "ch-3", "orgCode": "org-2", "channelName": "通道3", "isOnline": nil},
		{"channelId": "ch-4", "parentId": "org-3", "isOnline": true, "name": ""},
		{"name": "无 id 通道"},
	}
	rows := toRows(orgs, devices, channels)
	if len(rows) != 10 {
		t.Fatalf("平铺行数不符: got %d rows=%+v", len(rows), rows)
	}
	for index, row := range rows {
		if row.Sort != index {
			t.Fatalf("第 %d 行 Sort 应为 %d: %+v", index, index, row)
		}
	}

	org1, org2, org3 := rows[0], rows[1], rows[2]
	if org1.Id != "org-1" || org1.Name != "总部" || org1.Kind != "org" || org1.ParentId != nil {
		t.Fatalf("根组织映射不符: %+v", org1)
	}
	if org2.Id != "org-2" || org2.Name != "分部" || org2.ParentId == nil || *org2.ParentId != "org-1" {
		t.Fatalf("子组织映射不符: %+v", org2)
	}
	if org3.Id != "org-3" || org3.Name != "org-3" || org3.ParentId != nil {
		t.Fatalf("孤儿组织应以 id 回退名称且无父节点: %+v", org3)
	}

	dev1, dev2, dev3 := rows[3], rows[4], rows[5]
	if dev1.Id != "dev-1" || dev1.Name != "设备1" || dev1.Kind != "device" || dev1.ParentId == nil || *dev1.ParentId != "org-1" {
		t.Fatalf("设备映射不符: %+v", dev1)
	}
	if dev2.Id != "dev-2" || dev2.Name != "设备2" || dev2.ParentId == nil || *dev2.ParentId != "org-2" {
		t.Fatalf("设备 id 回退映射不符: %+v", dev2)
	}
	if dev3.Id != "dev-3" || dev3.Name != "设备3" || dev3.ParentId != nil {
		t.Fatalf("无父设备映射不符: %+v", dev3)
	}

	ch1, ch2, ch3, ch4 := rows[6], rows[7], rows[8], rows[9]
	if ch1.Id != "ch-1" || ch1.Name != "通道1" || ch1.Kind != "channel" || ch1.ParentId == nil || *ch1.ParentId != "dev-1" ||
		ch1.Online == nil || !*ch1.Online {
		t.Fatalf("通道1映射不符: %+v", ch1)
	}
	if ch2.Id != "ch-2" || ch2.Name != "通道2" || ch2.ParentId == nil || *ch2.ParentId != "dev-2" ||
		ch2.Online == nil || !*ch2.Online {
		t.Fatalf("通道2映射不符: %+v", ch2)
	}
	if ch3.Id != "ch-3" || ch3.ParentId == nil || *ch3.ParentId != "org-2" || ch3.Online != nil {
		t.Fatalf("通道3映射不符: %+v", ch3)
	}
	if ch4.Id != "ch-4" || ch4.Name != "ch-4" || ch4.ParentId == nil || *ch4.ParentId != "org-3" ||
		ch4.Online == nil || !*ch4.Online {
		t.Fatalf("通道4映射不符: %+v", ch4)
	}
	if rows[0].Raw["id"] != "org-1" {
		t.Fatalf("Raw 应保留原记录: %+v", rows[0].Raw)
	}
}

func TestValueHelperFunctions(t *testing.T) {
	if got := firstString("", "x", "y"); got != "x" {
		t.Fatalf("firstString 应返回首个非空字符串: %q", got)
	}
	if got := firstString(float64(42)); got != "42" {
		t.Fatalf("firstString 数值格式不符: %q", got)
	}
	if got := firstString(int(7)); got != "7" {
		t.Fatalf("firstString int 格式不符: %q", got)
	}
	if got := firstString(json.Number("9")); got != "9" {
		t.Fatalf("firstString json.Number 格式不符: %q", got)
	}
	if got := firstString(nil, true, []string{"x"}); got != "" {
		t.Fatalf("不支持的 firstString 类型应返回空: %q", got)
	}

	intCases := []struct {
		value any
		want  int
	}{
		{float64(3.9), 3},
		{int(4), 4},
		{"42", 42},
		{"abc", 0},
		{true, 0},
		{nil, 0},
	}
	for _, testCase := range intCases {
		if got := intValue(testCase.value); got != testCase.want {
			t.Fatalf("intValue(%v)=%d, want %d", testCase.value, got, testCase.want)
		}
	}

	onlineCases := []struct {
		value any
		want  bool
	}{
		{"1", true},
		{"true", true},
		{"TRUE", true},
		{"0", false},
		{true, true},
		{false, false},
		{float64(2), true},
		{float64(0), false},
		{nil, false},
	}
	for _, testCase := range onlineCases {
		if got := onlineValue(testCase.value); got != testCase.want {
			t.Fatalf("onlineValue(%v)=%v, want %v", testCase.value, got, testCase.want)
		}
	}

	if got := stringPtr(""); got != nil {
		t.Fatalf("空串应返回 nil: %v", *got)
	}
	if got := stringPtr("x"); got == nil || *got != "x" {
		t.Fatalf("非空串应返回指针: %v", got)
	}
	if got := truncate("abcdef", 3); got != "abc" {
		t.Fatalf("truncate 截断不符: %q", got)
	}
	if got := truncate("abc", 10); got != "abc" {
		t.Fatalf("未超长时应原样返回: %q", got)
	}

	if got := asRecord(`{"a":1}`); !reflect.DeepEqual(got, map[string]any{"a": float64(1)}) {
		t.Fatalf("asRecord 应解析 JSON 字符串: %+v", got)
	}
	if got := asRecord(map[string]any{"b": "x"}); got["b"] != "x" {
		t.Fatalf("asRecord 应透传 map: %+v", got)
	}
	if got := asRecord(float64(12.5)); !reflect.DeepEqual(got, map[string]any{"value": float64(12.5)}) {
		t.Fatalf("asRecord 数值包装不符: %+v", got)
	}
	if got := asRecord(nil); got == nil || len(got) != 0 {
		t.Fatalf("asRecord nil 应返回空 map: %+v", got)
	}
	if got := asRecord([]any{1}); got == nil || len(got) != 0 {
		t.Fatalf("asRecord 非对象应返回空 map: %+v", got)
	}
	if got := asRecord("not json"); got == nil || len(got) != 0 {
		t.Fatalf("asRecord 非法 JSON 应返回空 map: %+v", got)
	}

	if got := decodeAny([]byte(`{"x":1}`)); !reflect.DeepEqual(got, map[string]any{"x": float64(1)}) {
		t.Fatalf("decodeAny 解析不符: %+v", got)
	}
	if got := decodeAny([]byte("{")); got != nil {
		t.Fatalf("非法 JSON 应返回 nil: %+v", got)
	}
}

func TestInterpretResponseShapes(t *testing.T) {
	if result, err := interpret([]byte("   ")); err != nil || result == nil || result.Result != 0 {
		t.Fatalf("空响应应返回空结果: result=%+v err=%v", result, err)
	}

	result, err := interpret([]byte(`{"result":0,"msg":"","data":"{\"token\":\"tk\"}"}`))
	if err != nil {
		t.Fatalf("字符串 data 解析失败: %v", err)
	}
	if record := asRecord(result.Data); record["token"] != "tk" {
		t.Fatalf("字符串 data 应按 JSON 解析: %+v", result.Data)
	}

	result, err = interpret([]byte(`{"result":0,"data":{"code":200,"value":"ok"}}`))
	if err != nil || asRecord(result.Data)["value"] != "ok" {
		t.Fatalf("小于 400 的 data.code 不应报错: result=%+v err=%v", result, err)
	}

	result, err = interpret([]byte(`{"result":0,"data":{"token":"raw-token"}}`))
	if err != nil || asRecord(result.Data)["token"] != "raw-token" {
		t.Fatalf("data 对象应直接解析: result=%+v err=%v", result, err)
	}

	_, err = interpret([]byte(`{"result":2}`))
	if err == nil || !strings.Contains(err.Error(), "result=2") {
		t.Fatalf("缺少 msg 的 result 非零应给出默认文案: %v", err)
	}

	_, err = interpret([]byte(`{"result":0,"data":{"code":403,"message":"forbidden"}}`))
	if err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("非 401 的 data.code 应返回 message: %v", err)
	}

	_, err = interpret([]byte(`{"result":0,"data":{"code":500}}`))
	if err == nil || !strings.Contains(err.Error(), "code=500") {
		t.Fatalf("缺少 message 的 data.code 应给出默认文案: %v", err)
	}

	_, err = interpret([]byte(`{"result":0,"data":{"code":401,"message":"expired"}}`))
	var authErr *authError
	if err == nil || !errors.As(err, &authErr) || authErr.Error() != "expired" {
		t.Fatalf("data.code=401 应返回 authError: %v", err)
	}

	_, err = interpret([]byte(`{"code":402,"message":"payment required"}`))
	if err == nil || !strings.Contains(err.Error(), "payment required") {
		t.Fatalf("无 result 包装的 data.code 错误应解析: %v", err)
	}

	_, err = interpret([]byte("not json"))
	if err == nil || !strings.Contains(err.Error(), "非 JSON") {
		t.Fatalf("非 JSON 应返回明确错误: %v", err)
	}
}

func TestReadConfigsLegacyCredentials(t *testing.T) {
	t.Setenv("GLOBALEYE_URL", "https://platform.example:8282/ignored/path")
	t.Setenv("GLOBALEYE_ACCOUNTS", "")
	t.Setenv("GLOBALEYE_USERNAME", " legacy ")
	t.Setenv("GLOBALEYE_PASSWORD", "pw:with:colon")
	t.Setenv("GLOBALEYE_VERIFY_TLS", "")
	got, err := readConfigs()
	if err != nil {
		t.Fatalf("readConfigs: %v", err)
	}
	if len(got) != 1 || got[0].Base != "https://platform.example:8282" || got[0].Username != "legacy" ||
		got[0].Password != "pw:with:colon" || got[0].VerifyTLS {
		t.Fatalf("旧版用户名密码配置解析不符: %+v", got)
	}

	t.Setenv("GLOBALEYE_VERIFY_TLS", " 1 ")
	got, err = readConfigs()
	if err != nil || len(got) != 1 || !got[0].VerifyTLS {
		t.Fatalf("GLOBALEYE_VERIFY_TLS=1 应开启校验: %+v %v", got, err)
	}

	t.Setenv("GLOBALEYE_USERNAME", "")
	t.Setenv("GLOBALEYE_PASSWORD", "pw")
	if _, err = readConfigs(); err == nil {
		t.Fatal("只有密码没有用户名应报错")
	}
	t.Setenv("GLOBALEYE_USERNAME", "u")
	t.Setenv("GLOBALEYE_PASSWORD", "")
	if _, err = readConfigs(); err == nil {
		t.Fatal("只有用户名没有密码应报错")
	}
}
