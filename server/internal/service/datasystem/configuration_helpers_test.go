package datasystem

import (
	"testing"
)

// 校验保存数据源时掩码或空值凭据沿用库里原值，新值按提交内容保存。
func TestRestoreCredentialsKeepsPreviousSecrets(t *testing.T) {
	previous := SourceConfig{
		HookToken: "hook-old",
		HTTP:      &HTTPSource{Token: "http-old"},
		Database:  &DatabaseSource{Password: "db-old"},
	}
	masked := SourceConfig{
		HookToken: maskedCredential,
		HTTP:      &HTTPSource{Token: maskedCredential},
		Database:  &DatabaseSource{Password: ""},
	}
	restoreCredentials(&masked, &previous)
	if masked.HookToken != "hook-old" || masked.HTTP.Token != "http-old" || masked.Database.Password != "db-old" {
		t.Fatalf("掩码或空值应沿用原凭据: %#v", masked)
	}

	updated := SourceConfig{
		HookToken: "hook-new",
		HTTP:      &HTTPSource{Token: "http-new"},
		Database:  &DatabaseSource{Password: "db-new"},
	}
	restoreCredentials(&updated, &previous)
	if updated.HookToken != "hook-new" || updated.HTTP.Token != "http-new" || updated.Database.Password != "db-new" {
		t.Fatalf("新凭据不应被覆盖: %#v", updated)
	}

	fresh := SourceConfig{
		HTTP:     &HTTPSource{Token: " http-new "},
		Database: &DatabaseSource{Password: "db-new"},
	}
	restoreCredentials(&fresh, &SourceConfig{})
	if fresh.HTTP.Token != " http-new " || fresh.Database.Password != "db-new" {
		t.Fatalf("无历史配置时应保留提交值: %#v", fresh)
	}
	if previousHTTPToken(&SourceConfig{}) != "" || previousDatabasePassword(&SourceConfig{}) != "" {
		t.Fatal("历史配置缺少对应块时应返回空串")
	}
}

// 校验映射目标字段按治理输出顺序生成，并跳过空间匹配目标字段。
func TestMappingSubjectFieldsOrdersOutputAndSkipsSpatial(t *testing.T) {
	output := OutputSchema{Fields: []OutputField{
		{Key: "name", Label: "姓名", Type: "text"},
		{Key: "phone", Label: "手机号", Type: "text"},
		{Key: "area", Label: "面积", Type: "number"},
	}}
	mapping := MappingConfig{
		MatchStrategies: []MatchStrategy{{
			Key:   "查找",
			Match: map[string]string{"code": "phone", "boundary": "area"},
			Modes: map[string]string{"boundary": matchModeWithin},
		}},
		FieldMap: map[string]FieldMap{
			"address": {From: []string{"area"}},
			"note":    {From: []string{"missing"}},
			"name":    {From: []string{"name"}},
		},
	}
	fields := mappingSubjectFields(output, mapping)
	wantKeys := []string{"name", "code", "address", "note"}
	if len(fields) != len(wantKeys) {
		t.Fatalf("字段数量错误: %+v", fields)
	}
	for index, key := range wantKeys {
		if fields[index].Key != key {
			t.Fatalf("第 %d 个字段应为 %s，实际 %+v", index, key, fields)
		}
		if !fields[index].Fixed {
			t.Fatalf("映射补出的字段应标记为固定字段: %+v", fields[index])
		}
	}
	if fields[0].Label != "姓名" || fields[0].Type != "text" {
		t.Fatalf("name 字段应继承输出标签与类型: %+v", fields[0])
	}
	if fields[1].Label != "手机号" || fields[1].Type != "text" {
		t.Fatalf("code 字段应来自匹配条件对应输出: %+v", fields[1])
	}
	if fields[2].Label != "面积" || fields[2].Type != "number" {
		t.Fatalf("address 字段应继承输出标签与类型: %+v", fields[2])
	}
	if fields[3].Label != "note" || fields[3].Type != "text" {
		t.Fatalf("找不到输出的字段应回退业务键和文本类型: %+v", fields[3])
	}
}
