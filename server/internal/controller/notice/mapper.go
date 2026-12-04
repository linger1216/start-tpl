package notice

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	noticesvc "stacktpl/server/internal/service/notice"
)

func toNoticeList(result *noticesvc.ListResult) (*v1.ListNoticesRes, error) {
	if result == nil {
		return &v1.ListNoticesRes{Items: []v1.NoticeItem{}}, nil
	}
	items, err := convert.MapStructs[v1.NoticeItem](result.Items)
	if err != nil {
		return nil, err
	}
	return &v1.ListNoticesRes{Items: items, Unread: result.Unread}, nil
}

func toNoticeDeliveryItems(rows []noticesvc.DeliveryRow) ([]v1.NoticeDeliveryItem, error) {
	return convert.MapStructs[v1.NoticeDeliveryItem](rows)
}

func toNoticeAttemptItems(rows []noticesvc.AttemptRow) ([]v1.NoticeAttemptItem, error) {
	return convert.MapStructs[v1.NoticeAttemptItem](rows)
}
