package notice

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/api/v1"
	noticesvc "stacktpl/server/internal/service/notice"
)

func TestNoticeMappers(t *testing.T) {
	now := gtime.NewFromTime(gtime.Now().Time)
	body, path, name, message := "正文", "/notices", "张三", "错误"
	row := noticesvc.Row{Id: "n1", Title: "标题", Body: &body, Path: &path, Level: "info", Read: true, CreateTime: now}
	list, err := toNoticeList(&noticesvc.ListResult{Items: []noticesvc.Row{row}, Unread: 2})
	if err != nil {
		t.Fatalf("toNoticeList: %v", err)
	}
	wantList := &v1.ListNoticesRes{Items: []v1.NoticeItem{{
		Id: row.Id, Title: row.Title, Body: row.Body, Path: row.Path, Level: row.Level, Read: row.Read, CreateTime: row.CreateTime,
	}}, Unread: 2}
	if !reflect.DeepEqual(list, wantList) {
		t.Fatalf("toNoticeList 不一致:\n got=%+v\nwant=%+v", list, wantList)
	}
	empty, err := toNoticeList(&noticesvc.ListResult{})
	if err != nil || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("空列表应为 []: %#v %v", empty, err)
	}
	delivery := noticesvc.DeliveryRow{
		Id: "d1", Title: "标题", RecipientName: &name, Channel: "email", Status: "sent",
		Attempts: 2, Error: &message, CreatedAt: now,
	}
	deliveries, err := toNoticeDeliveryItems([]noticesvc.DeliveryRow{delivery})
	if err != nil || !reflect.DeepEqual(deliveries, []v1.NoticeDeliveryItem{{
		Id: delivery.Id, Title: delivery.Title, RecipientName: delivery.RecipientName,
		Channel: delivery.Channel, Status: delivery.Status, Attempts: delivery.Attempts,
		Error: delivery.Error, CreatedAt: delivery.CreatedAt,
	}}) {
		t.Fatalf("toNoticeDeliveryItems: %+v %v", deliveries, err)
	}
	attempt := noticesvc.AttemptRow{
		Id: "a1", Number: 1, Status: "failed", Provider: &name, Error: &message, StartedAt: now, FinishedAt: now,
	}
	attempts, err := toNoticeAttemptItems([]noticesvc.AttemptRow{attempt})
	if err != nil || len(attempts) != 1 || !reflect.DeepEqual(attempts[0], v1.NoticeAttemptItem{
		Id: attempt.Id, Number: attempt.Number, Status: attempt.Status, Provider: attempt.Provider,
		Error: attempt.Error, StartedAt: attempt.StartedAt, FinishedAt: attempt.FinishedAt,
	}) {
		t.Fatalf("toNoticeAttemptItems: %+v %v", attempts, err)
	}
}

// 通知列表映射对 nil 结果返回空条目切片而不是 panic
func TestNoticeListHandlesNilResult(t *testing.T) {
	list, err := toNoticeList(nil)
	if err != nil {
		t.Fatalf("toNoticeList(nil): %v", err)
	}
	if list == nil || list.Items == nil || len(list.Items) != 0 || list.Unread != 0 {
		t.Fatalf("nil 结果应返回空列表: %#v", list)
	}
	deliveries, err := toNoticeDeliveryItems(nil)
	if err != nil || deliveries == nil || len(deliveries) != 0 {
		t.Fatalf("空投递记录应返回空切片: %#v %v", deliveries, err)
	}
	attemptRows, err := toNoticeAttemptItems(nil)
	if err != nil || attemptRows == nil || len(attemptRows) != 0 {
		t.Fatalf("空尝试记录应返回空切片: %#v %v", attemptRows, err)
	}
}
