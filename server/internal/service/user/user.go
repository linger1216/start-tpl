// Package user 实现用户分页、维护与角色/部门分配。
package user

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/mailer"
	"stacktpl/server/internal/library/password"
	"stacktpl/server/internal/library/session"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

// Row 汇总用户及其关联的角色、部门，供列表和详情共用。
type Row struct {
	User            entity.SysUser // 用户基础资料
	DepartmentIDs   []string       // 关联部门的标识列表
	DepartmentNames []string       // 关联部门的名称列表
	RoleIDs         []string       // 关联角色的标识列表
	RoleNames       []string       // 关联角色的名称列表
	LockedUntil     *gtime.Time    // 登录失败锁定到期时间
}

// Stats 是用户列表页使用的全局统计。
type Stats struct {
	Total    int // 总数量
	Assigned int
}

// PageResult 将当前页、筛选总数和全局统计一起返回。
type PageResult struct {
	Items    []Row // 当前结果中的条目
	Total    int   // 总数量
	Page     int   // 实际页码(已按服务端规则校正)
	PageSize int   // 实际每页条数(已按服务端规则校正)
	Stats    Stats
}

// Page 查询用户分页，showPhone 控制结果是否包含电话号码。
func Page(ctx context.Context, keyword string, page, pageSize int, status *int, showPhone bool) (*PageResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	cols := dao.SysUser.Columns()
	base := dao.SysUser.Ctx(ctx).WhereNull(cols.DeletedAt)
	if status != nil && *status != 0 && *status != 1 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	keyword = strings.TrimSpace(keyword)
	if status != nil {
		base = base.Where(cols.Status, *status)
	}
	if keyword != "" {
		pattern := "%" + convert.EscapeLike(keyword) + "%"
		base = base.Where("(name LIKE ? ESCAPE '!' OR email LIKE ? ESCAPE '!')", pattern, pattern)
	}
	total, err := base.Clone().Count()
	if err != nil {
		return nil, err
	}
	records, err := base.OrderAsc(cols.Name).OrderAsc(cols.Email).OrderAsc(cols.Id).
		Page(page, pageSize).All()
	if err != nil {
		return nil, err
	}
	items, err := rowsFromRecords(ctx, records, showPhone)
	if err != nil {
		return nil, err
	}
	stats, err := userStats(ctx)
	if err != nil {
		return nil, err
	}
	return &PageResult{Items: items, Total: total, Page: page, PageSize: pageSize, Stats: stats}, nil
}

// Get 读取单个用户及其角色/部门,供个人资料页复用。
func GetByID(ctx context.Context, id string, showPhone bool) (*Row, error) {
	user, err := findUser(ctx, id)
	if err != nil {
		return nil, err
	}
	if !showPhone {
		user.Phone = ""
	}
	depts, err := departmentRefsOfUsers(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	lockouts, err := LockoutMap(ctx, []string{user.Email})
	if err != nil {
		return nil, err
	}
	roles, err := roleRefsOfUsers(ctx, []string{id})
	if err != nil {
		return nil, err
	}
	targetDepts := depts[id]
	targetRoles := roles[id]
	return &Row{
		User:            *user,
		DepartmentIDs:   emptyIfNil(targetDepts.IDs),
		DepartmentNames: emptyIfNil(targetDepts.Names),
		RoleIDs:         emptyIfNil(targetRoles.IDs),
		RoleNames:       emptyIfNil(targetRoles.Names),
		LockedUntil:     lockouts[strings.ToLower(user.Email)],
	}, nil
}

// List 按名称和邮箱列出用户，showPhone 控制电话号码可见性。
func List(ctx context.Context, showPhone bool) ([]Row, error) {
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).WhereNull(cols.DeletedAt).
		OrderAsc(cols.Name).OrderAsc(cols.Email).OrderAsc(cols.Id).All()
	if err != nil {
		return nil, err
	}
	return rowsFromRecords(ctx, records, showPhone)
}

// Create 在同一事务内创建用户和密码账号。
func Create(ctx context.Context, name, email, plainPassword, actorID string) (*entity.SysUser, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if err := validateUserProfile(name, email, nil, nil); err != nil {
		return nil, err
	}
	if err := validatePasswordPolicy(plainPassword); err != nil {
		return nil, err
	}
	if err := assertEmailFree(ctx, email, ""); err != nil {
		return nil, err
	}
	hash, err := password.Hash(plainPassword)
	if err != nil {
		return nil, err
	}
	userID := ids.New()
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Data(do.SysUser{
			Id:        userID,
			Name:      name,
			Email:     email,
			CreatedBy: convert.NullableActor(actorID),
			UpdatedBy: convert.NullableActor(actorID),
		}).Insert(); err != nil {
			return err
		}
		_, err := dao.SysAccount.Ctx(ctx).TX(tx).Data(do.SysAccount{
			Id:         ids.New(),
			Identifier: email,
			Provider:   "credential",
			UserId:     userID,
			Password:   hash,
			CreatedBy:  convert.NullableActor(actorID),
			UpdatedBy:  convert.NullableActor(actorID),
		}).Insert()
		return err
	})
	if err != nil {
		return nil, err
	}
	return findUser(ctx, userID)
}

// Update 同步用户资料、登录邮箱以及角色和部门关系。
func Update(
	ctx context.Context,
	id, name, email string,
	phone, image *string,
	status *int,
	emailVerified *bool,
	roleIDs, departmentIDs []string,
	callerID string,
	callerIsAdmin bool,
) error {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if err := validateUserProfile(name, email, phone, image); err != nil {
		return err
	}
	if status != nil && *status != 0 && *status != 1 {
		return gerror.NewCode(consts.CodeBadRequest, "状态只能是 0 或 1")
	}
	if status != nil && *status == 0 && id == callerID {
		return gerror.NewCode(consts.CodeBadRequest, "不能停用当前登录的账号")
	}
	targetIsAdmin, err := permission.IsAdmin(ctx, id)
	if err != nil {
		return err
	}
	if targetIsAdmin && !callerIsAdmin {
		return gerror.NewCode(consts.CodeForbidden, "只有系统管理员才能修改管理员账号")
	}
	if err = assertEmailFree(ctx, email, id); err != nil {
		return err
	}
	if roleIDs != nil {
		roleIDs, err = assertAliveIDs(ctx, dao.SysRole.Ctx(ctx), dao.SysRole.Columns().Id, roleIDs, "这些角色不存在(可能刚被删掉):")
		if err != nil {
			return err
		}
	}
	var deptIDs []string
	if departmentIDs != nil {
		deptIDs, err = assertAliveIDs(ctx, dao.SysDept.Ctx(ctx), dao.SysDept.Columns().Id, departmentIDs, "这些部门不存在(可能刚被删掉):")
		if err != nil {
			return err
		}
	}
	// 用户、登录账号和角色/部门关系必须一起更新；先锁住目标用户。
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		userCols := dao.SysUser.Columns()
		target, err := dao.SysUser.Ctx(ctx).TX(tx).Where(userCols.Id, id).Fields(userCols.Id).LockUpdate().One()
		if err != nil {
			return err
		}
		if target.IsEmpty() {
			return gerror.NewCode(consts.CodeNotFound, "用户不存在")
		}
		if roleIDs != nil {
			// 同时检查原角色与新角色，防止通过编辑用户移除管理员角色。
			previous, err := directRoleIDsOfUser(ctx, id)
			if err != nil {
				return err
			}
			if err := permission.RequireRoleMembershipChange(ctx, callerID, append(previous, roleIDs...)...); err != nil {
				return err
			}
		}
		data := do.SysUser{
			Name:      name,
			Email:     email,
			UpdatedBy: convert.NullableActor(callerID),
		}
		if emailVerified != nil {
			data.EmailVerified = boolToInt(*emailVerified)
		}
		if image != nil {
			data.Image = convert.NullableString(image)
		}
		if phone != nil {
			data.Phone = convert.NullableString(phone)
		}
		if status != nil {
			data.Status = *status
		}
		if _, err := dao.SysUser.Ctx(ctx).TX(tx).Where(dao.SysUser.Columns().Id, id).Data(data).Update(); err != nil {
			return err
		}
		// credential 账号的 account_id 必须跟随登录邮箱,否则账号表与用户表会漂移。
		accountCols := dao.SysAccount.Columns()
		if _, err := dao.SysAccount.Ctx(ctx).TX(tx).
			Where(accountCols.UserId, id).
			Where(accountCols.Provider, "credential").
			Data(do.SysAccount{Identifier: email, UpdatedBy: convert.NullableActor(callerID)}).
			Update(); err != nil {
			return err
		}
		if roleIDs != nil {
			if err := replaceUserRolesTx(ctx, tx, id, roleIDs); err != nil {
				return err
			}
		}
		if departmentIDs == nil {
			return nil
		}
		return syncUserDepartmentsTx(ctx, tx, id, deptIDs)
	})
	if err != nil {
		return err
	}
	permission.InvalidateCache()
	if status != nil && *status == 0 {
		// 停用即踢下线
		if err := session.RevokeOtherSessions(ctx, id, ""); err != nil {
			return err
		}
	}
	return nil
}

// IssueAccessToken 为用户签发演示外链 token(会话);days 为 0 时用默认长期有效期。
func IssueAccessToken(ctx context.Context, userID, actorID string, actorIsAdmin bool, days int) (string, *gtime.Time, error) {
	user, err := findUser(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	if user.Status != 1 {
		return "", nil, gerror.NewCode(consts.CodeBadRequest, "账号已停用,不能签发外链")
	}
	admin, err := permission.IsAdmin(ctx, userID)
	if err != nil {
		return "", nil, err
	}
	if admin && !actorIsAdmin {
		return "", nil, gerror.NewCode(consts.CodeForbidden, "只有系统管理员才能为管理员账号签发外链")
	}
	if err := session.RevokeAccessTokens(ctx, userID); err != nil {
		return "", nil, err
	}
	ttl := session.AccessTokenTTL
	if days > 0 {
		if days > 3650 {
			days = 3650
		}
		ttl = time.Duration(days) * 24 * time.Hour
	}
	return session.CreateSessionWithTTL(ctx, userID, ttl, "", "access-token")
}

// ResetPassword 管理员重置他人密码,成功后吊销该用户全部会话。
func ResetPassword(ctx context.Context, userID, newPassword, actorID string, actorIsAdmin bool) error {
	if userID == actorID {
		return gerror.NewCode(consts.CodeForbidden, "不能重置当前登录账号的密码,请使用个人资料修改")
	}
	if err := validatePasswordPolicy(newPassword); err != nil {
		return err
	}
	user, err := findUser(ctx, userID)
	if err != nil {
		return err
	}
	admin, err := permission.IsAdmin(ctx, userID)
	if err != nil {
		return err
	}
	if admin && !actorIsAdmin {
		return gerror.NewCode(consts.CodeForbidden, "只有系统管理员才能修改管理员账号")
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return ResetCredentialsTx(ctx, tx, user.Id, user.Email, hash, actorID)
	})
	if err != nil {
		return err
	}
	if err = mailer.SendNotice(ctx, user.Email, "密码已重置", "管理员已重置你的账号密码,请使用新密码登录。如非本人操作,请立即联系管理员。"); err != nil {
		g.Log().Warningf(ctx, "发送密码重置通知失败: %v", err)
	}
	return nil
}

// Remove 删除用户及其关联数据，并保护管理员账号。
func Remove(ctx context.Context, userIDs []string, callerID string, callerIsAdmin bool) (int, error) {
	if len(userIDs) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个账号")
	}
	if len(userIDs) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 个账号")
	}
	// 逐项处理用户标识。
	for _, id := range userIDs {
		if id == callerID {
			return 0, gerror.NewCode(consts.CodeForbidden, "不能删除当前登录的账号")
		}
		admin, err := permission.IsAdmin(ctx, id)
		if err != nil {
			return 0, err
		}
		if admin && !callerIsAdmin {
			return 0, gerror.NewCode(consts.CodeForbidden, "不能删除管理员账号")
		}
	}
	rows, err := findUsersIncludingDeleted(ctx, userIDs)
	if err != nil {
		return 0, err
	}
	if len(rows) != countUniqueStrings(userIDs) {
		return 0, gerror.NewCode(consts.CodeNotFound, "有账号不存在(可能已被删除)")
	}
	// 固定加锁顺序,降低并发删除时的死锁概率。
	sort.Slice(rows, func(i, j int) bool { return rows[i].Id < rows[j].Id })

	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 逐项处理结果行。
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
			if _, err := dao.SysVerification.Ctx(ctx).TX(tx).Where(dao.SysVerification.Columns().UserId, item.Id).Delete(); err != nil {
				return err
			}
			ruleCols := dao.SysCasbinRule.Columns()
			if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).
				Where(ruleCols.Ptype, "g").
				Where(ruleCols.V0, "user:"+item.Id).
				Unscoped().Delete(); err != nil {
				return err
			}
			if _, err := dao.SysUser.Ctx(ctx).TX(tx).Where(dao.SysUser.Columns().Id, item.Id).Data(do.SysUser{
				DeletedAt: gtime.Now(),
				UpdatedBy: convert.NullableActor(callerID),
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
	permission.InvalidateCache()
	return len(rows), nil
}

type RoleRef struct {
	RoleID   string
	RoleName string
}

func DirectRoles(ctx context.Context, userID string) ([]RoleRef, error) {
	roleIDs, err := directRoleIDsOfUser(ctx, userID)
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
	// 逐项处理查询结果。
	for _, record := range records {
		var role entity.SysRole
		if err = record.Struct(&role); err != nil {
			return nil, err
		}
		out = append(out, RoleRef{RoleID: role.Id, RoleName: role.Name})
	}
	return out, nil
}

func rowsFromRecords(ctx context.Context, records []gdb.Record, showPhone bool) ([]Row, error) {
	rows := make([]Row, 0, len(records))
	userIDs := make([]string, 0, len(records))
	// 逐项处理查询结果。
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
	depts, err := departmentRefsOfUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	roles, err := roleRefsOfUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	emails := make([]string, 0, len(rows))
	for i := range rows {
		emails = append(emails, rows[i].User.Email)
	}
	lockouts, err := LockoutMap(ctx, emails)
	if err != nil {
		return nil, err
	}
	// 逐项处理结果行。
	for i := range rows {
		rows[i].DepartmentIDs = depts[rows[i].User.Id].IDs
		rows[i].DepartmentNames = depts[rows[i].User.Id].Names
		rows[i].RoleIDs = roles[rows[i].User.Id].IDs
		rows[i].RoleNames = roles[rows[i].User.Id].Names
		rows[i].LockedUntil = lockouts[strings.ToLower(rows[i].User.Email)]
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

type idNameRefs struct {
	IDs   []string
	Names []string
}

func departmentRefsOfUsers(ctx context.Context, userIDs []string) (map[string]idNameRefs, error) {
	records, err := dao.SysUserDept.Ctx(ctx).
		LeftJoin("sys_dept", "sys_dept.id = sys_user_dept.department_id").
		Fields("sys_user_dept.user_id, sys_dept.id AS dept_id, sys_dept.name AS dept_name").
		WhereIn("sys_user_dept.user_id", userIDs).
		WhereNull("sys_dept.deleted_at").
		All()
	if err != nil {
		return nil, err
	}
	out := make(map[string]idNameRefs)
	// 逐项处理查询结果。
	for _, record := range records {
		userID := record["user_id"].String()
		item := out[userID]
		item.IDs = append(item.IDs, record["dept_id"].String())
		item.Names = append(item.Names, record["dept_name"].String())
		out[userID] = item
	}
	return out, nil
}

func roleRefsOfUsers(ctx context.Context, userIDs []string) (map[string]idNameRefs, error) {
	ruleCols := dao.SysCasbinRule.Columns()
	keys := make([]string, 0, len(userIDs))
	// 逐项处理用户标识。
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
	// 逐项处理roleRecords。
	for _, record := range roleRecords {
		nameOf[record[roleCols.Id].String()] = record[roleCols.Name].String()
	}
	out := make(map[string]idNameRefs)
	// 逐项处理查询结果。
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

func userStats(ctx context.Context) (Stats, error) {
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
	// 逐项处理roleRecords。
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
	// 逐项处理规则。
	for _, record := range rules {
		roleID := strings.TrimPrefix(record[ruleCols.V1].String(), "role:")
		if aliveRoles[roleID] {
			assigned[strings.TrimPrefix(record[ruleCols.V0].String(), "user:")] = true
		}
	}
	return Stats{Total: total, Assigned: len(assigned)}, nil
}

func replaceUserRolesTx(ctx context.Context, tx gdb.TX, userID string, roleIDs []string) error {
	cols := dao.SysCasbinRule.Columns()
	if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		Unscoped().Delete(); err != nil {
		return err
	}
	// 逐项处理角色标识。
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

func syncUserDepartmentsTx(ctx context.Context, tx gdb.TX, userID string, deptIDs []string) error {
	cols := dao.SysUserDept.Columns()
	records, err := dao.SysUserDept.Ctx(ctx).TX(tx).Where(cols.UserId, userID).Fields(cols.DepartmentId).All()
	if err != nil {
		return err
	}
	current := make(map[string]bool, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		current[record[cols.DepartmentId].String()] = true
	}
	target := make(map[string]bool, len(deptIDs))
	// 逐项处理部门标识。
	for _, id := range deptIDs {
		target[id] = true
	}
	// 逐项处理current。
	for id := range current {
		if !target[id] {
			if _, err := dao.SysUserDept.Ctx(ctx).TX(tx).
				Where(cols.UserId, userID).Where(cols.DepartmentId, id).Unscoped().Delete(); err != nil {
				return err
			}
		}
	}
	// 逐项处理target。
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

func assertAliveIDs(ctx context.Context, model *gdb.Model, idColumn string, requested []string, message string) ([]string, error) {
	idsValue := dedupeStrings(requested)
	if len(idsValue) == 0 {
		return []string{}, nil
	}
	records, err := model.Ctx(ctx).WhereIn(idColumn, idsValue).WhereNull("deleted_at").Fields(idColumn).All()
	if err != nil {
		return nil, err
	}
	found := make(map[string]bool, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		found[record[idColumn].String()] = true
	}
	var missing []string
	// 逐项处理idsValue。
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

func directRoleIDsOfUser(ctx context.Context, userID string) ([]string, error) {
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
	// 逐项处理查询结果。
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

func findUsersIncludingDeleted(ctx context.Context, userIDs []string) ([]entity.SysUser, error) {
	cols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).Unscoped().WhereIn(cols.Id, dedupeStrings(userIDs)).All()
	if err != nil {
		return nil, err
	}
	out := make([]entity.SysUser, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var user entity.SysUser
		if err = record.Struct(&user); err != nil {
			return nil, err
		}
		out = append(out, user)
	}
	return out, nil
}

func findUser(ctx context.Context, id string) (*entity.SysUser, error) {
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

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 -]{5,30}$`)
)

func validateUserProfile(name, email string, phone, image *string) error {
	if strings.TrimSpace(name) == "" {
		return gerror.NewCode(consts.CodeBadRequest, "姓名不能为空")
	}
	if len([]rune(name)) > 128 {
		return gerror.NewCode(consts.CodeBadRequest, "姓名不能超过 128 个字符")
	}
	if email == "" {
		return gerror.NewCode(consts.CodeBadRequest, "邮箱不能为空")
	}
	if len(email) > 255 {
		return gerror.NewCode(consts.CodeBadRequest, "邮箱不能超过 255 个字符")
	}
	if !emailPattern.MatchString(email) {
		return gerror.NewCode(consts.CodeBadRequest, "请输入有效的邮箱地址")
	}
	if phone != nil {
		value := strings.TrimSpace(*phone)
		if value != "" && (len(value) > 32 || !phonePattern.MatchString(value)) {
			return gerror.NewCode(consts.CodeBadRequest, "请输入有效的电话号码")
		}
	}
	if image != nil && len(strings.TrimSpace(*image)) > 512 {
		return gerror.NewCode(consts.CodeBadRequest, "头像地址不能超过 512 个字符")
	}
	return nil
}

// ValidEmail 判断邮箱格式与长度是否可用(供认证侧复用)。
func IsValidEmail(email string) bool {
	return len(email) <= 255 && emailPattern.MatchString(email)
}

// AssertEmailFree 确认邮箱未被其他存活账号占用。
func AssertEmailFree(ctx context.Context, email, exceptID string) error {
	return assertEmailFree(ctx, email, exceptID)
}

func validatePasswordPolicy(value string) error {
	length := len([]rune(value))
	if length < 8 {
		return gerror.NewCode(consts.CodeBadRequest, "密码至少8位")
	}
	if length > 128 {
		return gerror.NewCode(consts.CodeBadRequest, "密码不能超过 128 位")
	}
	return nil
}

func emptyIfNil(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func dedupeStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	// 逐项处理条目。
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func countUniqueStrings(items []string) int {
	return len(dedupeStrings(items))
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
