// Package exporttask 异步生成导出文件并登记到导出任务中心。
package exporttask

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/xuri/excelize/v2"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/storage"
	logsvc "stacktpl/server/internal/service/log"
)

const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

type Row struct {
	Id           string
	Name         string
	Resource     string
	Filters      string
	FileName     string
	Bucket       string
	ObjectKey    string
	FileSize     int64
	TaskStatus   string
	ErrorMessage string
	CreatedAt    *gtime.Time
	UpdatedAt    *gtime.Time
}

type CreateInput struct {
	Name     string
	Resource string
	Filters  map[string]string
}

// objectStore 抽象对象存储，生产走 MinIO，测试可用内存实现。
type objectStore interface {
	Bucket() string
	Put(ctx context.Context, key string, data []byte) error
	PresignGet(ctx context.Context, key, fileName string) (string, error)
	Remove(ctx context.Context, key string) error
}

type minioStore struct{ client *storage.Client }

func (s minioStore) Bucket() string { return s.client.Config().BucketFor("private") }

func (s minioStore) Put(ctx context.Context, key string, data []byte) error {
	return s.client.PutObject(ctx, s.Bucket(), key, data, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
}

func (s minioStore) PresignGet(ctx context.Context, key, fileName string) (string, error) {
	return s.client.PresignGet(ctx, s.Bucket(), key, fileName)
}

func (s minioStore) Remove(ctx context.Context, key string) error {
	return s.client.Remove(ctx, s.Bucket(), key)
}

var storageGet = storage.Get

var getStore = func() (objectStore, error) {
	client, err := storageGet()
	if err != nil {
		return nil, err
	}
	return minioStore{client: client}, nil
}

func mapRow(record gdb.Record) Row {
	return Row{
		Id:           record["id"].String(),
		Name:         record["name"].String(),
		Resource:     record["resource"].String(),
		Filters:      record["filters"].String(),
		FileName:     record["file_name"].String(),
		Bucket:       record["bucket"].String(),
		ObjectKey:    record["object_key"].String(),
		FileSize:     record["file_size"].Int64(),
		TaskStatus:   record["task_status"].String(),
		ErrorMessage: record["error_message"].String(),
		CreatedAt:    record["created_at"].GTime(),
		UpdatedAt:    record["updated_at"].GTime(),
	}
}

func Get(ctx context.Context, id string) (*Row, error) {
	record, err := g.DB().Model("sys_export_task").Ctx(ctx).Where("id", id).WhereNull("deleted_at").One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "导出任务不存在")
	}
	row := mapRow(record)
	return &row, nil
}

func Page(ctx context.Context, keyword string, page, pageSize int) ([]Row, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	model := g.DB().Model("sys_export_task").Ctx(ctx).WhereNull("deleted_at")
	if value := strings.TrimSpace(keyword); value != "" {
		pattern := "%" + convert.EscapeLike(value) + "%"
		model = model.Where("(name LIKE ? ESCAPE '!' OR resource LIKE ? ESCAPE '!' OR file_name LIKE ? ESCAPE '!')", pattern, pattern, pattern)
	}
	total, err := model.Clone().Count()
	if err != nil {
		return nil, 0, err
	}
	records, err := model.OrderDesc("created_at").Page(page, pageSize).All()
	if err != nil {
		return nil, 0, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		rows = append(rows, mapRow(record))
	}
	return rows, total, nil
}

func Create(ctx context.Context, actorID string, input CreateInput) (*Row, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "任务名称不能为空")
	}
	if _, ok := builders[input.Resource]; !ok {
		return nil, gerror.NewCode(consts.CodeBadRequest, "不支持的导出资源")
	}
	if input.Filters == nil {
		input.Filters = map[string]string{}
	}
	rawFilters, _ := json.Marshal(input.Filters)
	id := ids.New()
	now := gtime.Now()
	data := map[string]any{
		"id": id, "name": input.Name, "resource": input.Resource, "filters": string(rawFilters),
		"created_at": now, "updated_at": now, "created_by": actorID, "updated_by": actorID,
	}
	workbook, fileName, err := buildWorkbook(ctx, &Row{Name: input.Name, Resource: input.Resource, Filters: string(rawFilters)})
	if err == nil {
		var store objectStore
		if store, err = getStore(); err == nil {
			objectKey := storage.ObjectKey("xlsx", id, now.Time)
			if err = store.Put(ctx, objectKey, workbook); err == nil {
				data["bucket"] = store.Bucket()
				data["object_key"] = objectKey
				data["file_name"] = fileName
				data["file_size"] = int64(len(workbook))
			}
		}
	}
	if err != nil {
		data["task_status"] = StatusFailed
		data["error_message"] = truncate(err.Error(), 500)
	} else {
		data["task_status"] = StatusSuccess
	}
	if _, err = g.DB().Model("sys_export_task").Ctx(ctx).Data(data).Insert(); err != nil {
		return nil, err
	}
	return Get(ctx, id)
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func addSheet(book *excelize.File, sheet string, headers []string, rows [][]any) error {
	if sheet != "Sheet1" {
		if _, err := book.NewSheet(sheet); err != nil {
			return err
		}
	}
	headerRow := make([]any, len(headers))
	for i, header := range headers {
		headerRow[i] = header
	}
	if err := book.SetSheetRow(sheet, "A1", &headerRow); err != nil {
		return err
	}
	style, err := book.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F2F3F5"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    []excelize.Border{{Type: "bottom", Color: "D0D7DE", Style: 1}},
	})
	if err != nil {
		return err
	}
	lastColumn, _ := excelize.ColumnNumberToName(len(headers))
	if err = book.SetCellStyle(sheet, "A1", lastColumn+"1", style); err != nil {
		return err
	}
	for i, row := range rows {
		if err = book.SetSheetRow(sheet, fmt.Sprintf("A%d", i+2), &row); err != nil {
			return err
		}
	}
	for i := 1; i <= len(headers); i++ {
		col, _ := excelize.ColumnNumberToName(i)
		_ = book.SetColWidth(sheet, col, col, 22)
	}
	return nil
}

type sheetData struct {
	headers []string
	rows    [][]any
}

type workbookBuilder func(ctx context.Context, filters map[string]string) (sheetData, error)

var builders = map[string]workbookBuilder{
	"users":            buildUsersSheet,
	"dicts":            buildDictsSheet,
	"logs":             buildLogsSheet,
	"notice_templates": buildNoticeTemplatesSheet,
}

func buildWorkbook(ctx context.Context, task *Row) ([]byte, string, error) {
	filters := map[string]string{}
	_ = json.Unmarshal([]byte(task.Filters), &filters)
	builder, ok := builders[task.Resource]
	if !ok {
		return nil, "", gerror.NewCode(consts.CodeBadRequest, "不支持的导出资源")
	}
	data, err := builder(ctx, filters)
	if err != nil {
		return nil, "", err
	}
	book := excelize.NewFile()
	defer book.Close()
	if err := addSheet(book, "数据", data.headers, data.rows); err != nil {
		return nil, "", err
	}
	if err := book.DeleteSheet("Sheet1"); err != nil {
		return nil, "", err
	}
	buffer, err := book.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	return buffer.Bytes(), task.Name + "-" + time.Now().Format("20060102-150405") + ".xlsx", nil
}

func queryRows(ctx context.Context, query string, columns ...string) ([][]any, error) {
	records, err := g.DB().GetAll(ctx, query)
	if err != nil {
		return nil, err
	}
	rows := make([][]any, 0, len(records))
	for _, record := range records {
		row := make([]any, len(columns))
		for i, column := range columns {
			row[i] = record[column].String()
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func buildUsersSheet(ctx context.Context, _ map[string]string) (sheetData, error) {
	rows, err := queryRows(ctx,
		`SELECT name, email, COALESCE(phone,'') AS phone,
		 IF(status=1,'启用','停用') AS status,
		 IF(email_verified=1,'是','否') AS verified,
		 DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s') AS created
		 FROM sys_user WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 5000`,
		"name", "email", "phone", "status", "verified", "created")
	return sheetData{headers: []string{"姓名", "邮箱", "电话", "状态", "邮箱已验证", "创建时间"}, rows: rows}, err
}

func buildDictsSheet(ctx context.Context, _ map[string]string) (sheetData, error) {
	rows, err := queryRows(ctx,
		`SELECT code, name, COALESCE(remark,'') AS remark, IF(status=1,'启用','停用') AS status,
		 DATE_FORMAT(created_at,'%Y-%m-%d %H:%i:%s') AS created
		 FROM sys_dict WHERE deleted_at IS NULL ORDER BY code`,
		"code", "name", "remark", "status", "created")
	return sheetData{headers: []string{"字典编码", "字典名称", "备注", "状态", "创建时间"}, rows: rows}, err
}

func buildNoticeTemplatesSheet(ctx context.Context, _ map[string]string) (sheetData, error) {
	rows, err := queryRows(ctx,
		`SELECT code, name, title, body, path, level, remark, IF(status=1,'启用','停用') AS status
		 FROM sys_notice_template WHERE deleted_at IS NULL ORDER BY name`,
		"code", "name", "title", "body", "path", "level", "remark", "status")
	return sheetData{headers: []string{"模板编码", "模板名称", "标题", "正文", "跳转路径", "类型", "备注", "状态"}, rows: rows}, err
}

func buildLogsSheet(ctx context.Context, filters map[string]string) (sheetData, error) {
	var status *int
	if value := filters["status"]; value == "0" || value == "1" {
		statusValue := 0
		if value == "1" {
			statusValue = 1
		}
		status = &statusValue
	}
	filter := logsvc.Filter{
		Keyword: filters["keyword"], Path: filters["path"], StartTime: filters["startTime"],
		EndTime: filters["endTime"], Status: status, PageSize: 100,
	}
	rows := make([][]any, 0, 500)
	for page := 1; page <= 50; page++ {
		filter.Page = page
		items, _, err := logsvc.Page(ctx, filter)
		if err != nil {
			return sheetData{}, err
		}
		for _, item := range items {
			statusText := "成功"
			if item.Status == 0 {
				statusText = "失败"
			}
			created := ""
			if item.CreatedAt != nil {
				created = item.CreatedAt.Time.Format("2006-01-02 15:04:05")
			}
			rows = append(rows, []any{
				created, item.Label, item.Path, item.OperatorName, item.Target, statusText,
				item.ErrorMessage, item.DurationMs,
			})
		}
		if len(items) < 100 {
			break
		}
	}
	return sheetData{headers: []string{"时间", "动作", "接口路径", "操作人", "目标", "结果", "错误信息", "耗时(ms)"}, rows: rows}, nil
}

func Download(ctx context.Context, id string) (string, string, error) {
	row, err := Get(ctx, id)
	if err != nil {
		return "", "", err
	}
	if row.TaskStatus != StatusSuccess || row.FileName == "" || row.ObjectKey == "" {
		return "", "", gerror.NewCode(consts.CodeBadRequest, "导出文件尚未生成")
	}
	store, err := getStore()
	if err != nil {
		return "", "", err
	}
	url, err := store.PresignGet(ctx, row.ObjectKey, row.FileName)
	if err != nil {
		return "", "", err
	}
	return url, row.FileName, nil
}

func Remove(ctx context.Context, id string) error {
	row, err := Get(ctx, id)
	if err != nil {
		return err
	}
	if row.ObjectKey != "" {
		if store, err := getStore(); err == nil {
			_ = store.Remove(ctx, row.ObjectKey)
		}
	}
	_, err = g.DB().Model("sys_export_task").Ctx(ctx).Where("id", id).Data(g.Map{
		"deleted_at": gtime.Now(), "updated_at": gtime.Now(),
	}).Update()
	return err
}
