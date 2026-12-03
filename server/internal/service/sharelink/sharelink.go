// Package sharelink 实现外链访客令牌的维护。
package sharelink

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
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
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type Row struct {
	entity.SysShareLink
	AllowedPaths []string
}

func List(ctx context.Context) ([]Row, error) {
	records, err := dao.SysShareLink.Ctx(ctx).OrderDesc(dao.SysShareLink.Columns().CreatedAt).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var row entity.SysShareLink
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{SysShareLink: row, AllowedPaths: decodeAllowedPaths(row.AllowedPaths)})
	}
	return rows, nil
}

func Create(ctx context.Context, remark string, allowedPaths []string, expiresAt *string, actorID string) (*Row, error) {
	paths, err := encodeAllowedPaths(allowedPaths)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return nil, err
	}
	id := ids.New()
	_, err = dao.SysShareLink.Ctx(ctx).Data(do.SysShareLink{
		Id:           id,
		Token:        hex.EncodeToString(buf),
		Remark:       strings.TrimSpace(remark),
		AllowedPaths: paths,
		ExpiresAt:    parseExpiresAt(expiresAt),
		Status:       1,
		CreatedBy:    convert.NullableActor(actorID),
		UpdatedBy:    convert.NullableActor(actorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	rows, err := List(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Id == id {
			return &row, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "令牌不存在")
}

func Update(ctx context.Context, id, remark string, allowedPaths []string, expiresAt *string, actorID string) error {
	if _, err := getShareLink(ctx, id); err != nil {
		return err
	}
	paths, err := encodeAllowedPaths(allowedPaths)
	if err != nil {
		return err
	}
	cols := dao.SysShareLink.Columns()
	// 过期时间要支持「清空」,只能用 Raw(NULL) 显式写空,DO 的 nil 会被 ORM 忽略。
	data := g.Map{
		cols.Remark:       strings.TrimSpace(remark),
		cols.AllowedPaths: paths,
		cols.UpdatedBy:    convert.NullableActor(actorID),
	}
	if expiry := parseExpiresAt(expiresAt); expiry != nil {
		data[cols.ExpiresAt] = expiry
	} else {
		data[cols.ExpiresAt] = gdb.Raw("NULL")
	}
	_, err = dao.SysShareLink.Ctx(ctx).Where(cols.Id, id).Data(data).Update()
	return err
}

func Toggle(ctx context.Context, id string, enabled bool) error {
	if _, err := getShareLink(ctx, id); err != nil {
		return err
	}
	_, err := dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, id).Data(do.SysShareLink{
		Status: boolToInt(enabled),
	}).Update()
	return err
}

func Remove(ctx context.Context, id string) error {
	_, err := dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, id).Unscoped().Delete()
	return err
}

func getShareLink(ctx context.Context, id string) (*entity.SysShareLink, error) {
	record, err := dao.SysShareLink.Ctx(ctx).Where(dao.SysShareLink.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "令牌不存在")
	}
	var row entity.SysShareLink
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func encodeAllowedPaths(allowedPaths []string) (string, error) {
	paths := make([]string, 0, len(allowedPaths))
	for _, path := range allowedPaths {
		path = strings.TrimSpace(path)
		if !strings.HasPrefix(path, "/") {
			return "", gerror.NewCode(consts.CodeBadRequest, "链接入口必须是以 / 开头的路径")
		}
		paths = append(paths, path)
	}
	if len(paths) == 0 {
		return "", gerror.NewCode(consts.CodeBadRequest, "至少填一个链接入口")
	}
	body, err := json.Marshal(paths)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func decodeAllowedPaths(raw string) []string {
	var paths []string
	if err := json.Unmarshal([]byte(raw), &paths); err != nil {
		return []string{}
	}
	if paths == nil {
		return []string{}
	}
	return paths
}

func parseExpiresAt(raw *string) *gtime.Time {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(*raw), time.Local)
	if err != nil {
		return nil
	}
	return gtime.New(t.Add(24*time.Hour - time.Second))
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
