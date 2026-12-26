package datasystem

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/model/entity"
)

// 校验分页参数收敛到合法页码与每页条数范围。
func TestPageBoundsClampsPagination(t *testing.T) {
	cases := []struct {
		page, size, wantPage, wantSize int
	}{
		{0, 0, 1, 20},
		{-5, -1, 1, 20},
		{2, 50, 2, 50},
		{2_000_000, 200, 1_000_000, 100},
		{1_000_000, 101, 1_000_000, 100},
	}
	for _, item := range cases {
		page, size := pageBounds(item.page, item.size)
		if page != item.wantPage || size != item.wantSize {
			t.Fatalf("pageBounds(%d, %d) = (%d, %d), want (%d, %d)",
				item.page, item.size, page, size, item.wantPage, item.wantSize)
		}
	}
}

// 校验数据源解码隐藏凭据并按创建者或管理员身份计算可管理标记。
func TestDecodeSourceMasksSecretsAndComputesManageFlag(t *testing.T) {
	row := entity.DataSource{
		Id: "s1", Name: "接口源", SourceType: SourceTypeHTTP, Status: 1, Share: 1, CreatedBy: "u1",
		ConfigJson: `{"hookToken":"hook-secret","http":{"url":"https://example.com","token":"api-secret"},"database":{"password":"db-secret"}}`,
	}
	owner, err := decodeSource(row, Actor{ID: "u1"})
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}
	if !owner.CanManage || owner.ID != "s1" || owner.Name != "接口源" || owner.Status != 1 || owner.Share != 1 {
		t.Fatalf("基础字段或可管理标记不对: %+v", owner)
	}
	if owner.Config.HookToken != "" || owner.Config.HTTP == nil || owner.Config.HTTP.Token != maskedCredential {
		t.Fatalf("接口凭据应打码: %#v", owner.Config)
	}
	if owner.Config.Database == nil || owner.Config.Database.Password != maskedCredential {
		t.Fatalf("数据库口令应打码: %#v", owner.Config.Database)
	}
	viewer, err := decodeSource(row, Actor{ID: "u2"})
	if err != nil || viewer.CanManage {
		t.Fatalf("非创建者普通用户不应可管理: %+v %v", viewer, err)
	}
	admin, err := decodeSource(row, Actor{ID: "u2", Admin: true})
	if err != nil || !admin.CanManage {
		t.Fatalf("管理员应可管理: %+v %v", admin, err)
	}
	bad := row
	bad.ConfigJson = `{bad`
	if _, err = decodeSource(bad, Actor{ID: "u1"}); err == nil {
		t.Fatal("损坏配置应报错")
	}
}

// 校验治理配置解码步骤与输出字段并计算可管理标记。
func TestDecodePipelineReadsStepsAndOutput(t *testing.T) {
	at := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	row := entity.DataPipeline{
		Id: "p1", SourceId: "s1", Name: "治理", Status: 1, Share: 1, CreatedBy: "u1", UpdatedAt: at,
		ConfigJson: `{"steps":[{"op":"trim","in":{"value":"a"},"out":{"value":"a"}}],"fields":[{"key":"a","label":"甲","type":"text"}]}`,
	}
	pipeline, err := decodePipeline(row, Actor{ID: "u1"})
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}
	if !pipeline.CanManage || pipeline.SourceID != "s1" || len(pipeline.Steps) != 1 || pipeline.Steps[0].OperatorID != "trim" {
		t.Fatalf("步骤或基础字段不对: %+v", pipeline)
	}
	if len(pipeline.Output.Fields) != 1 || pipeline.Output.Fields[0].Key != "a" || pipeline.Output.Fields[0].Label != "甲" {
		t.Fatalf("输出字段不对: %+v", pipeline.Output.Fields)
	}
	if other, err := decodePipeline(row, Actor{ID: "u2"}); err != nil || other.CanManage {
		t.Fatalf("普通用户不应可管理: %+v %v", other, err)
	}
	bad := row
	bad.ConfigJson = `{bad`
	if _, err = decodePipeline(bad, Actor{ID: "u1"}); err == nil {
		t.Fatal("损坏配置应报错")
	}
}

// 校验映射解码兼容旧字段来源写法并把 create_missing 折算成存在方式缺失。
func TestDecodeMappingNormalizesCreateMissing(t *testing.T) {
	row := entity.DataMapping{
		Id: "m1", PipelineId: "p1", Name: "映射", TargetSubjectType: "house", Status: 1,
		MappingJson: `{"matchStrategies":[{"key":"按编号","match":{"编号":"code"}}],"fieldMap":{"name":{"from":"a","writeMode":"create_missing"},"title":{"from":["b"],"presence":"existing"}}}`,
	}
	mapping, err := decodeMapping(row)
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}
	if mapping.ID != "m1" || mapping.PipelineID != "p1" || mapping.TargetSubjectType != "house" || len(mapping.Mapping.MatchStrategies) != 1 {
		t.Fatalf("基础字段不对: %+v", mapping)
	}
	name := mapping.Mapping.FieldMap["name"]
	if len(name.From) != 1 || name.From[0] != "a" || name.WriteMode != writeModeUpdate || name.Presence != presenceMissing {
		t.Fatalf("create_missing 折算错误: %+v", name)
	}
	title := mapping.Mapping.FieldMap["title"]
	if title.Presence != presenceExisting || title.WriteMode != "" {
		t.Fatalf("正常配置不应被改写: %+v", title)
	}
	bad := row
	bad.MappingJson = `{bad`
	if _, err = decodeMapping(bad); err == nil {
		t.Fatal("损坏映射 JSON 应报错")
	}
}

// 校验档案解码从字段里实时取档案名并格式化 UTC 更新时间。
func TestDecodeSubjectDerivesNameAndUpdatedAt(t *testing.T) {
	at := gtime.New(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	row := entity.DataSubject{
		Id: "s1", SubjectType: "house", Status: 1, CreatedBy: "u1", UpdatedAt: at,
		AttrsJson: `{"xing_ming":{"type":"text","label":"姓名","value":"张三"},"address":{"type":"text","label":"地址","value":"都会路"}}`,
	}
	subject, err := decodeSubject(row)
	if err != nil {
		t.Fatalf("解码失败: %v", err)
	}
	if subject.ID != "s1" || subject.SubjectType != "house" || subject.Status != 1 {
		t.Fatalf("基础字段不对: %+v", subject)
	}
	if subject.SubjectName != "张三" {
		t.Fatalf("档案名应取姓名/名称字段: %q", subject.SubjectName)
	}
	if subject.UpdatedAt != "2026-01-02T03:04:05.000000Z" {
		t.Fatalf("更新时间格式不对: %q", subject.UpdatedAt)
	}
	if subject.Attrs["address"].Label != "地址" || len(subject.Attrs) != 2 {
		t.Fatalf("属性解码不对: %+v", subject.Attrs)
	}
	bad := row
	bad.AttrsJson = `{bad`
	if _, err = decodeSubject(bad); err == nil {
		t.Fatal("损坏属性 JSON 应报错")
	}
}

// 校验从属性表取档案名时按固定字段键识别姓名、名称，忽略其他字段。
func TestSubjectNameFromAttrsUsesNameFields(t *testing.T) {
	attrs := map[string]Attribute{
		"address":   {Type: "text", Value: raw("上海市闵行区")},
		"xing_ming": {Type: "text", Value: raw("张三")},
		"user_name": {Type: "text", Value: raw("李四")},
	}
	if got := subjectNameFromAttrs(map[string]Attribute{"xing_ming": attrs["xing_ming"]}); got != "张三" {
		t.Fatalf("应取姓名拼音键: %q", got)
	}
	if got := subjectNameFromAttrs(attrs); got != "李四" {
		t.Fatalf("按业务键排序应取 user_name: %q", got)
	}
	if got := subjectNameFromAttrs(map[string]Attribute{"address": attrs["address"]}); got != "" {
		t.Fatalf("没有姓名字段应返回空串: %q", got)
	}
	if got := subjectNameFromAttrs(map[string]Attribute{"name": {Type: "text", Value: raw(nil)}}); got != "" {
		t.Fatalf("姓名字段为 null 应返回空串: %q", got)
	}
}

// 校验姓名业务键识别中文键与常见英文/拼音后缀。
func TestSubjectNameKeyRecognizesCommonNames(t *testing.T) {
	for _, key := range []string{"name", " Name ", "xing_ming", "ming_cheng", "subject_name", "user_name", "community_ming_cheng", "姓名", "名称"} {
		if !subjectNameKey(key) {
			t.Fatalf("%q 应识别为姓名字段", key)
		}
	}
	for _, key := range []string{"", "address", "xing_ming2", "username", "code"} {
		if subjectNameKey(key) {
			t.Fatalf("%q 不应识别为姓名字段", key)
		}
	}
}
