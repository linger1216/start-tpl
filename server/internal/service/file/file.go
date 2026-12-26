// Package file 实现 sys_file 的两阶段上传与台账。
package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/storage"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	parasvc "stacktpl/server/internal/service/para"
)

const (
	// FileStatusPending 已签发上传地址,等待确认。
	FileStatusPending = 0
	// FileStatusReady 已确认可用。
	FileStatusReady = 1
	// FileStatusDeleted 已删除。
	FileStatusDeleted = 2

	defaultMaxSizeMB = 20
	maxBatchRemove   = 100
	pageSizeMax      = 100
	cleanupInterval  = time.Hour
	unconfirmedTTL   = 24 * time.Hour
	// unreferencedImageTTL 未被任何业务数据引用的图片保留 30 天后清理。
	unreferencedImageTTL = 30 * 24 * time.Hour
)

// Row 是文件台账的一行。
type Row struct {
	Id          string      `json:"id"`
	Bucket      string      `json:"bucket"`
	ObjectKey   string      `json:"objectKey"`
	OriginName  string      `json:"originName"`
	Ext         string      `json:"ext"`
	ContentType string      `json:"contentType"`
	Size        int64       `json:"size"`
	Hash        string      `json:"hash"`
	Status      int         `json:"status"`
	ThumbURL    *string     `json:"thumbUrl"`
	CreatedAt   *gtime.Time `json:"createTime"`
	UpdatedAt   *gtime.Time `json:"updateTime"`
}

// Stats 是文件台账统计。
type Stats struct {
	Total int   `json:"total"`
	Ready int   `json:"ready"`
	Size  int64 `json:"size"`
}

// PageResult 是分页结果。
type PageResult struct {
	Items []Row
	Total int
	Stats Stats
}

// PresignInput 是签发上传地址的入参。
type PresignInput struct {
	Name        string
	Size        int64
	ContentType string
	Hash        string
	Kind        string
}

// PresignResult 是签发结果;Instant=true 时 UploadURL 为空、File 为已有记录。
type PresignResult struct {
	Instant   bool   `json:"instant"`
	Bucket    string `json:"bucket"`
	ObjectKey string `json:"objectKey"`
	UploadURL string `json:"uploadUrl"`
	ExpiresIn int    `json:"expiresIn"`
	File      *Row   `json:"file"`
}

// ConfirmInput 是确认上传的入参。
type ConfirmInput struct {
	Bucket    string
	ObjectKey string
	Hash      string
}

// StoreBytesInput 是服务端直接存储文件字节的入参（如从 Excel 中提取的嵌图）。
type StoreBytesInput struct {
	Name        string
	ContentType string
	Data        []byte
}

// URLResult 是文件访问地址。
type URLResult struct {
	URL         string `json:"url"`
	OriginName  string `json:"originName"`
	ContentType string `json:"contentType"`
	IsPublic    bool   `json:"isPublic"`
}

// Page 返回文件台账分页。
func Page(ctx context.Context, keyword string, page, pageSize int) (*PageResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > pageSizeMax {
		pageSize = 20
	}
	cols := dao.SysFile.Columns()
	query := dao.SysFile.Ctx(ctx)
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		pattern := "%" + convert.EscapeLike(keyword) + "%"
		query = query.Where(
			"(origin_name LIKE ? ESCAPE '!' OR object_key LIKE ? ESCAPE '!' OR bucket LIKE ? ESCAPE '!' OR ext LIKE ? ESCAPE '!')",
			pattern, pattern, pattern, pattern,
		)
	}
	total, err := query.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := query.OrderDesc(cols.CreatedAt).OrderDesc(cols.Id).Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	items, err := rowsFromRecords(ctx, records)
	if err != nil {
		return nil, err
	}
	stats, err := fileStats(ctx)
	if err != nil {
		return nil, err
	}
	return &PageResult{Items: items, Total: total, Stats: stats}, nil
}

// List 返回有限条数的文件,供上传对话框等场景使用。
func List(ctx context.Context, keyword string, status *int, limit int) ([]Row, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}
	cols := dao.SysFile.Columns()
	query := dao.SysFile.Ctx(ctx)
	if status != nil {
		query = query.Where(cols.FileStatus, *status)
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		pattern := "%" + convert.EscapeLike(keyword) + "%"
		query = query.Where("(origin_name LIKE ? ESCAPE '!' OR object_key LIKE ? ESCAPE '!')", pattern, pattern)
	}
	records, err := query.OrderDesc(cols.CreatedAt).Limit(limit).All()
	if err != nil {
		return nil, err
	}
	return rowsFromRecords(ctx, records)
}

// Presign 登记文件并签发 PUT 地址;hash 命中时秒传。
func Presign(ctx context.Context, actorID string, input PresignInput) (*PresignResult, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 255 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件名不能为空且最长 255 字")
	}
	if input.Size < 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件大小不能为负")
	}
	hash := strings.ToLower(strings.TrimSpace(input.Hash))
	if hash != "" && (len(hash) != 64 || !isHex(hash)) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "hash 必须是 64 位十六进制")
	}
	policy, err := readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	ext := extOf(name)
	if ext == "" || (len(policy.allowExt) > 0 && !contains(policy.allowExt, ext)) {
		return nil, gerror.NewCodef(consts.CodeBadRequest, "不允许的文件类型(%s)", strings.Join(policy.allowExt, " / "))
	}
	if input.Size > policy.maxBytes {
		return nil, gerror.NewCodef(consts.CodeBadRequest, "文件超过上限 %dMB", policy.maxBytes/(1024*1024))
	}
	kind := input.Kind
	if kind != "public" {
		kind = "private"
	}
	client, err := storage.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	bucket := client.Config().BucketFor(kind)

	if hash != "" {
		cols := dao.SysFile.Columns()
		record, err := dao.SysFile.Ctx(ctx).
			Where(cols.Hash, hash).
			Where(cols.Bucket, bucket).
			Where(cols.Ext, ext).
			Where(cols.FileStatus, FileStatusReady).
			Where(cols.CreatedBy, actorID).
			One()
		if err != nil {
			return nil, err
		}
		if !record.IsEmpty() {
			var row entity.SysFile
			if err = record.Struct(&row); err != nil {
				return nil, err
			}
			item, err := toRow(ctx, client, row)
			if err != nil {
				return nil, err
			}
			return &PresignResult{Instant: true, Bucket: row.Bucket, ObjectKey: row.ObjectKey, File: &item}, nil
		}
	}

	objectKey := storage.ObjectKey(ext, ids.New(), time.Now())
	uploadURL, expires, err := client.PresignPut(ctx, bucket, objectKey)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "签发上传地址失败: "+err.Error())
	}
	id := ids.New()
	_, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: id, Bucket: bucket, ObjectKey: objectKey, OriginName: name, Ext: ext,
		Size: 0, Hash: hash, FileStatus: FileStatusPending, Status: 1,
		CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &PresignResult{Bucket: bucket, ObjectKey: objectKey, UploadURL: uploadURL, ExpiresIn: expires}, nil
}

// StoreBytes 由服务端直接写入对象并登记为可用文件,同一用户相同内容会复用已有记录。
func StoreBytes(ctx context.Context, actorID string, input StoreBytesInput) (*Row, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 255 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件名不能为空且最长 255 字")
	}
	if len(input.Data) == 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件内容为空")
	}
	policy, err := readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	ext := extOf(name)
	if ext == "" || (len(policy.allowExt) > 0 && !contains(policy.allowExt, ext)) {
		return nil, gerror.NewCodef(consts.CodeBadRequest, "不允许的文件类型(%s)", strings.Join(policy.allowExt, " / "))
	}
	if int64(len(input.Data)) > policy.maxBytes {
		return nil, gerror.NewCodef(consts.CodeBadRequest, "文件超过上限 %dMB", policy.maxBytes/(1024*1024))
	}
	contentType := strings.ToLower(strings.TrimSpace(input.ContentType))
	if contentType == "" {
		contentType = mime.TypeByExtension("." + ext)
	}
	if contentType == "" {
		contentType = http.DetectContentType(input.Data)
	}
	if isUnsafeContentType(contentType) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "这个类型会把桶变成脚本页,已拒绝")
	}
	client, err := storage.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	bucket := client.Config().BucketFor("private")
	sum := sha256.Sum256(input.Data)
	hash := hex.EncodeToString(sum[:])
	if hash != "" {
		canonical, findErr := findCanonical(ctx, actorID, bucket, ext, hash, "")
		if findErr != nil {
			return nil, findErr
		}
		if canonical != nil {
			return rowForID(ctx, canonical.Id)
		}
	}
	id := ids.New()
	objectKey := storage.ObjectKey(ext, id, time.Now())
	if err = client.PutObject(ctx, bucket, objectKey, input.Data, contentType); err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "写入对象存储失败: "+err.Error())
	}
	_, err = dao.SysFile.Ctx(ctx).Data(do.SysFile{
		Id: id, Bucket: bucket, ObjectKey: objectKey, OriginName: name, Ext: ext,
		Size: int64(len(input.Data)), Hash: hash, ContentType: contentType,
		FileStatus: FileStatusReady, Status: 1,
		CreatedBy: actorID, UpdatedBy: actorID, CreatedAt: gtime.Now(), UpdatedAt: gtime.Now(),
	}).Insert()
	if err != nil {
		_ = client.Remove(ctx, bucket, objectKey)
		return nil, err
	}
	return rowForID(ctx, id)
}

// Confirm 确认上传完成,校准大小与类型。
func Confirm(ctx context.Context, actorID string, input ConfirmInput) (*Row, error) {
	if input.Bucket == "" || input.ObjectKey == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "缺少对象桶或对象键")
	}
	cols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).
		Where(cols.Bucket, input.Bucket).
		Where(cols.ObjectKey, input.ObjectKey).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "没有这条上传登记")
	}
	var row entity.SysFile
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	if row.CreatedBy != actorID {
		return nil, gerror.NewCode(consts.CodeForbidden, "无权确认此文件")
	}
	if row.FileStatus == FileStatusReady {
		item, err := rowForID(ctx, row.Id)
		if err != nil {
			return nil, err
		}
		return item, nil
	}
	if row.FileStatus != FileStatusPending {
		return nil, gerror.NewCode(consts.CodeNotFound, "文件不存在或已删除")
	}
	client, err := storage.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	info, err := client.Stat(ctx, input.Bucket, input.ObjectKey)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "读取对象信息失败: "+err.Error())
	}
	if info == nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, "对象还没传上来")
	}
	if isUnsafeContentType(info.ContentType) {
		_ = client.Remove(ctx, input.Bucket, input.ObjectKey)
		_, _ = dao.SysFile.Ctx(ctx).Where(cols.Id, row.Id).Data(do.SysFile{
			FileStatus: FileStatusDeleted, UpdatedAt: gtime.Now(), UpdatedBy: actorID,
		}).Update()
		return nil, gerror.NewCode(consts.CodeBadRequest, "这个类型会把桶变成脚本页,已拒绝")
	}
	policy, err := readPolicy(ctx)
	if err != nil {
		return nil, err
	}
	if info.Size > policy.maxBytes {
		_ = client.Remove(ctx, input.Bucket, input.ObjectKey)
		_, _ = dao.SysFile.Ctx(ctx).Where(cols.Id, row.Id).Data(do.SysFile{
			FileStatus: FileStatusDeleted, UpdatedAt: gtime.Now(), UpdatedBy: actorID,
		}).Update()
		return nil, gerror.NewCode(consts.CodeBadRequest, "实际大小超过上限,已丢弃")
	}
	hash := strings.ToLower(strings.TrimSpace(input.Hash))
	if hash == "" {
		hash = row.Hash
	}
	if hash != "" {
		canonical, err := findCanonical(ctx, actorID, input.Bucket, row.Ext, hash, row.Id)
		if err != nil {
			return nil, err
		}
		if canonical != nil {
			_ = client.Remove(ctx, input.Bucket, input.ObjectKey)
			_, _ = dao.SysFile.Ctx(ctx).Where(cols.Id, row.Id).Unscoped().Delete()
			return rowForID(ctx, canonical.Id)
		}
	}
	result, err := dao.SysFile.Ctx(ctx).
		Where(cols.Id, row.Id).
		Where(cols.FileStatus, FileStatusPending).
		Data(do.SysFile{
			Size: info.Size, ContentType: info.ContentType, Hash: hash,
			FileStatus: FileStatusReady, UpdatedAt: gtime.Now(), UpdatedBy: actorID,
		}).Update()
	if err != nil {
		return nil, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		// 另一请求已经确认,或清理 worker 已抢占。前者幂等返回,后者按不存在处理。
		current, findErr := fileEntity(ctx, row.Id)
		if findErr == nil && current.FileStatus == FileStatusReady {
			return rowForID(ctx, row.Id)
		}
		return nil, gerror.NewCode(consts.CodeNotFound, "文件不存在或已被清理")
	}
	return rowForID(ctx, row.Id)
}

// URL 返回访问地址;download=true 时签带 Content-Disposition 的地址。
func URL(ctx context.Context, id string, download bool) (*URLResult, error) {
	row, err := fileEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	client, err := storage.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	isPublic := client.Config().IsPublicBucket(row.Bucket)
	if !download && isPublic {
		return &URLResult{
			URL: client.Config().PublicURLOf(row.Bucket, row.ObjectKey), OriginName: row.OriginName,
			ContentType: row.ContentType, IsPublic: true,
		}, nil
	}
	downloadName := ""
	if download {
		downloadName = row.OriginName
	}
	url, err := client.PresignGet(ctx, row.Bucket, row.ObjectKey, downloadName)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, "签发访问地址失败: "+err.Error())
	}
	return &URLResult{URL: url, OriginName: row.OriginName, ContentType: row.ContentType, IsPublic: isPublic}, nil
}

// ReadFileContent 读取已确认文件的原始字节，供业务导出（如图片写入 Excel）使用。
func ReadFileContent(ctx context.Context, id string) ([]byte, string, string, error) {
	row, err := fileEntity(ctx, id)
	if err != nil {
		return nil, "", "", err
	}
	if row.FileStatus != FileStatusReady {
		return nil, "", "", gerror.NewCode(consts.CodeBadRequest, "文件不存在或还没上传完成")
	}
	client, err := storage.Get()
	if err != nil {
		return nil, "", "", gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	const maxReadBytes = 64 * 1024 * 1024
	data, err := client.GetObject(ctx, row.Bucket, row.ObjectKey, maxReadBytes)
	if err != nil {
		return nil, "", "", gerror.NewCode(consts.CodeUnavailable, "读取文件内容失败")
	}
	return data, row.Ext, row.ContentType, nil
}

// Rename 只修改展示文件名。
func Rename(ctx context.Context, id, name, actorID string) (*Row, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 255 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "文件名不能为空且最长 255 字")
	}
	row, err := fileEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	_, err = dao.SysFile.Ctx(ctx).Where(dao.SysFile.Columns().Id, row.Id).Data(do.SysFile{
		OriginName: name, UpdatedAt: gtime.Now(), UpdatedBy: actorID,
	}).Update()
	if err != nil {
		return nil, err
	}
	return rowForID(ctx, row.Id)
}

// Remove 删除对象并把记录标为已删除;返回已处理条数。
func Remove(ctx context.Context, idsValue []string, actorID string) (int, error) {
	idsValue = dedupe(idsValue)
	if len(idsValue) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个文件")
	}
	if len(idsValue) > maxBatchRemove {
		return 0, gerror.NewCodef(consts.CodeBadRequest, "一次最多删除 %d 个文件", maxBatchRemove)
	}
	client, err := storage.Get()
	if err != nil {
		return 0, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	cols := dao.SysFile.Columns()
	records, err := dao.SysFile.Ctx(ctx).WhereIn(cols.Id, idsValue).WhereNot(cols.FileStatus, FileStatusDeleted).All()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, record := range records {
		var row entity.SysFile
		if err = record.Struct(&row); err != nil {
			return removed, err
		}
		// 先抢占状态,避免与 Confirm 竞争;对象删除失败时保留 status=2,由 CleanupDeleted 兜底。
		result, updateErr := dao.SysFile.Ctx(ctx).
			Where(cols.Id, row.Id).
			WhereNot(cols.FileStatus, FileStatusDeleted).
			Data(do.SysFile{FileStatus: FileStatusDeleted, UpdatedAt: gtime.Now(), UpdatedBy: actorID}).
			Update()
		if updateErr != nil {
			return removed, updateErr
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			continue
		}
		if err = client.Remove(ctx, row.Bucket, row.ObjectKey); err != nil {
			return removed, gerror.NewCodef(consts.CodeUnavailable, "已处理 %d 个文件,剩余文件删除失败,可重试", removed)
		}
		removed++
	}
	return removed, nil
}

type policy struct {
	maxBytes int64
	allowExt []string
}

func readPolicy(ctx context.Context) (policy, error) {
	maxMB := defaultMaxSizeMB
	if raw, err := parasvc.ByKey(ctx, "file.max_size_mb"); err != nil {
		return policy{}, err
	} else if raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxMB = n
		}
	}
	allowRaw, err := parasvc.ByKey(ctx, "file.allow_ext")
	if err != nil {
		return policy{}, err
	}
	var allow []string
	for _, item := range strings.Split(allowRaw, ",") {
		if item = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(item, "."))); item != "" {
			allow = append(allow, item)
		}
	}
	return policy{maxBytes: int64(maxMB) * 1024 * 1024, allowExt: allow}, nil
}

func rowsFromRecords(ctx context.Context, records gdb.Result) ([]Row, error) {
	client, _ := storage.Get()
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var row entity.SysFile
		if err := record.Struct(&row); err != nil {
			return nil, err
		}
		item, err := toRow(ctx, client, row)
		if err != nil {
			return nil, err
		}
		rows = append(rows, item)
	}
	return rows, nil
}

func toRow(ctx context.Context, client *storage.Client, row entity.SysFile) (Row, error) {
	item := Row{
		Id: row.Id, Bucket: row.Bucket, ObjectKey: row.ObjectKey, OriginName: row.OriginName,
		Ext: row.Ext, ContentType: row.ContentType, Size: row.Size, Hash: row.Hash,
		Status: row.FileStatus, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if client != nil && row.FileStatus == FileStatusReady && strings.HasPrefix(strings.ToLower(strings.TrimSpace(row.ContentType)), "image/") {
		if public := client.Config().PublicURLOf(row.Bucket, row.ObjectKey); public != "" {
			item.ThumbURL = &public
		} else if url, err := client.PresignGet(ctx, row.Bucket, row.ObjectKey, ""); err == nil {
			item.ThumbURL = &url
		}
	}
	return item, nil
}

func fileStats(ctx context.Context) (Stats, error) {
	cols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).Fields(
		"count(*) total",
		fmt.Sprintf("sum(case when %s = 1 then 1 else 0 end) ready", cols.FileStatus),
		fmt.Sprintf("sum(case when %s = 1 then %s else 0 end) size", cols.FileStatus, cols.Size),
	).One()
	if err != nil {
		return Stats{}, err
	}
	return Stats{
		Total: record["total"].Int(),
		Ready: record["ready"].Int(),
		Size:  record["size"].Int64(),
	}, nil
}

func fileEntity(ctx context.Context, id string) (*entity.SysFile, error) {
	cols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).Where(cols.Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || record[cols.FileStatus].Int() == FileStatusDeleted {
		return nil, gerror.NewCode(consts.CodeNotFound, "文件不存在或已删除")
	}
	var row entity.SysFile
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func rowForID(ctx context.Context, id string) (*Row, error) {
	row, err := fileEntity(ctx, id)
	if err != nil {
		return nil, err
	}
	client, _ := storage.Get()
	item, err := toRow(ctx, client, *row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func findCanonical(ctx context.Context, actorID, bucket, ext, hash, exceptID string) (*entity.SysFile, error) {
	cols := dao.SysFile.Columns()
	record, err := dao.SysFile.Ctx(ctx).
		Where(cols.Hash, hash).Where(cols.Bucket, bucket).Where(cols.Ext, ext).
		Where(cols.FileStatus, FileStatusReady).Where(cols.CreatedBy, actorID).
		WhereNot(cols.Id, exceptID).One()
	if err != nil || record.IsEmpty() {
		return nil, err
	}
	var row entity.SysFile
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func extOf(name string) string {
	dot := strings.LastIndex(name, ".")
	if dot <= 0 || dot == len(name)-1 {
		return ""
	}
	ext := strings.ToLower(name[dot+1:])
	var b strings.Builder
	for _, r := range ext {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isUnsafeContentType(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(value, "text/html") ||
		strings.HasPrefix(value, "image/svg") ||
		strings.HasPrefix(value, "application/xhtml")
}

func isHex(value string) bool {
	for _, r := range value {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return false
		}
	}
	return true
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

// CleanupJob 是调度器入口:清理超时未确认登记、兜底删除已删除记录的残留对象，
// 并清理超过 30 天且没有任何业务引用的图片。
func CleanupJob(ctx context.Context) error {
	if _, err := CleanupUnconfirmed(ctx); err != nil {
		return err
	}
	if _, err := CleanupDeleted(ctx); err != nil {
		return err
	}
	_, err := CleanupUnreferencedImages(ctx)
	return err
}

// CleanupUnreferencedImages 清理超过 30 天且没有被任何业务数据引用的图片文件。
func CleanupUnreferencedImages(ctx context.Context) (int, error) {
	return cleanupUnreferencedImagesBefore(ctx, time.Now().Add(-unreferencedImageTTL), nil)
}

func cleanupUnreferencedImagesBefore(ctx context.Context, cutoff time.Time, onlyIDs []string) (int, error) {
	client, err := storage.Get()
	if err != nil {
		return 0, err
	}
	cols := dao.SysFile.Columns()
	query := dao.SysFile.Ctx(ctx).
		Where(cols.FileStatus, FileStatusReady).
		WhereLT(cols.CreatedAt, cutoff).
		Where("(LOWER(COALESCE(content_type, '')) LIKE 'image/%' OR LOWER(COALESCE(ext, '')) IN ('png','jpg','jpeg','gif','webp','bmp','svg','tif','tiff','emf','wmf'))")
	if len(onlyIDs) > 0 {
		query = query.WhereIn(cols.Id, onlyIDs)
	}
	records, err := query.Limit(200).All()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, record := range records {
		var row entity.SysFile
		if err = record.Struct(&row); err != nil {
			continue
		}
		referenced, checkErr := fileHasBusinessReference(ctx, row)
		if checkErr != nil {
			return removed, checkErr
		}
		if referenced {
			continue
		}
		// 先抢占状态，避免与上传确认/业务录入竞争；对象删除失败留待 CleanupDeleted 兜底。
		result, updateErr := dao.SysFile.Ctx(ctx).
			Where(cols.Id, row.Id).
			Where(cols.FileStatus, FileStatusReady).
			Data(do.SysFile{FileStatus: FileStatusDeleted, UpdatedAt: gtime.Now()}).
			Update()
		if updateErr != nil {
			return removed, updateErr
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			continue
		}
		if err = client.Remove(ctx, row.Bucket, row.ObjectKey); err != nil {
			// 状态已标记为已删除，后续 CleanupDeleted 会继续清理对象。
			continue
		}
		removed++
	}
	return removed, nil
}

// fileHasBusinessReference 检查文件是否被任务附件/评论/填报/模板或用户头像引用。
// 业务表新增文件引用字段时，需要把对应表/列补到这里（或改为显式引用表）。
func fileHasBusinessReference(ctx context.Context, row entity.SysFile) (bool, error) {
	id := row.Id
	checks := []struct {
		query string
		args  []any
	}{
		{"SELECT 1 FROM tc_attachment_ref WHERE file_id = ? LIMIT 1", []any{id}},
		{"SELECT 1 FROM tc_task WHERE payload LIKE ? LIMIT 1", []any{"%" + id + "%"}},
		{"SELECT 1 FROM tc_comment WHERE attachments LIKE ? LIMIT 1", []any{"%" + id + "%"}},
		{"SELECT 1 FROM tc_task_report WHERE draft LIKE ? OR synced LIKE ? LIMIT 1", []any{"%" + id + "%", "%" + id + "%"}},
		{"SELECT 1 FROM tc_report_template WHERE payload LIKE ? LIMIT 1", []any{"%" + id + "%"}},
		// 头像等公开图片以 URL 形式存进 sys_user.image，按 objectKey 或文件 ID 匹配。
		{"SELECT 1 FROM sys_user WHERE image LIKE ? OR image LIKE ? LIMIT 1", []any{"%" + id + "%", "%" + row.ObjectKey + "%"}},
	}
	for _, check := range checks {
		value, err := g.DB().GetValue(ctx, check.query, check.args...)
		if err != nil {
			return false, err
		}
		if !value.IsNil() && value.Int() == 1 {
			return true, nil
		}
	}
	return false, nil
}

// CleanupUnconfirmed 抢占超时未确认的上传登记,并删除对象。
func CleanupUnconfirmed(ctx context.Context) (int, error) {
	client, err := storage.Get()
	if err != nil {
		return 0, err
	}
	cols := dao.SysFile.Columns()
	cutoff := gtime.Now().Add(-unconfirmedTTL)
	records, err := dao.SysFile.Ctx(ctx).
		Where(cols.FileStatus, FileStatusPending).
		WhereLT(cols.CreatedAt, cutoff).
		Limit(200).
		All()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, record := range records {
		var row entity.SysFile
		if err = record.Struct(&row); err != nil {
			continue
		}
		result, updateErr := dao.SysFile.Ctx(ctx).
			Where(cols.Id, row.Id).
			Where(cols.FileStatus, FileStatusPending).
			WhereLT(cols.CreatedAt, cutoff).
			Data(do.SysFile{FileStatus: FileStatusDeleted, UpdatedAt: gtime.Now()}).
			Update()
		if updateErr != nil {
			return removed, updateErr
		}
		if affected, _ := result.RowsAffected(); affected == 0 {
			continue
		}
		// 状态已抢占;对象删不掉时保留 status=2,由 CleanupDeleted 下一轮兜底。
		if err = client.Remove(ctx, row.Bucket, row.ObjectKey); err != nil {
			continue
		}
		removed++
	}
	return removed, nil
}

// CleanupDeleted 兜底删除 status=2 记录的残留对象。对象不存在视为成功。
func CleanupDeleted(ctx context.Context) (int, error) {
	client, err := storage.Get()
	if err != nil {
		return 0, err
	}
	cols := dao.SysFile.Columns()
	records, err := dao.SysFile.Ctx(ctx).
		Where(cols.FileStatus, FileStatusDeleted).
		Fields(cols.Bucket, cols.ObjectKey).
		Limit(200).
		All()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, record := range records {
		if err = client.Remove(ctx, record[cols.Bucket].String(), record[cols.ObjectKey].String()); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}
