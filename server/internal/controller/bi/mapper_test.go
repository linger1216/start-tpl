package bi

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/api/v1"
	bimodel "stacktpl/server/internal/model/bi"
	service "stacktpl/server/internal/service/bi"
)

func TestBiRowConverters(t *testing.T) {
	created := gtime.New(time.Date(2026, 2, 3, 4, 5, 6, 0, time.FixedZone("CST", 8*3600)))
	updated := gtime.New(time.Date(2026, 2, 4, 5, 6, 7, 0, time.UTC))
	meta := service.ResourceMeta{
		ID: "res-1", Name: "资源", Description: "说明", Share: 1, Status: 1,
		CreatedBy: "u1", UpdatedBy: "u2", CreatedAt: created, UpdatedAt: updated,
		CreatedByName: "张三", CanManage: true,
	}

	metricRow := biMetricRow(service.Metric{ResourceMeta: meta, Config: bimodel.MetricConfig{DataSourceID: "ds-1"}})
	if metricRow.Id != "res-1" || metricRow.Name != "资源" || metricRow.Description != "说明" ||
		metricRow.Share != 1 || metricRow.Status != 1 || metricRow.CreatedByName != "张三" ||
		!metricRow.CanManage || metricRow.Config.DataSourceID != "ds-1" {
		t.Fatalf("指标行映射不符: %+v", metricRow)
	}
	if metricRow.CreatedBy == nil || *metricRow.CreatedBy != "u1" || metricRow.UpdatedBy == nil || *metricRow.UpdatedBy != "u2" {
		t.Fatalf("审计人映射不符: %+v", metricRow.CommonDto)
	}
	if metricRow.CreatedAt == nil || *metricRow.CreatedAt != "2026-02-02T20:05:06Z" ||
		metricRow.UpdatedAt == nil || *metricRow.UpdatedAt != "2026-02-04T05:06:07Z" {
		t.Fatalf("时间应转 UTC RFC3339: created=%v updated=%v", metricRow.CreatedAt, metricRow.UpdatedAt)
	}

	emptyMeta := service.ResourceMeta{ID: "res-2", Status: 0}
	groupRow := biGroupMappingRow(service.GroupMapping{ResourceMeta: emptyMeta, Config: []bimodel.GroupMappingRow{{Source: "a", Target: "b"}}})
	if groupRow.Id != "res-2" || len(groupRow.Config) != 1 || groupRow.Config[0].Target != "b" {
		t.Fatalf("分组映射行转换不符: %+v", groupRow)
	}
	filterRow := biFilterRow(service.Filter{ResourceMeta: emptyMeta, Config: bimodel.FilterConfig{MainTableName: "t"}})
	if filterRow.Id != "res-2" || filterRow.Config.MainTableName != "t" {
		t.Fatalf("筛选行转换不符: %+v", filterRow)
	}
	sheetRow := biSheetRow(service.Sheet{ResourceMeta: emptyMeta, Config: bimodel.SheetConfig{Appearance: map[string]any{"theme": "light"}}})
	if sheetRow.Id != "res-2" || sheetRow.Config.Appearance["theme"] != "light" {
		t.Fatalf("报表行转换不符: %+v", sheetRow)
	}
	reportRow := biReportRow(service.Report{ResourceMeta: emptyMeta, Config: bimodel.ReportConfig{Canvas: "grid"}})
	if reportRow.Id != "res-2" || reportRow.Config.Canvas != "grid" {
		t.Fatalf("报告行转换不符: %+v", reportRow)
	}
	for _, dto := range []v1.CommonDto{groupRow.CommonDto, filterRow.CommonDto, sheetRow.CommonDto, reportRow.CommonDto} {
		if dto.CreatedBy != nil || dto.UpdatedBy != nil || dto.CreatedAt != nil || dto.UpdatedAt != nil {
			t.Fatalf("空审计字段应保持 nil: %+v", dto)
		}
	}

	dsRow := biDataSourceRow(service.DataSource{
		ResourceMeta: meta, SourceType: "mysql", RefID: "ref-1", RefName: "业务库",
		Connection: bimodel.Connection{Host: "db", Port: 3306, Database: "app", Username: "root"},
	})
	if dsRow.Id != "res-1" || dsRow.SourceType != "mysql" || dsRow.RefID != "ref-1" || dsRow.RefName != "业务库" ||
		dsRow.Connection.Host != "db" || dsRow.Connection.Port != 3306 || dsRow.CreatedByName != "张三" || !dsRow.CanManage {
		t.Fatalf("数据源行转换不符: %+v", dsRow)
	}
}

func TestBiCommentItemNested(t *testing.T) {
	created := gtime.New(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	item := service.Comment{
		ID: "c1", TargetType: "share", TargetID: "s1", UserID: "u1", Content: "根评论",
		ParentID: "", CreatedAt: created, User: service.UserBrief{ID: "u1", Name: "甲", Email: "a@example.com"},
		Mentions: []service.CommentMention{{
			ID: "m1", UserID: "u2", User: service.UserBrief{ID: "u2", Name: "乙", Email: "b@example.com"},
		}},
		Replies: []service.Comment{{
			ID: "c2", TargetType: "share", TargetID: "s1", UserID: "u2", Content: "回复",
			ParentID: "c1", UpdatedAt: created, User: service.UserBrief{ID: "u2", Name: "乙"},
		}},
	}
	row := biCommentItem(item)
	if row.Id != "c1" || row.ParentId != nil || row.CreatedAt == nil || *row.CreatedAt != "2026-03-01T00:00:00Z" ||
		row.UpdatedAt != nil || row.User.Name != "甲" || len(row.Mentions) != 1 || row.Mentions[0].Id != "m1" ||
		row.Mentions[0].User.Email != "b@example.com" || len(row.Replies) != 1 {
		t.Fatalf("根评论转换不符: %+v", row)
	}
	reply := row.Replies[0]
	if reply.Id != "c2" || reply.ParentId == nil || *reply.ParentId != "c1" || reply.UpdatedAt == nil ||
		*reply.UpdatedAt != "2026-03-01T00:00:00Z" || reply.CreatedAt != nil || reply.Mentions == nil || len(reply.Mentions) != 0 ||
		reply.Replies == nil || len(reply.Replies) != 0 {
		t.Fatalf("回复转换不符: %+v", reply)
	}
}

func TestBiUserBriefPointerAndShareRow(t *testing.T) {
	if got := biUserBriefPointer(nil); got != nil {
		t.Fatalf("nil 用户应返回 nil: %+v", got)
	}
	brief := &service.UserBrief{ID: "u2", Name: "乙", Email: "b@example.com"}
	got := biUserBriefPointer(brief)
	if got == nil || got.Id != "u2" || got.Name != "乙" || got.Email != "b@example.com" {
		t.Fatalf("用户简要映射不符: %+v", got)
	}

	created := gtime.New(time.Date(2026, 3, 2, 8, 0, 0, 0, time.FixedZone("CST", 8*3600)))
	row := biShareRow(service.Share{
		ID: "sh-1", TargetType: "metric", TargetID: "m-1", TargetName: "指标",
		FromUser: &service.UserBrief{ID: "u1", Name: "甲"}, ToUser: nil,
		Permission: "view", ParentShareID: "", ChildCount: 2, CreatedAt: created,
	})
	if row.Id != "sh-1" || row.TargetType != "metric" || row.TargetId != "m-1" || row.TargetName != "指标" ||
		row.FromUser == nil || row.FromUser.Id != "u1" || row.ToUser != nil || row.Permission != "view" ||
		row.ParentShareId != nil || row.ChildCount != 2 || row.CreatedAt == nil || *row.CreatedAt != "2026-03-02T00:00:00Z" {
		t.Fatalf("分享行转换不符: %+v", row)
	}
	row = biShareRow(service.Share{ID: "sh-2", ParentShareID: "sh-1", ToUser: brief})
	if row.ParentShareId == nil || *row.ParentShareId != "sh-1" || row.ToUser == nil || row.ToUser.Id != "u2" {
		t.Fatalf("分享父级与接收人映射不符: %+v", row)
	}
}

func TestBiListFilterMapping(t *testing.T) {
	status := 1
	req := v1.BiListQuery{Page: 2, PageSize: 50, Keyword: "  关键字  ", Status: &status}
	filter := biListFilter(req, "owned")
	if filter.Page != 2 || filter.PageSize != 50 || filter.Keyword != "  关键字  " ||
		filter.Status == nil || *filter.Status != 1 || filter.Scope != "owned" {
		t.Fatalf("列表过滤参数映射不符: %+v", filter)
	}
	empty := biListFilter(v1.BiListQuery{}, "")
	if empty.Page != 0 || empty.PageSize != 0 || empty.Keyword != "" || empty.Status != nil || empty.Scope != "" {
		t.Fatalf("空列表参数映射不符: %+v", empty)
	}
}

func TestBiConnectionFromInput(t *testing.T) {
	if got := biConnectionFromInput(nil); got != (bimodel.Connection{}) {
		t.Fatalf("nil 输入应返回空连接: %+v", got)
	}
	input := &v1.BiDataSourceConnectionInput{
		Host: "127.0.0.1", Port: 3306, Database: "app", Username: "user", Password: "secret",
	}
	got := biConnectionFromInput(input)
	want := bimodel.Connection{Host: "127.0.0.1", Port: 3306, Database: "app", Username: "user", Password: "secret"}
	if got != want {
		t.Fatalf("连接配置转换不符: got=%+v want=%+v", got, want)
	}
}
