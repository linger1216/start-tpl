// Package user 实现用户分页、维护与角色/部门分配。
package user

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/authz"
)

type Row struct {
	User            entity.SysUser
	DepartmentIDs   []string
	DepartmentNames []string
	RoleIDs         []string
	RoleNames       []string
}

type Stats struct {
	Total    int
	Assigned int
}

type PageInput struct {
	Keyword   string
	Page      int
	PageSize  int
	ShowPhone bool
}

type PageResult struct {
	Items []Row
	Total int
	Stats Stats
}

func Page(ctx context.Context, in PageInput) (*PageResult, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PageSize < 1 || in.PageSize > 100 {
		in.PageSize = 20
	}
	cols := dao.SysUser.Columns()
	base := dao.SysUser.Ctx(ctx).WhereNull(cols.DeletedAt)
	keyword := strings.TrimSpace(in.Keyword)
	if keyword != "" {
		pattern := "%" + keyword + "%"
		base = base.Where("(name LIKE ? OR email LIKE ?)", pattern, pattern)
	}
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := base.OrderAsc(cols.Name).OrderAsc(cols.Email).OrderAsc(cols.Id).
		Page(in.Page, in.PageSize).All()
	if err != nil {
		return nil, err
	}
	items, err := rowsOf(ctx, records, in.ShowPhone)
	if err != nil {
		return nil, err
	}
	stats, err := statsOf(ctx)
	if err != nil {
		return nil, err
	}
	return &PageResult{Items: items, Total: total, Stats: stats}, nil
}

func List(ctx context.Context, showPhone bool) ([]Row, error) {
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereNull(cols.DeletedAt).
		OrderAsc(cols.Name).OrderAsc(cols.Email).OrderAsc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	return rowsOf(ctx, records, showPhone)
}

func Create(ctx context.Context, name, email, plainPassword, actorID string) (*entity.SysUser, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "姓名不能为空")
	}
	if email == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "邮箱不能为空")
	}
	if len([]rune(plainPassword)) < 8 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "密码至少8位")
	}
	if err := assertEmailFree(ctx, email, ""); err != nil {
		return nil, err
	}
	hash, err := password.Hash(plainPassword)
	if err != nil {
		return nil, err
	}
	userID := ids.New()
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Data(do.SysUser{
			Id:        userID,
			Name:      name,
			Email:     email,
			CreatedBy: nullableActor(actorID),
			UpdatedBy: nullableActor(actorID),
		}).Insert(); err != nil {
			return err
		}
		_, err := dao.SysAccount.Ctx(ctx).TX(tx).Data(do.SysAccount{
			Id:         ids.New(),
			AccountId:  email,
			ProviderId: "credential",
			UserId:     userID,
			Password:   hash,
			CreatedBy:  nullableActor(actorID),
			UpdatedBy:  nullableActor(actorID),
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}
	return getUser(ctx, userID)
}

type UpdateInput struct {
	ID            string
	Name          string
	Email         string
	Phone         *string
	Image         *string
	EmailVerified bool
	RoleIDs       []string
	DepartmentIDs []string
	CallerID      string
	CallerIsAdmin bool
}

func Update(ctx context.Context, in UpdateInput) error {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if name == "" {
		return gerror.NewCode(consts.CodeBadRequest, "姓名不能为空")
	}
	if email == "" {
		return gerror.NewCode(consts.CodeBadRequest, "邮箱不能为空")
	}
	targetIsAdmin, err := authz.IsAdmin(ctx, in.ID)
	if err != nil {
		return err
	}
	if targetIsAdmin && !in.CallerIsAdmin {
		return gerror.NewCode(consts.CodeForbidden, "只有系统管理员才能修改管理员账号")
	}
	if err = assertEmailFree(ctx, email, in.ID); err != nil {
		return err
	}
	roleIDs, err := aliveIDs(ctx, dao.SysRole.Ctx(ctx), dao.SysRole.Columns().Id, in.RoleIDs, "这些角色不存在(可能刚被删掉):")
	if err != nil {
		return err
	}
	deptIDs, err := aliveIDs(ctx, dao.SysDept.Ctx(ctx), dao.SysDept.Columns().Id, in.DepartmentIDs, "这些部门不存在(可能刚被删掉):")
	if err != nil {
		return err
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		data := do.SysUser{
			Name:          name,
			Email:         email,
			EmailVerified: boolInt(in.EmailVerified),
			Image:         nullableUpdate(in.Image),
			UpdatedBy:     nullableActor(in.CallerID),
		}
		if in.Phone != nil {
			data.Phone = nullableUpdate(in.Phone)
		}
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Where(dao.SysUser.Columns().Id, in.ID).Data(data).Update(); err != nil {
			return err
		}
		// credential 账号的 account_id 必须跟随登录邮箱,否则账号表与用户表会漂移。
		accountCols := dao.SysAccount.Columns()
		if _, err := dao.SysAccount.Ctx(ctx).TX(tx).
			Where(accountCols.UserId, in.ID).
			Where(accountCols.ProviderId, "credential").
			Data(do.SysAccount{AccountId: email, UpdatedBy: nullableActor(in.CallerID)}).
			Update(); err != nil {
			return err
		}
		if err := replaceRolesTx(ctx, tx, in.ID, roleIDs); err != nil {
			return err
		}
		return diffDepartmentsTx(ctx, tx, in.ID, deptIDs)
	})
	if err != nil {
		return err
	}
	authz.Invalidate()
	return nil
}

func Remove(ctx context.Context, userIDs []string, callerID string, callerIsAdmin bool) (int, error) {
	if len(userIDs) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个账号")
	}
	if len(userIDs) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 个账号")
	}
	for _, id := range userIDs {
		if id == callerID {
			return 0, gerror.NewCode(consts.CodeForbidden, "不能删除当前登录的账号")
		}
		admin, err := authz.IsAdmin(ctx, id)
		if err != nil {
			return 0, err
		}
		if admin && !callerIsAdmin {
			return 0, gerror.NewCode(consts.CodeForbidden, "不能删除管理员账号")
		}
	}
	rows, err := usersByIDsAny(ctx, userIDs)
	if err != nil {
		return 0, err
	}
	if len(rows) != uniqueCount(userIDs) {
		return 0, gerror.NewCode(consts.CodeNotFound, "有账号不存在(可能已被删除)")
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, item := range rows {
			if _, err := dao.SysSession.Ctx(ctx).TX(tx).Where(dao.SysSession.Columns().UserId, item.Id).Unscoped().Delete(); err != nil {
				return err
			}
			if _, err := dao.SysAccount.Ctx(ctx).TX(tx).Where(dao.SysAccount.Columns().UserId, item.Id).Unscoped().Delete(); err != nil {
				return err
			}
			if _, err := dao.SysUserDept.Ctx(ctx).TX(tx).Where(dao.SysUserDept.Columns().UserId, item.Id).Unscoped().Delete(); err != nil {
				return err
			}
			ruleCols := dao.SysCasbinRule.Columns()
			if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).
				Where(ruleCols.Ptype, "g").
				Where(ruleCols.V0, "user:"+item.Id).
				Delete(); err != nil {
				return err
			}
			if _, err := dao.SysUser.Ctx(ctx).TX(tx).Where(dao.SysUser.Columns().Id, item.Id).Data(do.SysUser{
				DeletedAt: gtime.Now(),
				UpdatedBy: nullableActor(callerID),
				Email:     softdelete.Tombstone(item.Email, item.Id, 255),
			}).Update(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	authz.Invalidate()
	return len(rows), nil
}

type RoleRef struct {
	RoleID   string
	RoleName string
}

func Roles(ctx context.Context, userID string) ([]RoleRef, error) {
	roleIDs, err := roleIDsOfUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(roleIDs) == 0 {
		return []RoleRef{}, nil
	}
	cols := dao.SysRole.Columns()
	records, err := dao.SysRole.Ctx(ctx).
		WhereIn(cols.Id, roleIDs).
		WhereNull(cols.DeletedAt).
		OrderAsc(cols.Sort).
		OrderAsc(cols.Name).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]RoleRef, 0, len(records))
	for _, record := range records {
		var role entity.SysRole
		if err = record.Struct(&role); err != nil {
			return nil, err
		}
		out = append(out, RoleRef{RoleID: role.Id, RoleName: role.Name})
	}
	return out, nil
}

func rowsOf(ctx context.Context, records []gdb.Record, showPhone bool) ([]Row, error) {
	rows := make([]Row, 0, len(records))
	userIDs := make([]string, 0, len(records))
	for _, record := range records {
		var user entity.SysUser
		if err := record.Struct(&user); err != nil {
			return nil, err
		}
		if !showPhone {
			user.Phone = ""
		}
		rows = append(rows, Row{User: user})
		userIDs = append(userIDs, user.Id)
	}
	if len(userIDs) == 0 {
		return rows, nil
	}
	depts, err := departmentsOf(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	roles, err := rolesOf(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].DepartmentIDs = depts[rows[i].User.Id].IDs
		rows[i].DepartmentNames = depts[rows[i].User.Id].Names
		rows[i].RoleIDs = roles[rows[i].User.Id].IDs
		rows[i].RoleNames = roles[rows[i].User.Id].Names
		if rows[i].DepartmentIDs == nil {
			rows[i].DepartmentIDs = []string{}
			rows[i].DepartmentNames = []string{}
		}
		if rows[i].RoleIDs == nil {
			rows[i].RoleIDs = []string{}
			rows[i].RoleNames = []string{}
		}
	}
	return rows, nil
}

type refs struct {
	IDs   []string
	Names []string
}

func departmentsOf(ctx context.Context, userIDs []string) (map[string]refs, error) {
	records, err := dao.SysUserDept.Ctx(ctx).
		LeftJoin("sys_dept", "sys_dept.id = sys_user_dept.department_id").
		Fields("sys_user_dept.user_id, sys_dept.id AS dept_id, sys_dept.name AS dept_name").
		WhereIn("sys_user_dept.user_id", userIDs).
		WhereNull("sys_dept.deleted_at").
		All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]refs)
	for _, record := range records {
		userID := record["user_id"].String()
		item := out[userID]
		item.IDs = append(item.IDs, record["dept_id"].String())
		item.Names = append(item.Names, record["dept_name"].String())
		out[userID] = item
	}
	return out, nil
}

func rolesOf(ctx context.Context, userIDs []string) (map[string]refs, error) {
	ruleCols := dao.SysCasbinRule.Columns()
	keys := make([]string, 0, len(userIDs))
	for _, id := range userIDs {
		keys = append(keys, "user:"+id)
	}
	records, err := dao.SysCasbinRule.Ctx(ctx).
		Where(ruleCols.Ptype, "g").
		WhereIn(ruleCols.V0, keys).
		WhereLike(ruleCols.V1, "role:%").
		All()
	if err != nil {
		return nil, err
	}
	roleCols := dao.SysRole.Columns()
	roleRecords, err := dao.SysRole.Ctx(ctx).WhereNull(roleCols.DeletedAt).All()
	if err != nil {
		return nil, err
	}
	nameOf := make(map[string]string, len(roleRecords))
	for _, record := range roleRecords {
		nameOf[record[roleCols.Id].String()] = record[roleCols.Name].String()
	}
	out := make(map[string]refs)
	for _, record := range records {
		userID := strings.TrimPrefix(record[ruleCols.V0].String(), "user:")
		roleID := strings.TrimPrefix(record[ruleCols.V1].String(), "role:")
		name, ok := nameOf[roleID]
		if !ok {
			continue
		}
		item := out[userID]
		item.IDs = append(item.IDs, roleID)
		item.Names = append(item.Names, name)
		out[userID] = item
	}
	return out, nil
}

func statsOf(ctx context.Context) (Stats, error) {
	userCols := dao.SysUser.Columns()
	total, err := dao.SysUser.Ctx(ctx).WhereNull(userCols.DeletedAt).Count()
	if err != nil {
		return Stats{}, err
	}
	ruleCols := dao.SysCasbinRule.Columns()
	roleCols := dao.SysRole.Columns()
	roleRecords, err := dao.SysRole.Ctx(ctx).WhereNull(roleCols.DeletedAt).Fields(roleCols.Id).All()
	if err != nil {
		return Stats{}, err
	}
	aliveRoles := make(map[string]bool, len(roleRecords))
	for _, record := range roleRecords {
		aliveRoles[record[roleCols.Id].String()] = true
	}
	rules, err := dao.SysCasbinRule.Ctx(ctx).
		Where(ruleCols.Ptype, "g").
		WhereLike(ruleCols.V0, "user:%").
		WhereLike(ruleCols.V1, "role:%").
		Fields(ruleCols.V0, ruleCols.V1).
		All()
	if err != nil {
		return Stats{}, err
	}
	assigned := make(map[string]bool)
	for _, record := range rules {
		roleID := strings.TrimPrefix(record[ruleCols.V1].String(), "role:")
		if aliveRoles[roleID] {
			assigned[strings.TrimPrefix(record[ruleCols.V0].String(), "user:")] = true
		}
	}
	return Stats{Total: total, Assigned: len(assigned)}, nil
}

func replaceRolesTx(ctx context.Context, tx gdb.TX, userID string, roleIDs []string) error {
	cols := dao.SysCasbinRule.Columns()
	if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		Delete(); err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Data(do.SysCasbinRule{
			Id:    ids.New(),
			Ptype: "g",
			V0:    "user:" + userID,
			V1:    "role:" + roleID,
			V2:    "",
		}).Insert(); err != nil {
			return err
		}
	}
	return nil
}

func diffDepartmentsTx(ctx context.Context, tx gdb.TX, userID string, deptIDs []string) error {
	cols := dao.SysUserDept.Columns()
	records, err := dao.SysUserDept.Ctx(ctx).TX(tx).Where(cols.UserId, userID).Fields(cols.DepartmentId).All()
	if err != nil {
		return err
	}
	current := make(map[string]bool, len(records))
	for _, record := range records {
		current[record[cols.DepartmentId].String()] = true
	}
	target := make(map[string]bool, len(deptIDs))
	for _, id := range deptIDs {
		target[id] = true
	}
	for id := range current {
		if !target[id] {
			if _, err := dao.SysUserDept.Ctx(ctx).TX(tx).
				Where(cols.UserId, userID).Where(cols.DepartmentId, id).Unscoped().Delete(); err != nil {
				return err
			}
		}
	}
	for id := range target {
		if !current[id] {
			if _, err := dao.SysUserDept.Ctx(ctx).TX(tx).Data(do.SysUserDept{
				Id:           ids.New(),
				DepartmentId: id,
				UserId:       userID,
			}).Insert(); err != nil {
				return err
			}
		}
	}
	return nil
}

func aliveIDs(ctx context.Context, model *gdb.Model, idColumn string, requested []string, message string) ([]string, error) {
	idsValue := unique(requested)
	if len(idsValue) == 0 {
		return []string{}, nil
	}
	records, err := model.Ctx(ctx).WhereIn(idColumn, idsValue).WhereNull("deleted_at").Fields(idColumn).All()
	if err != nil {
		return nil, err
	}
	found := make(map[string]bool, len(records))
	for _, record := range records {
		found[record[idColumn].String()] = true
	}
	var missing []string
	for _, id := range idsValue {
		if !found[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		return nil, gerror.NewCode(consts.CodeBadRequest, message+strings.Join(missing, ","))
	}
	return idsValue, nil
}

func roleIDsOfUser(ctx context.Context, userID string) ([]string, error) {
	cols := dao.SysCasbinRule.Columns()
	records, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		WhereLike(cols.V1, "role:%").
		Fields(cols.V1).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	for _, record := range records {
		out = append(out, strings.TrimPrefix(record[cols.V1].String(), "role:"))
	}
	return out, nil
}

func assertEmailFree(ctx context.Context, email, exceptID string) error {
	cols := dao.SysUser.Columns()
	model := dao.SysUser.Ctx(ctx).Where(cols.Email, email).WhereNull(cols.DeletedAt)
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		if exceptID == "" {
			return gerror.NewCodef(consts.CodeConflict, "邮箱 %s 已经被占用", email)
		}
		return gerror.NewCodef(consts.CodeConflict, "邮箱 %s 已经被别人占用", email)
	}
	return nil
}

func usersByIDsAny(ctx context.Context, userIDs []string) ([]entity.SysUser, error) {
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).Unscoped().WhereIn(cols.Id, unique(userIDs)).All()
	if err != nil {
		return nil, err
	}
	out := make([]entity.SysUser, 0, len(records))
	for _, record := range records {
		var user entity.SysUser
		if err = record.Struct(&user); err != nil {
			return nil, err
		}
		out = append(out, user)
	}
	return out, nil
}

func getUser(ctx context.Context, id string) (*entity.SysUser, error) {
	cols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "账号不存在(可能已被删除)")
	}
	var user entity.SysUser
	if err = record.Struct(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func unique(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func uniqueCount(items []string) int {
	return len(unique(items))
}

func nullableActor(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}

func nullableUpdate(value *string) interface{} {
	if value == nil || strings.TrimSpace(*value) == "" {
		return gdb.Raw("NULL")
	}
	return strings.TrimSpace(*value)
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
