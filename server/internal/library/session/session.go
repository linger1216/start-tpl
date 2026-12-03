// Package session 负责会话令牌的签发、解析与吊销。
// 会话落 sys_session 表；普通登录使用 HttpOnly Cookie，外链令牌也可用于请求认证。
package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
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
	// TTL 是普通会话有效期。
	TTL = 7 * 24 * time.Hour
	// AccessTokenTTL 是演示外链 token 的有效期(长期)。
	AccessTokenTTL = 10 * 365 * 24 * time.Hour
)

// Identity 是认证通过后最常用的用户信息。
type Identity struct {
	ID    string
	Name  string
	Email string
}

// TokenFromRequest 按 X-Access-Token、查询参数 token、Cookie 的顺序选取令牌。
// 显式令牌优先使外链访问能指定身份，即使浏览器已有其他登录会话。
func TokenFromRequest(r *ghttp.Request) string {
	if token := strings.TrimSpace(r.GetHeader("X-Access-Token")); token != "" {
		return token
	}
	if token := strings.TrimSpace(r.GetQuery("token").String()); token != "" {
		return token
	}
	return strings.TrimSpace(r.Cookie.Get(CookieName).String())
}

// CreateSession 新建一条普通会话(7 天)。
func CreateSession(ctx context.Context, userID, ip, userAgent string) (string, *gtime.Time, error) {
	return CreateSessionWithTTL(ctx, userID, TTL, ip, userAgent)
}

// CreateSessionWithTTL 新建一条指定有效期的会话并返回令牌。
func CreateSessionWithTTL(ctx context.Context, userID string, ttl time.Duration, ip, userAgent string) (string, *gtime.Time, error) {
	token, err := newSessionToken(32)
	if err != nil {
		return "", nil, err
	}
	id, err := newSessionToken(16)
	if err != nil {
		return "", nil, err
	}
	expires := gtime.New(time.Now().Add(ttl))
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

// ResolveIdentity 用令牌换用户;令牌无效或过期返回 nil。
func ResolveIdentity(ctx context.Context, token string) (*Identity, error) {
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

	// 会话存在后仍需重新检查用户状态，停用或软删除用户会使其令牌失效。
	userCols := dao.SysUser.Columns()
	userRecord, err := dao.SysUser.Ctx(ctx).
		Where(userCols.Id, s.UserId).
		Where(userCols.Status, 1).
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

// Device 是个人资料页展示的一条登录会话。
type Device struct {
	ID        string
	IP        string
	UserAgent string
	CreatedAt *gtime.Time
	ExpiresAt *gtime.Time
	Current   bool
}

// ListDevices 列出用户当前有效会话。
func ListDevices(ctx context.Context, userID, currentToken string) ([]Device, error) {
	cols := dao.SysSession.Columns()
	records, err := dao.SysSession.Ctx(ctx).
		Where(cols.UserId, userID).
		WhereGT(cols.ExpiresAt, gtime.Now()).
		OrderDesc(cols.CreatedAt).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]Device, 0, len(records))
	for _, record := range records {
		var item entity.SysSession
		if err = record.Struct(&item); err != nil {
			return nil, err
		}
		out = append(out, Device{
			ID:        item.Id,
			IP:        item.IpAddress,
			UserAgent: item.UserAgent,
			CreatedAt: item.CreatedAt,
			ExpiresAt: item.ExpiresAt,
			Current:   item.SessionToken == currentToken,
		})
	}
	return out, nil
}

// RevokeDevice 删除本人指定会话;返回被删的是否为当前会话。
func RevokeDevice(ctx context.Context, userID, id, currentToken string) (bool, error) {
	cols := dao.SysSession.Columns()
	record, err := dao.SysSession.Ctx(ctx).
		Where(cols.Id, id).
		Where(cols.UserId, userID).
		One()
	if err != nil {
		return false, err
	}
	if record.IsEmpty() {
		return false, nil
	}
	current := record[cols.SessionToken].String() == currentToken
	if _, err = dao.SysSession.Ctx(ctx).Where(cols.Id, id).Where(cols.UserId, userID).Unscoped().Delete(); err != nil {
		return false, err
	}
	return current, nil
}

// Revoke 删除指定令牌对应的会话;不存在时静默成功。
func RevokeSession(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := dao.SysSession.Ctx(ctx).Where(dao.SysSession.Columns().SessionToken, token).Unscoped().Delete()
	return err
}

// RevokeAccessTokens 吊销该用户所有演示外链 token(重新签发前调用)。
func RevokeAccessTokens(ctx context.Context, userID string) error {
	cols := dao.SysSession.Columns()
	_, err := dao.SysSession.Ctx(ctx).
		Where(cols.UserId, userID).
		Where(cols.UserAgent, "access-token").
		Unscoped().Delete()
	return err
}

// RevokeOtherSessions 吊销该用户除当前令牌外的所有会话(改密后调用)。
func RevokeOtherSessions(ctx context.Context, userID, keepToken string) error {
	cols := dao.SysSession.Columns()
	model := dao.SysSession.Ctx(ctx).Where(cols.UserId, userID)
	if keepToken != "" {
		model = model.WhereNot(cols.SessionToken, keepToken)
	}
	_, err := model.Unscoped().Delete()
	return err
}

func newSessionToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", errors.New("生成随机令牌失败")
	}
	return hex.EncodeToString(buf), nil
}
