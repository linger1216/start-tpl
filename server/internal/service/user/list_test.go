package user_test

import (
	"testing"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/model/do"
	usersvc "stacktpl/server/internal/service/user"
)

func TestUserListAndRemoveGuards(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过用户列表测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	caller, err := usersvc.Create(ctx, "列表调用者", "list-caller-"+suffix+"@example.com", "Passw0rd!123", "")
	if err != nil {
		t.Fatalf("创建调用者: %v", err)
	}
	target, err := usersvc.Create(ctx, "列表目标", "list-target-"+suffix+"@example.com", "Passw0rd!123", caller.Id)
	if err != nil {
		t.Fatalf("创建目标: %v", err)
	}
	t.Cleanup(func() {
		_, _ = usersvc.Remove(ctx, []string{target.Id, caller.Id}, "", true)
	})

	rows, err := usersvc.List(ctx, true)
	if err != nil {
		t.Fatalf("全部用户: %v", err)
	}
	if !hasUser(rows, target.Id) || !hasUser(rows, caller.Id) {
		t.Fatalf("列表应包含两个用户: %+v", rows)
	}
	if row, err := usersvc.GetByID(ctx, target.Id, true); err != nil || row.User.Email != target.Email {
		t.Fatalf("按 id 读取: %+v %v", row, err)
	}
	if row, err := usersvc.GetByID(ctx, target.Id, false); err != nil || row.User.Phone != "" {
		t.Fatalf("隐藏电话读取: %+v %v", row, err)
	}
	if roles, err := usersvc.DirectRoles(ctx, target.Id); err != nil || len(roles) != 0 {
		t.Fatalf("新用户不应有角色: %+v %v", roles, err)
	}
	if _, err := usersvc.GetByID(ctx, "missing", true); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在用户应 404,得到 %v", err)
	}

	// 参数与业务保护分支
	badStatus := 2
	if _, err = usersvc.Page(ctx, "", 1, 20, &badStatus, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("非法状态应 400,得到 %v", err)
	}
	if _, err = usersvc.Create(ctx, "重复邮箱", target.Email, "Passw0rd!123", caller.Id); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("重复邮箱应 409,得到 %v", err)
	}
	if _, err = usersvc.Create(ctx, "短密码", "short-"+suffix+"@example.com", "123", caller.Id); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("短密码应 400,得到 %v", err)
	}
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, nil, &badStatus, boolRef(false), nil, nil, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("更新非法状态应 400,得到 %v", err)
	}
	zero := 0
	if err = usersvc.Update(ctx, caller.Id, caller.Name, caller.Email, nil, nil, &zero, boolRef(false), nil, nil, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("停用自己应 400,得到 %v", err)
	}
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, nil, nil, boolRef(false), []string{"missing"}, nil, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("不存在角色应 400,得到 %v", err)
	}
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, nil, nil, boolRef(false), nil, []string{"missing"}, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("不存在部门应 400,得到 %v", err)
	}
	phone := "13800000000"
	image := "https://example.com/a.png"
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, &phone, &image, nil, boolRef(true), nil, nil, caller.Id, true); err != nil {
		t.Fatalf("更新电话/头像/验证状态: %v", err)
	}
	if err = usersvc.Update(ctx, target.Id, target.Name, caller.Email, nil, nil, nil, boolRef(false), nil, nil, caller.Id, true); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("邮箱被占用应 409,得到 %v", err)
	}
	if _, err = usersvc.Import(ctx, nil, caller.Id); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空导入应 400,得到 %v", err)
	}
	tooManyRows := make([]map[string]string, 501)
	if _, err = usersvc.Import(ctx, tooManyRows, caller.Id); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("导入超限应 400,得到 %v", err)
	}
	if err = usersvc.ResetPassword(ctx, target.Id, "123", caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("重置短密码应 400,得到 %v", err)
	}
	if err = usersvc.ResetPassword(ctx, "missing", "Passw0rd!123", caller.Id, true); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("重置不存在应 404,得到 %v", err)
	}

	// 管理员账号受保护
	adminRoleID, err := dao.SysRole.Ctx(ctx).
		Where(dao.SysRole.Columns().Name, "系统管理员").
		WhereNull(dao.SysRole.Columns().DeletedAt).
		Value(dao.SysRole.Columns().Id)
	if err != nil || adminRoleID.IsNil() {
		t.Fatalf("读取管理员角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: randomHex(16), Ptype: "g", V0: "user:" + target.Id, V1: "role:" + adminRoleID.String(), V2: "",
	}).Insert(); err != nil {
		t.Fatalf("授予管理员角色: %v", err)
	}
	if err = usersvc.Update(ctx, target.Id, target.Name, target.Email, nil, nil, nil, boolRef(false), nil, nil, caller.Id, false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非管理员改管理员应 403,得到 %v", err)
	}
	if err = usersvc.ResetPassword(ctx, target.Id, "Passw0rd!456", caller.Id, false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非管理员重置管理员密码应 403,得到 %v", err)
	}
	if _, _, err = usersvc.IssueAccessToken(ctx, target.Id, caller.Id, false, 7); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非管理员为管理员签发外链应 403,得到 %v", err)
	}
	if _, err = usersvc.Remove(ctx, []string{target.Id}, caller.Id, false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("非管理员删除管理员应 403,得到 %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).
		Where(dao.SysCasbinRule.Columns().V0, "user:"+target.Id).
		Where(dao.SysCasbinRule.Columns().V1, "role:"+adminRoleID.String()).
		Unscoped().Delete(); err != nil {
		t.Fatalf("移除管理员角色: %v", err)
	}

	// 外链 token = 长期会话;停用账号立即失效
	token, expiresAt, err := usersvc.IssueAccessToken(ctx, target.Id, caller.Id, true, 7)
	if err != nil || token == "" || expiresAt == nil {
		t.Fatalf("签发外链: %q %v %v", token, expiresAt, err)
	}
	if ttl := expiresAt.Sub(gtime.Now()); ttl < 6*24*time.Hour || ttl > 8*24*time.Hour {
		t.Fatalf("7 天外链有效期不符: %v", ttl)
	}
	if identity, err := session.ResolveIdentity(ctx, token); err != nil || identity == nil || identity.ID != target.Id {
		t.Fatalf("外链 token 应解析为用户: %+v %v", identity, err)
	}
	// 重新签发应吊销旧外链 token
	token, _, err = usersvc.IssueAccessToken(ctx, target.Id, caller.Id, true, 7)
	if err != nil {
		t.Fatalf("重新签发外链: %v", err)
	}
	if identity, err := session.ResolveIdentity(ctx, token); err != nil || identity == nil || identity.ID != target.Id {
		t.Fatalf("新外链 token 应可用: %+v %v", identity, err)
	}
	if _, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, target.Id).
		Data(do.SysUser{Status: 0}).
		Update(); err != nil {
		t.Fatalf("停用用户: %v", err)
	}
	if identity, err := session.ResolveIdentity(ctx, token); err != nil || identity != nil {
		t.Fatalf("停用后外链应失效: %+v %v", identity, err)
	}
	if _, err = dao.SysUser.Ctx(ctx).
		Where(dao.SysUser.Columns().Id, target.Id).
		Data(do.SysUser{Status: 1}).
		Update(); err != nil {
		t.Fatalf("恢复用户: %v", err)
	}

	if _, err = usersvc.Remove(ctx, []string{caller.Id}, caller.Id, false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("删除自己应 403,得到 %v", err)
	}
	if _, err = usersvc.Remove(ctx, nil, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空列表应 400,得到 %v", err)
	}
	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = "id"
	}
	if _, err = usersvc.Remove(ctx, tooMany, caller.Id, true); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("超过 100 个应 400,得到 %v", err)
	}
	if _, err = usersvc.Remove(ctx, []string{"missing"}, caller.Id, true); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在用户应 404,得到 %v", err)
	}

	// 分页参数越界时回落默认值
	page, err := usersvc.Page(ctx, "", 0, 1000, nil, true)
	if err != nil || page.Total < 2 {
		t.Fatalf("分页默认值异常: %+v %v", page, err)
	}
}

func hasUser(rows []usersvc.Row, id string) bool {
	for _, row := range rows {
		if row.User.Id == id {
			return true
		}
	}
	return false
}
