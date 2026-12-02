// Package sharetoken 实现外链访客令牌的维护。
package sharetoken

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
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type Row struct {
	entity.SysShareToken
	AllowedPaths []string
}

type Input struct {
	Remark       string
	AllowedPaths []string
	ExpiresAt    *string
}

func List(ctx context.Context) ([]Row, error) {
	records, err := dao.SysShareToken.Ctx(ctx).OrderDesc(dao.SysShareToken.Columns().CreatedAt).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	for _, record := range records {
		var row entity.SysShareToken
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{SysShareToken: row, AllowedPaths: parsePaths(row.AllowedPaths)})
	}
	return rows, nil
}

func Create(ctx context.Context, in Input, actorID string) (*Row, error) {
	paths, err := validate(in)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return nil, err
	}
	id := ids.New()
	_, err = dao.SysShareToken.Ctx(ctx).Data(do.SysShareToken{
		Id:           id,
		Token:        hex.EncodeToString(buf),
		Remark:       strings.TrimSpace(in.Remark),
		AllowedPaths: paths,
		ExpiresAt:    expiresValue(in.ExpiresAt),
		Status:       1,
		CreatedBy:    nullableActor(actorID),
		UpdatedBy:    nullableActor(actorID),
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

func Update(ctx context.Context, id string, in Input, actorID string) error {
	if _, err := get(ctx, id); err != nil {
		return err
	}
	paths, err := validate(in)
	if err != nil {
		return err
	}
	cols := dao.SysShareToken.Columns()
	// 过期时间要支持「清空」,只能用 Raw(NULL) 显式写空,DO 的 nil 会被 ORM 忽略。
	data := g.Map{
		cols.Remark:       strings.TrimSpace(in.Remark),
		cols.AllowedPaths: paths,
		cols.UpdatedBy:    nullableActor(actorID),
	}
	if expiry := expiresValue(in.ExpiresAt); expiry != nil {
		data[cols.ExpiresAt] = expiry
	} else {
		data[cols.ExpiresAt] = gdb.Raw("NULL")
	}
	_, err = dao.SysShareToken.Ctx(ctx).Where(cols.Id, id).Data(data).Update()
	return err
}

func Toggle(ctx context.Context, id string, enabled bool) error {
	if _, err := get(ctx, id); err != nil {
		return err
	}
	_, err := dao.SysShareToken.Ctx(ctx).Where(dao.SysShareToken.Columns().Id, id).Data(do.SysShareToken{
		Status: boolInt(enabled),
	}).Update()
	return err
}

func Remove(ctx context.Context, id string) error {
	_, err := dao.SysShareToken.Ctx(ctx).Where(dao.SysShareToken.Columns().Id, id).Unscoped().Delete()
	return err
}

func get(ctx context.Context, id string) (*entity.SysShareToken, error) {
	record, err := dao.SysShareToken.Ctx(ctx).Where(dao.SysShareToken.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "令牌不存在")
	}
	var row entity.SysShareToken
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func validate(in Input) (string, error) {
	paths := make([]string, 0, len(in.AllowedPaths))
	for _, path := range in.AllowedPaths {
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

func parsePaths(raw string) []string {
	var paths []string
	if err := json.Unmarshal([]byte(raw), &paths); err != nil {
		return []string{}
	}
	if paths == nil {
		return []string{}
	}
	return paths
}

func expiresValue(raw *string) *gtime.Time {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(*raw), time.Local)
	if err != nil {
		return nil
	}
	return gtime.New(t.Add(24*time.Hour - time.Second))
}

func nullableActor(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
