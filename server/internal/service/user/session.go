package user

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// SessionRow 是管理员视角的登录设备，附带简单风控标记。
type SessionRow struct {
	Id          string
	IP          string
	UserAgent   string
	CreatedAt   *gtime.Time
	ExpiresAt   *gtime.Time
	RiskLevel   string
	RiskReasons []string
}

// LockoutMap 批量查询当前仍处于锁定状态的邮箱。
func LockoutMap(ctx context.Context, emails []string) (map[string]*gtime.Time, error) {
	out := map[string]*gtime.Time{}
	if len(emails) == 0 {
		return out, nil
	}
	records, err := dao.SysAccountLockout.Ctx(ctx).
		WhereIn(dao.SysAccountLockout.Columns().Email, emails).
		WhereGT(dao.SysAccountLockout.Columns().LockedUntil, gtime.Now()).
		All()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		email := strings.ToLower(record[dao.SysAccountLockout.Columns().Email].String())
		out[email] = record[dao.SysAccountLockout.Columns().LockedUntil].GTime()
	}
	return out, nil
}

// Unlock 清除账号的登录失败锁定记录。
func Unlock(ctx context.Context, userID string) (bool, error) {
	user, err := findUser(ctx, userID)
	if err != nil {
		return false, err
	}
	result, err := g.DB().Exec(ctx, "DELETE FROM sys_account_lockout WHERE email = ?", strings.ToLower(user.Email))
	if err != nil {
		return false, err
	}
	affected, _ := result.RowsAffected()
	return affected > 0, nil
}

// Sessions 列出一个用户的全部有效会话，并给出基础风险提示。
func Sessions(ctx context.Context, userID string) ([]SessionRow, error) {
	cols := dao.SysSession.Columns()
	records, err := dao.SysSession.Ctx(ctx).
		Where(cols.UserId, userID).
		WhereGT(cols.ExpiresAt, gtime.Now()).
		OrderDesc(cols.CreatedAt).
		All()
	if err != nil {
		return nil, err
	}
	ips := map[string]bool{}
	for _, record := range records {
		ip := strings.TrimSpace(record[cols.IpAddress].String())
		if ip != "" {
			ips[ip] = true
		}
	}
	rows := make([]SessionRow, 0, len(records))
	for _, record := range records {
		var item entity.SysSession
		if err := record.Struct(&item); err != nil {
			return nil, err
		}
		reasons := make([]string, 0, 2)
		risk := "low"
		ip := strings.TrimSpace(item.IpAddress)
		if item.UserAgent == "access-token" {
			risk = "high"
			reasons = append(reasons, "长期外链令牌")
		}
		if ip == "" {
			if risk == "low" {
				risk = "medium"
			}
			reasons = append(reasons, "来源 IP 未知")
		}
		if len(ips) > 1 {
			if risk == "low" {
				risk = "medium"
			}
			reasons = append(reasons, "同一账号多 IP 在线")
		}
		if item.CreatedAt != nil && item.CreatedAt.Time.After(time.Now().Add(-24*time.Hour)) {
			reasons = append(reasons, "24 小时内新登录设备")
		}
		rows = append(rows, SessionRow{
			Id:          item.Id,
			IP:          item.IpAddress,
			UserAgent:   item.UserAgent,
			CreatedAt:   item.CreatedAt,
			ExpiresAt:   item.ExpiresAt,
			RiskLevel:   risk,
			RiskReasons: reasons,
		})
	}
	return rows, nil
}

// RevokeAllSessions 强制下线一个用户的全部设备。
func RevokeAllSessions(ctx context.Context, userID string) (int, error) {
	cols := dao.SysSession.Columns()
	count, err := dao.SysSession.Ctx(ctx).Where(cols.UserId, userID).Count()
	if err != nil || count == 0 {
		return 0, err
	}
	_, err = dao.SysSession.Ctx(ctx).Where(cols.UserId, userID).Unscoped().Delete()
	if err != nil {
		return 0, err
	}
	return count, nil
}

// RevokeSession 强制下线指定的一条设备会话。
func RevokeSession(ctx context.Context, userID, sessionID string) (bool, error) {
	cols := dao.SysSession.Columns()
	result, err := dao.SysSession.Ctx(ctx).
		Where(cols.Id, sessionID).
		Where(cols.UserId, userID).
		Unscoped().Delete()
	if err != nil {
		return false, err
	}
	affected, _ := result.RowsAffected()
	return affected > 0, nil
}
