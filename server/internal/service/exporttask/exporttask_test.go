package exporttask

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/xuri/excelize/v2"
	"stacktpl/server/internal/library/ids"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/library/storage"
)

type fakeStore struct {
	bucket     string
	putErr     error
	presignErr error
	removeErr  error
	keys       []string
	removed    []string
}

func (f *fakeStore) Bucket() string { return f.bucket }

func (f *fakeStore) Put(_ context.Context, key string, data []byte) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.keys = append(f.keys, key)
	return nil
}

func (f *fakeStore) PresignGet(_ context.Context, key, fileName string) (string, error) {
	if f.presignErr != nil {
		return "", f.presignErr
	}
	return "https://example.test/" + key + "?name=" + fileName, nil
}

func (f *fakeStore) Remove(_ context.Context, key string) error {
	if f.removeErr != nil {
		return f.removeErr
	}
	f.removed = append(f.removed, key)
	return nil
}

func setupDB(t *testing.T) context.Context {
	t.Helper()
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL，跳过导出任务集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	return context.Background()
}

func stubStore(t *testing.T, store objectStore) {
	t.Helper()
	original := getStore
	getStore = func() (objectStore, error) { return store, nil }
	t.Cleanup(func() { getStore = original })
}

func TestCreateValidation(t *testing.T) {
	ctx := setupDB(t)
	if _, err := Create(ctx, "tester", CreateInput{Name: "  ", Resource: "users"}); err == nil {
		t.Fatal("空任务名应报错")
	}
	if _, err := Create(ctx, "tester", CreateInput{Name: "任务", Resource: "bad"}); err == nil {
		t.Fatal("不支持的资源应报错")
	}
}

func TestCreateSuccessAndLifecycle(t *testing.T) {
	ctx := setupDB(t)
	store := &fakeStore{bucket: "exports", removeErr: errors.New("ignore remove failure")}
	stubStore(t, store)
	row, err := Create(ctx, "tester", CreateInput{Name: "集成测试导出", Resource: "users", Filters: map[string]string{"a": "b"}})
	if err != nil || row.Id == "" {
		t.Fatalf("创建导出任务: %+v %v", row, err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_export_task WHERE id = ?", row.Id)
	})
	if row.TaskStatus != StatusSuccess || row.FileName == "" || row.Bucket != "exports" || len(store.keys) != 1 {
		t.Fatalf("同步导出应直接成功: %+v keys=%v", row, store.keys)
	}
	got, err := Get(ctx, row.Id)
	if err != nil || got.Id != row.Id {
		t.Fatalf("读取任务: %+v %v", got, err)
	}
	url, name, err := Download(ctx, row.Id)
	if err != nil || !strings.Contains(url, "example.test") || name != row.FileName {
		t.Fatalf("下载任务: url=%q name=%q err=%v", url, name, err)
	}
	rows, total, err := Page(ctx, "集成测试", 1, 10)
	if err != nil || total != 1 || len(rows) != 1 {
		t.Fatalf("分页/关键字: total=%d rows=%d err=%v", total, len(rows), err)
	}
	rows, total, err = Page(ctx, "", 0, 0)
	if err != nil || total < 1 || len(rows) == 0 {
		t.Fatalf("默认分页: total=%d rows=%d err=%v", total, len(rows), err)
	}
	if err = Remove(ctx, row.Id); err != nil {
		t.Fatalf("删除任务: %v", err)
	}
	if _, err = Get(ctx, row.Id); err == nil {
		t.Fatal("删除后不应可读")
	}
	if err = Remove(ctx, row.Id); err == nil {
		t.Fatal("重复删除应报错")
	}
}

func TestCreateStoreFailure(t *testing.T) {
	ctx := setupDB(t)
	stubStore(t, &fakeStore{bucket: "exports", putErr: errors.New("对象存储不可用")})
	row, err := Create(ctx, "tester", CreateInput{Name: "存储失败任务", Resource: "dicts"})
	if err != nil || row.TaskStatus != StatusFailed || !strings.Contains(row.ErrorMessage, "对象存储不可用") {
		t.Fatalf("存储失败应落 failed 任务: %+v %v", row, err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_export_task WHERE id = ?", row.Id)
	})
	if _, _, err = Download(ctx, row.Id); err == nil {
		t.Fatal("失败任务不应可下载")
	}
	if err = Remove(ctx, row.Id); err != nil {
		t.Fatalf("失败任务也应可删除: %v", err)
	}
}

func TestCreateBuilderFailure(t *testing.T) {
	ctx := setupDB(t)
	stubStore(t, &fakeStore{bucket: "exports"})
	row, err := Create(ctx, "tester", CreateInput{
		Name: "筛选条件错误", Resource: "logs", Filters: map[string]string{"startTime": "bad-time"},
	})
	if err != nil || row.TaskStatus != StatusFailed || !strings.Contains(row.ErrorMessage, "时间格式不正确") {
		t.Fatalf("构建失败应落 failed 任务: %+v %v", row, err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_export_task WHERE id = ?", row.Id)
	})
}

func TestDownloadStoreErrorAndMissing(t *testing.T) {
	ctx := setupDB(t)
	store := &fakeStore{bucket: "exports", presignErr: errors.New("签名失败")}
	stubStore(t, store)
	row, err := Create(ctx, "tester", CreateInput{Name: "下载失败任务", Resource: "dicts"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_export_task WHERE id = ?", row.Id)
	})
	if _, _, err = Download(ctx, row.Id); err == nil {
		t.Fatal("预签名失败应返回错误")
	}
	if _, _, err = Download(ctx, "missing"); err == nil {
		t.Fatal("不存在的任务应报错")
	}
	if _, err = Get(ctx, "missing"); err == nil {
		t.Fatal("Get 不存在任务应报错")
	}
}

func TestWorkbookBuilders(t *testing.T) {
	ctx := setupDB(t)
	for _, resource := range []string{"users", "dicts", "logs", "notice_templates"} {
		data, fileName, err := buildWorkbook(ctx, &Row{Name: "测试导出", Resource: resource, Filters: "{}"})
		if err != nil || len(data) == 0 || fileName == "" || data[0] != 'P' || data[1] != 'K' {
			t.Fatalf("buildWorkbook(%s): len=%d name=%q err=%v", resource, len(data), fileName, err)
		}
	}
	if _, _, err := buildWorkbook(ctx, &Row{Name: "非法", Resource: "bad", Filters: "{}"}); err == nil {
		t.Fatal("不支持的资源应报错")
	}
	data, _, err := buildWorkbook(ctx, &Row{Name: "日志筛选", Resource: "logs", Filters: `{"status":"1","keyword":"测试"}`})
	if err != nil || len(data) == 0 {
		t.Fatalf("日志筛选导出失败: %v", err)
	}
	data, _, err = buildWorkbook(ctx, &Row{Name: "日志失败", Resource: "logs", Filters: `{"status":"0"}`})
	if err != nil || len(data) == 0 {
		t.Fatalf("日志失败筛选导出失败: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"keyword": "x"})
	if len(raw) == 0 {
		t.Fatal("json marshal 失败")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("你好世界", 2); got != "你好" {
		t.Fatalf("truncate 中文: %q", got)
	}
	if got := truncate("abc", 5); got != "abc" {
		t.Fatalf("truncate 短文本: %q", got)
	}
	_ = gctx.New()
}

func TestStorageAdapterWhenAvailable(t *testing.T) {
	client, err := storage.Get()
	if err != nil {
		t.Skip("未配置对象存储，跳过 MinIO 适配器测试")
	}
	_ = client
	store, err := getStore()
	if err != nil {
		t.Fatalf("getStore: %v", err)
	}
	if store.Bucket() == "" {
		t.Fatal("私有桶名不应为空")
	}
	key := "test/exporttask-adapter-" + gctx.CtxId(gctx.New()) + ".xlsx"
	ctx := context.Background()
	if err = store.Put(ctx, key, []byte("x")); err != nil {
		t.Fatalf("Put: %v", err)
	}
	t.Cleanup(func() { _ = store.Remove(ctx, key) })
	url, err := store.PresignGet(ctx, key, "a.xlsx")
	if err != nil || url == "" {
		t.Fatalf("PresignGet: %q %v", url, err)
	}
	if err = store.Remove(ctx, key); err != nil {
		t.Fatalf("Remove: %v", err)
	}
}

func TestErrorBranches(t *testing.T) {
	ctx := setupDB(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := Get(canceled, "x"); err == nil {
		t.Fatal("取消的 context 应触发 Get 错误")
	}
	if _, _, err := Page(canceled, "", 1, 10); err == nil {
		t.Fatal("取消的 context 应触发 Page 错误")
	}
	if _, _, err := Download(canceled, "x"); err == nil {
		t.Fatal("取消的 context 应触发 Download 错误")
	}
	// Create 在构建/写入阶段会因 context 失败返回错误。
	stubStore(t, &fakeStore{bucket: "exports"})
	var err error
	if _, err = Create(canceled, "tester", CreateInput{Name: "取消任务", Resource: "users"}); err == nil {
		t.Fatal("取消 context 的 Create 应返回错误")
	}
	if _, err = buildUsersSheet(canceled, nil); err == nil {
		t.Fatal("取消 context 的导出查询应返回错误")
	}

	row, err := Create(ctx, "tester", CreateInput{Name: "下载适配器错误", Resource: "users"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = g.DB().Exec(ctx, "DELETE FROM sys_export_task WHERE id = ?", row.Id)
	})
	original := getStore
	getStore = func() (objectStore, error) { return nil, errors.New("store down") }
	t.Cleanup(func() { getStore = original })
	if _, _, err = Download(ctx, row.Id); err == nil {
		t.Fatal("getStore 错误应返回错误")
	}
	originalStorage := storageGet
	storageGet = func() (*storage.Client, error) { return nil, errors.New("storage config missing") }
	t.Cleanup(func() { storageGet = originalStorage })
	if _, err = getStore(); err == nil {
		t.Fatal("storage.Get 失败应透传错误")
	}
}

func TestAddSheet(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()
	if err := addSheet(book, "数据", []string{"A"}, [][]any{{"1"}}); err != nil {
		t.Fatal(err)
	}
	if err := addSheet(book, "bad/name", []string{"A"}, nil); err == nil {
		t.Fatal("非法 Sheet 名应报错")
	}
}

func TestGetStoreConfigError(t *testing.T) {
	original := storageGet
	storageGet = func() (*storage.Client, error) { return nil, errors.New("missing minio env") }
	t.Cleanup(func() { storageGet = original })
	if _, err := getStore(); err == nil {
		t.Fatal("storage.Get 失败应返回错误")
	}
}

func TestBuildLogsSheetMultiplePages(t *testing.T) {
	ctx := setupDB(t)
	path := "test.export.logs." + gctx.CtxId(gctx.New())
	for i := 0; i < 100; i++ {
		if _, err := g.DB().Exec(ctx,
			"INSERT INTO sys_log (id, path, label, status, created_at) VALUES (?, ?, ?, 1, NOW())",
			ids.New(), path, "批量导出"); err != nil {
			t.Fatalf("插入日志: %v", err)
		}
	}
	t.Cleanup(func() { _, _ = g.DB().Exec(ctx, "DELETE FROM sys_log WHERE path = ?", path) })
	sheet, err := buildLogsSheet(ctx, map[string]string{"path": path})
	if err != nil || len(sheet.rows) != 100 {
		t.Fatalf("多页日志导出: rows=%d err=%v", len(sheet.rows), err)
	}
}
