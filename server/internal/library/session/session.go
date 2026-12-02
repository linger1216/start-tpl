// Package session 负责会话令牌的签发、解析与吊销。
// 会话落 sys_session 表,令牌只通过 HttpOnly cookie 下发。
package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

const (
	// CookieName 是下发会话的 cookie 名(通用命名)。
	CookieName = "session_id"
	// TTL 是会话有效期。
	TTL = 7 * 24 * time.Hour
)

// Identity 是认证通过后最常用的用户信息。
type Identity struct {
	ID    string
	Name  string
	Email string
}

// Token 读取请求 cookie 中的会话令牌。
func Token(r *ghttp.Request) string {
	return r.Cookie.Get(CookieName).String()
}

// Issue 新建一条会话并返回令牌。
func Issue(ctx context.Context, userID, ip, userAgent string) (string, *gtime.Time, error) {
	token, err := randomHex(32)
	if err != nil {
		return "", nil, err
	}
	id, err := randomHex(16)
	if err != nil {
		return "", nil, err
	}
	expires := gtime.New(time.Now().Add(TTL))
	_, err = dao.SysSession.Ctx(ctx).Data(do.SysSession{
		Id:           id,
		ExpiresAt:    expires,
		SessionToken: token,
		IpAddress:    ip,
		UserAgent:    userAgent,
		UserId:       userID,
	}).Insert()
	if err != nil {
		return "", nil, err
	}
	return token, expires, nil
}

// Resolve 用令牌换用户;令牌无效或过期返回 nil。
func Resolve(ctx context.Context, token string) (*Identity, error) {
	if token == "" {
		return nil, nil
	}
	cols := dao.SysSession.Columns()
	record, err := dao.SysSession.Ctx(ctx).
		Where(cols.SessionToken, token).
		WhereGT(cols.ExpiresAt, gtime.Now()).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	var s entity.SysSession
	if err = record.Struct(&s); err != nil {
		return nil, err
	}

	userCols := dao.SysUser.Columns()
	userRecord, err := dao.SysUser.Ctx(ctx).
		Where(userCols.Id, s.UserId).
		WhereNull(userCols.DeletedAt).
		One()
	if err != nil {
		return nil, err
	}
	if userRecord.IsEmpty() {
		return nil, nil
	}
	var u entity.SysUser
	if err = userRecord.Struct(&u); err != nil {
		return nil, err
	}
	return &Identity{ID: u.Id, Name: u.Name, Email: u.Email}, nil
}

// Revoke 删除指定令牌对应的会话;不存在时静默成功。
func Revoke(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().SessionToken, token).Unscoped().Delete()
	return err
}

// RevokeOthers 吊销该用户除当前令牌外的所有会话(改密后调用)。
func RevokeOthers(ctx context.Context, userID, keepToken string) error {
	cols := dao.SysSession.Columns()
	model := dao.SysSession.Ctx(ctx).Where(cols.UserId, userID)
	if keepToken != "" {
		model = model.WhereNot(cols.SessionToken, keepToken)
	}
	_, err := model.Unscoped().Delete()
	return err
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.New("生成随机令牌失败")
	}
	return hex.EncodeToString(buf), nil
}
