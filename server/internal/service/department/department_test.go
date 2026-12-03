package department_test

import (
	"crypto/rand"
	"encoding/hex"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gctx"

	"stacktpl/server/internal/config"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/do"
	deptsvc "stacktpl/server/internal/service/department"
)

func TestDepartmentCRUD(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过部门集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)

	parent, err := deptsvc.Create(ctx, "", nil, "测试部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	child, err := deptsvc.Create(ctx, "", &parent.Id, "测试子部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建子部门: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysDept.Columns()
		_, _ = dao.SysDept.Ctx(ctx).Where(cols.Id, child.Id).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(cols.Id, parent.Id).Unscoped().Delete()
	})

	// 同级重名
	if _, err = deptsvc.Create(ctx, "", nil, parent.Name, nil); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同级重名应 409,得到 %v", err)
	}
	if _, err = deptsvc.Create(ctx, "", nil, "", nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空名称应 400,得到 %v", err)
	}
	if _, err = deptsvc.Create(ctx, "", ptr("missing"), "无父部门"+suffix, nil); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("父部门不存在应 404,得到 %v", err)
	}
	if updated, err := deptsvc.Update(ctx, "", parent.Id, nil, parent.Name+"改", true, nil); err != nil || updated.Name != parent.Name+"改" {
		t.Fatalf("更新部门: %+v %v", updated, err)
	}
	if _, err = deptsvc.Update(ctx, "", "missing", nil, "x", true, nil); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("更新不存在应 404,得到 %v", err)
	}
	// 不能挂到自己下面
	if _, err = deptsvc.Update(ctx, "", parent.Id, &parent.Id, parent.Name, true, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("挂到自己应 400,得到 %v", err)
	}
	// 有子部门时拒绝删除
	if err = deptsvc.Remove(ctx, parent.Id, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有子部门应 412,得到 %v", err)
	}
	if _, err = deptsvc.Reorder(ctx, &parent.Id, []string{child.Id}); err != nil {
		t.Fatalf("重排: %v", err)
	}
	if _, err = deptsvc.Reorder(ctx, &parent.Id, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("空排序应 400,得到 %v", err)
	}
	if _, err = deptsvc.Reorder(ctx, &parent.Id, []string{child.Id, "extra"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("多余节点应 400,得到 %v", err)
	}
	if _, err = deptsvc.Reorder(ctx, &parent.Id, []string{"extra"}); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("等量非子节点应 400,得到 %v", err)
	}
	if updated, err := deptsvc.Update(ctx, "", child.Id, nil, child.Name, true, nil); err != nil || updated.ParentId != "" {
		t.Fatalf("移动到顶层: %+v %v", updated, err)
	}
	if err = deptsvc.Remove(ctx, child.Id, ""); err != nil {
		t.Fatalf("删除子部门: %v", err)
	}
	if err = deptsvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("删除部门: %v", err)
	}
}

func ptr(value string) *string {
	return &value
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func TestDepartmentTreeAndMembers(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过部门集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	userID := randomHex(16)
	secondUserID := randomHex(16)
	roleID := randomHex(16)

	parent, err := deptsvc.Create(ctx, "", nil, "成员部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建部门: %v", err)
	}
	child, err := deptsvc.Create(ctx, "", &parent.Id, "成员子部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建子部门: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: userID, Name: "部门成员" + suffix, Email: "dept-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入用户: %v", err)
	}
	if _, err = dao.SysUser.Ctx(ctx).Data(do.SysUser{
		Id: secondUserID, Name: "部门成员二" + suffix, Email: "dept2-" + suffix + "@example.com", Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入第二用户: %v", err)
	}
	if _, err = dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id: roleID, Name: "部门角色" + suffix, Sort: 99, Status: 1,
	}).Insert(); err != nil {
		t.Fatalf("插入角色: %v", err)
	}
	if _, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id: randomHex(16), Ptype: "g", V0: "user:" + userID, V1: "role:" + roleID, V2: "",
	}).Insert(); err != nil {
		t.Fatalf("插入角色关系: %v", err)
	}
	t.Cleanup(func() {
		deptCols := dao.SysDept.Columns()
		_, _ = dao.SysUserDept.Ctx(ctx).WhereIn(dao.SysUserDept.Columns().UserId, []string{userID, secondUserID}).Unscoped().Delete()
		_, _ = dao.SysCasbinRule.Ctx(ctx).Where(dao.SysCasbinRule.Columns().V0, "user:"+userID).Unscoped().Delete()
		_, _ = dao.SysUser.Ctx(ctx).WhereIn(dao.SysUser.Columns().Id, []string{userID, secondUserID}).Unscoped().Delete()
		_, _ = dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, roleID).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(deptCols.Id, child.Id).Unscoped().Delete()
		_, _ = dao.SysDept.Ctx(ctx).Where(deptCols.Id, parent.Id).Unscoped().Delete()
	})

	tree, err := deptsvc.Tree(ctx)
	if err != nil {
		t.Fatalf("部门树: %v", err)
	}
	foundParent, foundChild := false, false
	for _, row := range tree {
		if row.Id == parent.Id {
			foundParent = true
		}
		if row.Id == child.Id {
			foundChild = true
		}
	}
	if !foundParent || !foundChild {
		t.Fatalf("部门树缺少节点: %+v", tree)
	}

	if err = deptsvc.AddMember(ctx, child.Id, userID, ""); err != nil {
		t.Fatalf("加入部门: %v", err)
	}
	if err = deptsvc.AddMember(ctx, child.Id, secondUserID, ""); err != nil {
		t.Fatalf("加入第二成员: %v", err)
	}
	if err = deptsvc.AddMember(ctx, child.Id, userID, ""); err != nil {
		t.Fatalf("重复加入应幂等: %v", err)
	}
	if err = deptsvc.AddMember(ctx, child.Id, "missing", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在用户应 404,得到 %v", err)
	}
	if err = deptsvc.AddMember(ctx, "missing", userID, ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在部门应 404,得到 %v", err)
	}
	if _, err = deptsvc.Members(ctx, "missing"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("不存在部门成员应 404,得到 %v", err)
	}
	members, err := deptsvc.Members(ctx, child.Id)
	if err != nil || len(members) != 2 {
		t.Fatalf("部门成员不正确: %+v %v", members, err)
	}
	var roleMember, plainMember bool
	for _, member := range members {
		if member.UserID == userID && len(member.RoleNames) == 1 {
			roleMember = true
		}
		if member.UserID == secondUserID && len(member.RoleNames) == 0 {
			plainMember = true
		}
	}
	if !roleMember || !plainMember {
		t.Fatalf("成员角色名不正确: %+v", members)
	}
	if err = deptsvc.RemoveMember(ctx, child.Id, secondUserID); err != nil {
		t.Fatalf("移出第二成员: %v", err)
	}

	if err = deptsvc.Remove(ctx, child.Id, ""); gerror.Code(err).Code() != consts.CodePreconditionFailed.Code() {
		t.Fatalf("有成员应 412,得到 %v", err)
	}
	if err = deptsvc.RemoveMember(ctx, child.Id, userID); err != nil {
		t.Fatalf("移出成员: %v", err)
	}
	// 移出后应能重新加入(关联行硬删,不能占唯一键)
	if err = deptsvc.AddMember(ctx, child.Id, userID, ""); err != nil {
		t.Fatalf("重新加入部门: %v", err)
	}
	if err = deptsvc.RemoveMember(ctx, child.Id, userID); err != nil {
		t.Fatalf("再次移出成员: %v", err)
	}
	if members, err = deptsvc.Members(ctx, child.Id); err != nil || len(members) != 0 {
		t.Fatalf("移出后成员应为空: %+v %v", members, err)
	}
	if err = deptsvc.Remove(ctx, child.Id, ""); err != nil {
		t.Fatalf("删除子部门: %v", err)
	}
	if err = deptsvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("删除部门: %v", err)
	}
	if err = deptsvc.Remove(ctx, parent.Id, ""); err != nil {
		t.Fatalf("重复删除应静默成功: %v", err)
	}
}

func TestDepartmentCannotMoveUnderDescendant(t *testing.T) {
	cfg, err := config.Load()
	if err != nil || cfg.DatabaseURL == "" {
		t.Skip("未配置 DATABASE_URL,跳过部门集成测试")
	}
	if err = config.ApplyDB(cfg.DatabaseURL); err != nil {
		t.Fatalf("ApplyDB: %v", err)
	}
	ctx := gctx.New()
	suffix := randomHex(4)
	root, err := deptsvc.Create(ctx, "", nil, "环部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建根部门: %v", err)
	}
	mid, err := deptsvc.Create(ctx, "", &root.Id, "环中部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建中间部门: %v", err)
	}
	leaf, err := deptsvc.Create(ctx, "", &mid.Id, "环叶部门"+suffix, nil)
	if err != nil {
		t.Fatalf("创建叶子部门: %v", err)
	}
	t.Cleanup(func() {
		cols := dao.SysDept.Columns()
		for _, id := range []string{leaf.Id, mid.Id, root.Id} {
			_, _ = dao.SysDept.Ctx(ctx).Where(cols.Id, id).Unscoped().Delete()
		}
	})
	if _, err = deptsvc.Update(ctx, "", root.Id, &leaf.Id, root.Name, true, nil); gerror.Code(err).Code() != consts.CodeBadRequest.Code() {
		t.Fatalf("挂到后代下应 400,得到 %v", err)
	}
	if _, err = deptsvc.Update(ctx, "", leaf.Id, &root.Id, leaf.Name, true, nil); err != nil {
		t.Fatalf("挂到祖先的直接子级应允许: %v", err)
	}
}
