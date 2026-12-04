package file

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/api/v1"
	filesvc "stacktpl/server/internal/service/file"
)

func TestFileMappers(t *testing.T) {
	now := gtime.NewFromTime(gtime.Now().Time)
	thumb := "https://cdn.example/thumb.png"
	row := filesvc.Row{
		Id: "id-1", Bucket: "bucket", ObjectKey: "2026/12/id.txt", OriginName: "a.txt",
		Ext: "txt", ContentType: "text/plain", Size: 12, Hash: "hash", Status: 1,
		ThumbURL: &thumb, CreatedAt: now, UpdatedAt: now,
	}
	item, err := toFileItem(row)
	if err != nil {
		t.Fatalf("toFileItem: %v", err)
	}
	want := v1.FileItem{
		Id: row.Id, Bucket: row.Bucket, ObjectKey: row.ObjectKey, OriginName: row.OriginName,
		Ext: row.Ext, ContentType: row.ContentType, Size: row.Size, Hash: row.Hash,
		Status: row.Status, ThumbURL: row.ThumbURL, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if !reflect.DeepEqual(item, want) {
		t.Fatalf("toFileItem 不一致:\n got=%+v\nwant=%+v", item, want)
	}
	items, err := toFileItems([]filesvc.Row{row})
	if err != nil || !reflect.DeepEqual(items, []v1.FileItem{want}) {
		t.Fatalf("toFileItems: %+v %v", items, err)
	}
	empty, err := toFileItems(nil)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("空列表应为 []: %#v %v", empty, err)
	}
	stats, err := toFileStats(filesvc.Stats{Total: 2, Ready: 1, Size: 99})
	if err != nil || stats != (v1.FileStats{Total: 2, Ready: 1, Size: 99}) {
		t.Fatalf("toFileStats: %+v %v", stats, err)
	}
	presign, err := toFilePresign(&filesvc.PresignResult{
		Instant: true, Bucket: "bucket", ObjectKey: "key", ExpiresIn: 10, File: &row,
	})
	if err != nil || presign == nil || presign.File == nil || !reflect.DeepEqual(*presign.File, item) {
		t.Fatalf("toFilePresign: %+v %v", presign, err)
	}
	url, err := toFileURL(&filesvc.URLResult{URL: "https://x", OriginName: "a.txt", ContentType: "text/plain", IsPublic: true})
	if err != nil || url == nil || url.URL != "https://x" || !url.IsPublic {
		t.Fatalf("toFileURL: %+v %v", url, err)
	}
	if ptr, err := toFileItemPtr(nil); err != nil || ptr != nil {
		t.Fatalf("nil 指针应保持 nil: %+v %v", ptr, err)
	}
}
