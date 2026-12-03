package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/model/do"
)

// ResetCredentialsTx 在调用方事务内重置密码、清除锁定并撤销该用户的全部会话。
func ResetCredentialsTx(ctx context.Context, tx gdb.TX, userID, email, hash, actorID string) error {
	cols := dao.SysAccount.Columns()
	result, err := dao.SysAccount.Ctx(ctx).TX(tx).
		Where(cols.UserId, userID).
		Where(cols.Provider, "credential").
		Data(do.SysAccount{Password: hash, UpdatedBy: convert.NullableActor(actorID)}).Update()
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return gerror.NewCode(consts.CodeNotFound, "账号不存在")
	}
	if _, err = dao.SysAccountLockout.Ctx(ctx).TX(tx).Where(dao.SysAccountLockout.Columns().Email, email).Unscoped().Delete(); err != nil {
		return err
	}
	_, err = dao.SysSession.Ctx(ctx).TX(tx).Where(dao.SysSession.Columns().UserId, userID).Unscoped().Delete()
	return err
}
