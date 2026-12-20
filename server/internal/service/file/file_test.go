package file

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/model/do"
)

func TestExtOf(t *testing.T) {
	cases := map[string]string{
		"report.PDF":    "pdf",
		"a.tar.gz":      "gz",
		"noext":         "",
		".hidden":       "",
		"x.weird-name!": "weirdname",
	}
	for name, want := range cases {
		if got := extOf(name); got != want {
			t.Fatalf("extOf(%q)=%q, want %q", name, got, want)
		}
	}
}

func TestUnsafeContentType(t *testing.T) {
	for _, value := range []string{"text/html", "text/html; charset=utf-8", "image/svg+xml", "application/xhtml+xml"} {
		if !isUnsafeContentType(value) {
			t.Fatalf("%q 应被判定为不安全", value)
		}
	}
	for _, value := range []string{"image/png", "application/pdf", "text/plain"} {
		if isUnsafeContentType(value) {
			t.Fatalf("%q 不应被判定为不安全", value)
		}
	}
}

func TestObjectKeyShape(t *testing.T) {
	got := storage.ObjectKey("PDF", "abc", mustTime(2026, 12))
	if got != "2026/12/abc.pdf" {
		t.Fatalf("object key=%q", got)
	}
}

func mustTime(year, month int) time.Time {
	return time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
}

func TestPageWithoutStorage(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	fileID := ids.New()
	keyword := "file-test-" + fileID
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: fileID, Bucket: "test-bucket", ObjectKey: "2026/12/" + fileID + ".txt",
		OriginName: keyword + ".txt", Ext: "txt", ContentType: "text/plain", Size: 12,
		FileStatus: FileStatusReady, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入文件记录: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, fileID).Unscoped().Delete()
	})
	result, err := Page(ctx, keyword, 1, 20)
	if err != nil {
		t.Fatalf("文件分页: %v", err)
	}
	if result.Total != 1 || len(result.Items) != 1 || result.Items[0].OriginName != keyword+".txt" {
		t.Fatalf("文件分页不正确: %+v", result)
	}
}

func TestUploadLifecycle(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件上传测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	client, err := storage.Get()
	if err != nil {
		t.Skipf("MinIO 未配置,跳过上传测试: %v", err)
	}
	cfgStorage := client.Config()
	conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", cfgStorage.Endpoint, cfgStorage.Port), time.Second)
	if dialErr != nil {
		t.Skipf("MinIO 不可达,跳过上传测试: %v", dialErr)
	}
	_ = conn.Close()
	ctx := gctx.New()
	actorID := ids.New()
	name := "upload-" + actorID + ".txt"
	body := []byte("hello file module")
	result, err := Presign(ctx, actorID, PresignInput{Name: name, Size: int64(len(body)), Kind: "private"})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().CreatedBy, actorID).Unscoped().Delete()
	})
	if result.Instant || result.UploadURL == "" {
		t.Fatalf("普通上传不应秒传: %+v", result)
	}
	req, _ := http.NewRequest(http.MethodPut, result.UploadURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("直传: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.Fatalf("直传状态: %d", resp.StatusCode)
	}
	row, err := Confirm(ctx, actorID, ConfirmInput{Bucket: result.Bucket, ObjectKey: result.ObjectKey})
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if row.Status != FileStatusReady || row.Size != int64(len(body)) || row.ContentType != "text/plain" {
		t.Fatalf("确认结果不正确: %+v", row)
	}
	list, err := List(ctx, "upload-", nil, 10)
	if err != nil || len(list) == 0 {
		t.Fatalf("list: %+v %v", list, err)
	}
	renamed, err := Rename(ctx, row.Id, "renamed-"+actorID+".txt", actorID)
	if err != nil || renamed.OriginName != "renamed-"+actorID+".txt" {
		t.Fatalf("rename: %+v %v", renamed, err)
	}
	access, err := URL(ctx, row.Id, false)
	if err != nil || access.URL == "" {
		t.Fatalf("url: %+v %v", access, err)
	}
	download, err := URL(ctx, row.Id, true)
	if err != nil || download.URL == "" {
		t.Fatalf("download url: %+v %v", download, err)
	}
	if removed, err := Remove(ctx, []string{row.Id}, actorID); err != nil || removed != 1 {
		t.Fatalf("remove: removed=%d err=%v", removed, err)
	}
}

func TestPresignValidation(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件上传测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	if _, err = storage.Get(); err != nil {
		t.Skipf("MinIO 未配置,跳过上传测试: %v", err)
	}
	ctx := gctx.New()
	actorID := ids.New()
	if _, err = Presign(ctx, actorID, PresignInput{Name: "noextension", Size: 1}); err == nil {
		t.Fatal("无后缀应拒绝")
	}
	if _, err = Presign(ctx, actorID, PresignInput{Name: "big.txt", Size: 21 * 1024 * 1024}); err == nil {
		t.Fatal("超过默认上限应拒绝")
	}
	if _, err = Presign(ctx, actorID, PresignInput{Name: "bad.txt", Size: 1, Hash: strings.Repeat("z", 64)}); err == nil {
		t.Fatal("非法 hash 应拒绝")
	}
}

func TestConfirmRejectsUnsafeContent(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件上传测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	if _, err = storage.Get(); err != nil {
		t.Skipf("MinIO 未配置,跳过上传测试: %v", err)
	}
	ctx := gctx.New()
	actorID := ids.New()
	result, err := Presign(ctx, actorID, PresignInput{Name: "evil.html", Size: 1, Kind: "private"})
	if err != nil {
		t.Fatalf("presign: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().CreatedBy, actorID).Unscoped().Delete()
	})
	req, _ := http.NewRequest(http.MethodPut, result.UploadURL, strings.NewReader("<script>alert(1)</script>"))
	req.Header.Set("Content-Type", "text/html")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("直传: %v", err)
	}
	resp.Body.Close()
	if _, err = Confirm(ctx, actorID, ConfirmInput{Bucket: result.Bucket, ObjectKey: result.ObjectKey}); err == nil {
		t.Fatal("text/html 应被拒绝")
	}
	record, err := dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().CreatedBy, actorID).One()
	if err != nil || record.IsEmpty() || record[dao.SysFile.Columns().FileStatus].Int() != FileStatusDeleted {
		t.Fatalf("拒绝后应标记为已删除: %v %v", record, err)
	}
}

func TestCleanupUnconfirmed(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件清理测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	client, err := storage.Get()
	if err != nil {
		t.Skipf("MinIO 未配置,跳过文件清理测试: %v", err)
	}
	ctx := gctx.New()
	actorID := ids.New()
	fileID := ids.New()
	if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: fileID, Bucket: client.Config().BucketPrivate, ObjectKey: "missing/" + fileID + ".txt",
		OriginName: "stale.txt", Ext: "txt", FileStatus: FileStatusPending, Status: 1,
		CreatedBy: actorID, CreatedAt: gtime.Now().Add(-48 * time.Hour), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入超时文件: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, fileID).Unscoped().Delete()
	})
	removed, err := CleanupUnconfirmed(ctx)
	if err != nil {
		t.Fatalf("清理: %v", err)
	}
	if removed < 1 {
		t.Fatalf("应清理至少 1 个文件,实际 %d", removed)
	}
	record, err := dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, fileID).One()
	if err != nil || record.IsEmpty() || record[dao.SysFile.Columns().FileStatus].Int() != FileStatusDeleted {
		t.Fatalf("清理后状态不正确: %v %v", record, err)
	}
}

func TestConfirmDeduplicatesHash(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过文件去重测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	if _, err = storage.Get(); err != nil {
		t.Skipf("MinIO 未配置,跳过文件去重测试: %v", err)
	}
	ctx := gctx.New()
	actorID := ids.New()
	body := []byte("duplicate-content")
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().CreatedBy, actorID).Unscoped().Delete()
	})
	upload := func(name string, withHash bool) *Row {
		input := PresignInput{Name: name, Size: int64(len(body)), Kind: "private"}
		if withHash {
			input.Hash = hash
		}
		ticket, err := Presign(ctx, actorID, input)
		if err != nil {
			t.Fatalf("presign %s: %v", name, err)
		}
		req, _ := http.NewRequest(http.MethodPut, ticket.UploadURL, bytes.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("直传 %s: %v", name, err)
		}
		resp.Body.Close()
		row, err := Confirm(ctx, actorID, ConfirmInput{Bucket: ticket.Bucket, ObjectKey: ticket.ObjectKey, Hash: hash})
		if err != nil {
			t.Fatalf("confirm %s: %v", name, err)
		}
		return row
	}
	first := upload("first.txt", true)
	second := upload("second.txt", false)
	if first.Id != second.Id {
		t.Fatalf("同 hash 应复用同一记录: %s %s", first.Id, second.Id)
	}
	cols := dao.SysFile.Columns()
	count, err := dao.SysFile.Ctx(ctx).Where(cols.CreatedBy, actorID).Where(cols.FileStatus, FileStatusReady).Count()
	if err != nil || count != 1 {
		t.Fatalf("库中应只剩一条正常记录: count=%d err=%v", count, err)
	}
}

func TestCleanupUnreferencedImages(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过图片清理测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	client, err := storage.Get()
	if err != nil {
		t.Skipf("MinIO 未配置,跳过图片清理测试: %v", err)
	}
	ctx := gctx.New()
	actorID := ids.New()
	old := gtime.Now().Add(-31 * 24 * time.Hour)
	unreferencedID := ids.New()
	referencedID := ids.New()
	refID := ids.New()
	taskID := ids.New()
	for _, id := range []string{unreferencedID, referencedID} {
		if _, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
			Id: id, Bucket: client.Config().BucketPrivate, ObjectKey: "missing/" + id + ".png",
			OriginName: "old-image.png", Ext: "png", ContentType: "image/png", Size: 10,
			FileStatus: FileStatusReady, Status: 1, CreatedBy: actorID,
			CreatedAt: old, UpdatedAt: old,
		}).Insert(); err != nil {
			t.Fatalf("插入旧图片: %v", err)
		}
	}
	if _, err = dao.TcAttachmentRef.Ctx(ctx).Data(do.TcAttachmentRef{
		Id: refID, TaskId: taskID, SourceType: "task", SourceId: taskID,
		FileId: referencedID, Status: 1, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert(); err != nil {
		t.Fatalf("插入引用: %v", err)
	}
	t.Cleanup(func() {
		_, _ = dao.SysFile.Ctx(ctx).WhereIn(dao.SysFile.Columns().Id, []string{unreferencedID, referencedID}).Unscoped().Delete()
		_, _ = dao.TcAttachmentRef.Ctx(ctx).Where(dao.TcAttachmentRef.Columns().Id, refID).Unscoped().Delete()
	})
	removed, err := cleanupUnreferencedImagesBefore(ctx, time.Now().Add(-unreferencedImageTTL), []string{unreferencedID, referencedID})
	if err != nil {
		t.Fatalf("清理未引用图片: %v", err)
	}
	if removed != 1 {
		t.Fatalf("应清理 1 张未引用图片,实际 %d", removed)
	}
	removedRow, err := dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, unreferencedID).One()
	if err != nil || removedRow[dao.SysFile.Columns().FileStatus].Int() != FileStatusDeleted {
		t.Fatalf("未引用图片应标记删除: %v %v", removedRow, err)
	}
	keptRow, err := dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, referencedID).One()
	if err != nil || keptRow[dao.SysFile.Columns().FileStatus].Int() != FileStatusReady {
		t.Fatalf("仍被引用的图片不能删除: %v %v", keptRow, err)
	}
}
