package datasystem

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"stacktpl/server/api/v1"
	service "stacktpl/server/internal/service/datasystem"
)

// 校验档案字段筛选参数解析会清洗首尾空白并复用服务层校验。
func TestParseSubjectFieldFiltersCleansAndValidates(t *testing.T) {
	if filters, err := parseSubjectFieldFilters("   "); err != nil || filters != nil {
		t.Fatalf("空参数应返回 nil: %v %v", filters, err)
	}
	filters, err := parseSubjectFieldFilters(`[]`)
	if err != nil || len(filters) != 0 {
		t.Fatalf("空数组应通过: %v %v", filters, err)
	}
	filters, err = parseSubjectFieldFilters(`[{"field":" 电话 ","type":" text ","value":"138"}]`)
	if err != nil || len(filters) != 1 || filters[0].Field != "电话" || filters[0].Type != "text" || filters[0].Value != "138" {
		t.Fatalf("筛选参数清洗错误: %+v %v", filters, err)
	}
	if _, err = parseSubjectFieldFilters(`{bad`); err == nil || !strings.Contains(err.Error(), "字段筛选参数无效") {
		t.Fatalf("非法 JSON 应报错: %v", err)
	}
	if _, err = parseSubjectFieldFilters(`[{"field":"电话","type":"blob","value":"138"}]`); err == nil || !strings.Contains(err.Error(), "筛选类型无效") {
		t.Fatalf("非法筛选类型应报错: %v", err)
	}
	tooMany := make([]service.SubjectFieldFilter, maxSubjectFieldFiltersForTest())
	for index := range tooMany {
		tooMany[index] = service.SubjectFieldFilter{Field: "电话", Type: "text", Value: "138"}
	}
	encoded, err := json.Marshal(tooMany)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parseSubjectFieldFilters(string(encoded)); err == nil || !strings.Contains(err.Error(), "最多 20 个") {
		t.Fatalf("筛选数量超限应报错: %v", err)
	}
}

func maxSubjectFieldFiltersForTest() int { return 21 }

// 校验请求未传状态时默认启用，显式状态按传入值保存。
func TestInputStatusDefaultsToOneWhenOmitted(t *testing.T) {
	if got := inputStatus(nil); got != 1 {
		t.Fatalf("未传状态应默认 1: %d", got)
	}
	zero, one := 0, 1
	if got := inputStatus(&zero); got != 0 {
		t.Fatalf("显式 0 应保持: %d", got)
	}
	if got := inputStatus(&one); got != 1 {
		t.Fatalf("显式 1 应保持: %d", got)
	}
}

// 校验批量删除 ID 列表清洗空白、排序去重并拒绝空 ID、超长 ID 与超过 100 条。
func TestDataRemoveIDsTrimsDedupesAndValidates(t *testing.T) {
	ids, err := dataRemoveIDs(" b , a ,a, c ")
	if err != nil || strings.Join(ids, ",") != "a,b,c" {
		t.Fatalf("ID 清洗去重错误: %#v %v", ids, err)
	}
	if _, err = dataRemoveIDs("a,,b"); err == nil || !strings.Contains(err.Error(), "ID 列表无效") {
		t.Fatalf("空 ID 应报错: %v", err)
	}
	if _, err = dataRemoveIDs(strings.Repeat("x", 37)); err == nil || !strings.Contains(err.Error(), "ID 列表无效") {
		t.Fatalf("超长 ID 应报错: %v", err)
	}
	many := make([]string, 0, 101)
	for index := 0; index < 101; index++ {
		many = append(many, fmt.Sprintf("id%03d", index))
	}
	if _, err = dataRemoveIDs(strings.Join(many, ",")); err == nil || !strings.Contains(err.Error(), "一次最多删除 100 条记录") {
		t.Fatalf("超过 100 条应报错: %v", err)
	}
	if ids, err = dataRemoveIDs(strings.Join(many[:100], ",")); err != nil || len(ids) != 100 {
		t.Fatalf("100 条应合法: len=%d err=%v", len(ids), err)
	}
}

// 校验删除影响目标到页面路径的映射，未知目标兜底到档案页面。
func TestDataImpactPathMapsTargetToPagePath(t *testing.T) {
	cases := map[string]string{
		"data_source":       sourcePath,
		"data_pipeline":     pipelinePath,
		"data_mapping":      mappingPath,
		"data_raw":          rawPath,
		"data_subject":      subjectPath,
		"data_subject_type": subjectPath,
		"unknown":           subjectPath,
	}
	for target, want := range cases {
		if got := dataImpactPath(target); got != want {
			t.Fatalf("dataImpactPath(%q)=%q, want %q", target, got, want)
		}
	}
}

// 校验列表请求过滤条件搬运分页、关键字、状态以及父级与主体类型。
func TestDataListFilterCarriesPageAndParents(t *testing.T) {
	status := 0
	request := v1.DataPageReq{Page: 2, PageSize: 50, Keyword: " 关键字 ", Status: &status}
	filter := dataListFilter(request, "parent-1", "house")
	if filter.Page != 2 || filter.PageSize != 50 || filter.Keyword != " 关键字 " || filter.ParentID != "parent-1" || filter.SubjectType != "house" {
		t.Fatalf("列表条件搬运错误: %+v", filter)
	}
	if filter.Status == nil || *filter.Status != 0 {
		t.Fatalf("状态指针未搬运: %#v", filter.Status)
	}
}
