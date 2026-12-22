// Package role 实现角色的增删改查与菜单/成员授权。
package role

import (
	"context"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/dbtx"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

// Row 组合角色资料与成员数量，供角色列表展示。
type Row struct {
	Role        entity.SysRole
	MemberCount int
}

// UserRow 组合角色成员资料和部门名称。
type UserRow struct {
	ID              string // 唯一标识
	UserID          string // 关联用户的标识
	UserName        string // 用户显示名称
	UserEmail       string
	DepartmentNames []string // 关联部门的名称列表
}

// List 返回角色及各角色的成员数量。
func List(ctx context.Context) ([]Row, error) {
	cols := dao.SysRole.Columns()
	records, err := dao.SysRole.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Sort).OrderAsc(cols.Name).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var role entity.SysRole
		if err = record.Struct(&role); err != nil {
			return nil, err
		}
		count, err := roleMemberCount(ctx, role.Id)
		if err != nil {
			return nil, err
		}
		rows = append(rows, Row{Role: role, MemberCount: count})
	}
	return rows, nil
}

func Create(ctx context.Context, name string, sortValue *int, remark *string, actorID string) (*entity.SysRole, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "角色名不能为空")
	}
	if err := assertRoleNameFree(ctx, name, ""); err != nil {
		return nil, err
	}
	if sortValue == nil {
		cols := dao.SysRole.Columns()
		max, err := dao.SysRole.Ctx(ctx).WhereNull(cols.DeletedAt).Max(cols.Sort)
		if err != nil {
			return nil, err
		}
		next := int(max) + 1
		sortValue = &next
	}
	id := ids.New()
	_, err := dao.SysRole.Ctx(ctx).Data(do.SysRole{
		Id:        id,
		Name:      name,
		Sort:      *sortValue,
		Status:    1,
		Remark:    convert.Nullable(remark),
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	return getAliveRole(ctx, id)
}

func Update(ctx context.Context, id, name string, sortValue *int, status bool, remark *string, actorID string) (*entity.SysRole, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "角色名不能为空")
	}
	existing, err := getRoleIncludingDeleted(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := assertAdminRoleUpdateAllowed(ctx, id, existing, name, status); err != nil {
		return nil, err
	}
	if err := assertRoleNameFree(ctx, name, id); err != nil {
		return nil, err
	}
	data := do.SysRole{Name: name, Status: boolToInt(status), Remark: convert.NullableString(remark), UpdatedBy: convert.NullableActor(actorID)}
	if sortValue != nil {
		data.Sort = *sortValue
	}
	if _, err := dao.SysRole.Ctx(ctx).Where(dao.SysRole.Columns().Id, id).Data(data).Update(); err != nil {
		return nil, err
	}
	permission.InvalidateCache()
	return getRoleIncludingDeleted(ctx, id)
}

// Remove 批量删除:有用户引用时整体拒绝。
func Remove(ctx context.Context, roleIDs []string, actorID string) (int, error) {
	if len(roleIDs) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "至少选一个角色")
	}
	if len(roleIDs) > 100 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "一次最多删 100 个角色")
	}
	// 固定加锁顺序,降低并发删除时的死锁概率。
	roleIDs = dedupeStrings(roleIDs)
	sort.Strings(roleIDs)
	// 系统管理员角色是权限旁路入口,不允许删除(包括已停用状态)。
	for _, roleID := range roleIDs {
		if err := assertAdminRoleRemovable(ctx, roleID); err != nil {
			return 0, err
		}
	}
	err := dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 逐项处理角色标识。
		for _, roleID := range roleIDs {
			role, err := getRoleTxIncludingDeleted(ctx, tx, roleID)
			if err != nil {
				return err
			}
			count, err := roleUserCountTx(ctx, tx, roleID)
			if err != nil {
				return err
			}
			if count > 0 {
				return gerror.NewCodef(consts.CodePreconditionFailed, "还有 %d 个用户在用「%s」,请先给他们换成别的角色", count, role.Name)
			}
			if err = removeRolePoliciesTx(ctx, tx, roleID); err != nil {
				return err
			}
			if _, err = dao.SysRole.Ctx(ctx).TX(tx).Where(dao.SysRole.Columns().Id, roleID).Data(do.SysRole{
				DeletedAt: gtime.Now(),
				UpdatedBy: convert.NullableActor(actorID),
				Name:      softdelete.Tombstone(role.Name, role.Id, 32),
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
	return len(roleIDs), nil
}

func Users(ctx context.Context, roleID string) ([]UserRow, error) {
	if _, err := getRoleIncludingDeleted(ctx, roleID); err != nil {
		return nil, err
	}
	userIDs, err := roleUserIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if len(userIDs) == 0 {
		return []UserRow{}, nil
	}
	userCols := dao.SysUser.Columns()
	records, err := dao.SysUser.Ctx(ctx).
		WhereIn(userCols.Id, userIDs).
		WhereNull(userCols.DeletedAt).
		OrderAsc(userCols.Name).
		All()
	if err != nil {
		return nil, err
	}
	names, err := userDepartmentNames(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	rows := make([]UserRow, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var user entity.SysUser
		if err = record.Struct(&user); err != nil {
			return nil, err
		}
		depts := names[user.Id]
		if depts == nil {
			depts = []string{}
		}
		rows = append(rows, UserRow{
			ID:              user.Id,
			UserID:          user.Id,
			UserName:        user.Name,
			UserEmail:       user.Email,
			DepartmentNames: depts,
		})
	}
	return rows, nil
}

// AddUser 建立用户与角色的授权关系，重复添加保持幂等。
func AddUser(ctx context.Context, roleID, userID, actorID string) error {
	if _, err := getRoleIncludingDeleted(ctx, roleID); err != nil {
		return err
	}
	if err := permission.RequireRoleMembershipChange(ctx, actorID, roleID); err != nil {
		return err
	}
	userCols := dao.SysUser.Columns()
	count, err := dao.SysUser.Ctx(ctx).Where(userCols.Id, userID).WhereNull(userCols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return gerror.NewCode(consts.CodeNotFound, "这个用户不存在")
	}
	// 成员关系和权限策略共用 Casbin 表：g 行表示 user:<用户> 属于 role:<角色>。
	// 先查重是为了重复添加时返回成功；写入后清除当前进程的权限快照。
	cols := dao.SysCasbinRule.Columns()
	exists, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		Where(cols.V1, "role:"+roleID).
		Count()
	if err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}
	_, err = dao.SysCasbinRule.Ctx(ctx).Data(do.SysCasbinRule{
		Id:        ids.New(),
		Ptype:     "g",
		V0:        "user:" + userID,
		V1:        "role:" + roleID,
		V2:        "",
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	if err == nil {
		permission.InvalidateCache()
	}
	return err
}

// RemoveUser 移除用户与角色的直接关系。
func RemoveUser(ctx context.Context, roleID, userID, actorID string) error {
	if err := permission.RequireRoleMembershipChange(ctx, actorID, roleID); err != nil {
		return err
	}

	if _, err := getRoleIncludingDeleted(ctx, roleID); err != nil {
		return nil // 角色已删:静默成功
	}
	cols := dao.SysCasbinRule.Columns()
	_, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		Where(cols.V1, "role:"+roleID).
		Unscoped().Delete()
	permission.InvalidateCache()
	return err
}

func MenuIDs(ctx context.Context, roleID string) ([]string, error) {
	if _, err := getRoleIncludingDeleted(ctx, roleID); err != nil {
		return nil, err
	}
	cols := dao.SysCasbinRule.Columns()
	records, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "p").
		Where(cols.V0, "role:"+roleID).
		Fields(cols.V1).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		out = append(out, strings.TrimPrefix(record[cols.V1].String(), "menu:"))
	}
	return out, nil
}

// SetMenus 全量替换角色的菜单授权，保留角色已持有的通配菜单。
// 数据库保存 menu:<id> 而非把按钮码直接写入 p 行；permission.loadSnapshot
// 会读取对应菜单并派生按钮码、页面码，所以菜单修改也需要使权限缓存失效。
func SetMenus(ctx context.Context, roleID string, menuIDs []string, actorID string) (int, error) {
	if _, err := getRoleIncludingDeleted(ctx, roleID); err != nil {
		return 0, err
	}
	if err := assertAdminRoleMenusEditable(ctx, roleID); err != nil {
		return 0, err
	}
	requested := dedupeStrings(menuIDs)
	if err := assertMenusAlive(ctx, requested); err != nil {
		return 0, err
	}
	// 父菜单通常用于导航分组。勾选子菜单时补齐祖先，避免已有页面但看不到入口。
	completed, err := menuIDsWithAncestors(ctx, requested)
	if err != nil {
		return 0, err
	}
	// 授权界面提交的菜单集合之外，保留角色已有的通配菜单。
	keep, err := roleWildcardMenuIDs(ctx, roleID)
	if err != nil {
		return 0, err
	}
	final := dedupeStrings(append(completed, keep...))

	// 删除旧 p 行与插入新 p 行必须同事务，避免中途失败留下部分授权。
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		cols := dao.SysCasbinRule.Columns()
		if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Where(cols.Ptype, "p").Where(cols.V0, "role:"+roleID).Unscoped().Delete(); err != nil {
			return err
		}
		// 逐项处理final。
		for _, menuID := range final {
			if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Data(do.SysCasbinRule{
				Id:        ids.New(),
				Ptype:     "p",
				V0:        "role:" + roleID,
				V1:        "menu:" + menuID,
				V2:        "access",
				CreatedBy: convert.NullableActor(actorID),
				UpdatedBy: convert.NullableActor(actorID),
			}).Insert(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	permission.InvalidateCache()
	return len(completed), nil
}

func getAliveRole(ctx context.Context, id string) (*entity.SysRole, error) {
	cols := dao.SysRole.Columns()
	record, err := dao.SysRole.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "这个角色不存在(可能已被删除)")
	}
	var role entity.SysRole
	if err = record.Struct(&role); err != nil {
		return nil, err
	}
	return &role, nil
}

func getRoleIncludingDeleted(ctx context.Context, id string) (*entity.SysRole, error) {
	record, err := dao.SysRole.Ctx(ctx).Unscoped().Where(dao.SysRole.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "这个角色不存在(可能已被删除)")
	}
	var role entity.SysRole
	if err = record.Struct(&role); err != nil {
		return nil, err
	}
	return &role, nil
}

func getRoleTxIncludingDeleted(ctx context.Context, tx gdb.TX, id string) (*entity.SysRole, error) {
	record, err := dao.SysRole.Ctx(ctx).TX(tx).Unscoped().Where(dao.SysRole.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "这个角色不存在(可能已被删除)")
	}
	var role entity.SysRole
	if err = record.Struct(&role); err != nil {
		return nil, err
	}
	return &role, nil
}

func assertRoleNameFree(ctx context.Context, name, exceptID string) error {
	cols := dao.SysRole.Columns()
	model := dao.SysRole.Ctx(ctx).Where(cols.Name, name).WhereNull(cols.DeletedAt)
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "角色名「%s」已被占用", name)
	}
	return nil
}

func roleMemberCount(ctx context.Context, roleID string) (int, error) {
	cols := dao.SysCasbinRule.Columns()
	return dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		WhereLike(cols.V0, "user:%").
		Where(cols.V1, "role:"+roleID).
		Count()
}

func roleUserCountTx(ctx context.Context, tx gdb.TX, roleID string) (int, error) {
	cols := dao.SysCasbinRule.Columns()
	return dao.SysCasbinRule.Ctx(ctx).TX(tx).
		Where(cols.Ptype, "g").
		WhereLike(cols.V0, "user:%").
		Where(cols.V1, "role:"+roleID).
		Count()
}

func roleUserIDs(ctx context.Context, roleID string) ([]string, error) {
	cols := dao.SysCasbinRule.Columns()
	records, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V1, "role:"+roleID).
		WhereLike(cols.V0, "user:%").
		Fields(cols.V0).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		out = append(out, strings.TrimPrefix(record[cols.V0].String(), "user:"))
	}
	return out, nil
}

func userDepartmentNames(ctx context.Context, userIDs []string) (map[string][]string, error) {
	records, err := dao.SysUserDept.Ctx(ctx).
		LeftJoin("sys_dept", "sys_dept.id = sys_user_dept.department_id").
		Fields("sys_user_dept.user_id, sys_dept.name AS dept_name").
		WhereIn("sys_user_dept.user_id", userIDs).
		WhereNull("sys_dept.deleted_at").
		All()
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string)
	// 逐项处理查询结果。
	for _, record := range records {
		userID := record["user_id"].String()
		out[userID] = append(out[userID], record["dept_name"].String())
	}
	return out, nil
}

// removeRolePoliciesTx 清除角色作为授权主体，以及角色继承关系两端的引用。
// 使用硬删除释放关联记录；由调用方与角色删除放在同一事务中。
func removeRolePoliciesTx(ctx context.Context, tx gdb.TX, roleID string) error {
	cols := dao.SysCasbinRule.Columns()
	key := "role:" + roleID
	if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Where(cols.Ptype, "p").Where(cols.V0, key).Unscoped().Delete(); err != nil {
		return err
	}
	if _, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Where(cols.Ptype, "g").Where(cols.V0, key).Unscoped().Delete(); err != nil {
		return err
	}
	_, err := dao.SysCasbinRule.Ctx(ctx).TX(tx).Where(cols.Ptype, "g").Where(cols.V1, key).Unscoped().Delete()
	return err
}

// menuIDsWithAncestors 沿 ParentId 向上补齐菜单，seen 也防止异常环形关系反复遍历。
// 父链断开到已删/不存在的节点时停止，避免把失效菜单写进授权。
func menuIDsWithAncestors(ctx context.Context, menuIDs []string) ([]string, error) {
	cols := dao.SysMenu.Columns()
	records, err := dao.SysMenu.Ctx(ctx).WhereNull(cols.DeletedAt).Fields(cols.Id, cols.ParentId).All()
	if err != nil {
		return nil, err
	}
	parentOf := make(map[string]string, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		parentOf[record[cols.Id].String()] = record[cols.ParentId].String()
	}
	out := make([]string, 0, len(menuIDs))
	seen := make(map[string]bool)
	// 逐项处理菜单标识。
	for _, id := range menuIDs {
		cursor := id
		for cursor != "" && !seen[cursor] {
			parent, alive := parentOf[cursor]
			if !alive {
				break
			}
			seen[cursor] = true
			out = append(out, cursor)
			cursor = parent
		}
	}
	return out, nil
}

// assertMenusAlive 校验请求授权的菜单 id 都是未删除的真实菜单。
func assertMenusAlive(ctx context.Context, menuIDs []string) error {
	if len(menuIDs) == 0 {
		return nil
	}
	cols := dao.SysMenu.Columns()
	count, err := dao.SysMenu.Ctx(ctx).
		WhereIn(cols.Id, menuIDs).
		WhereNull(cols.DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if count != len(menuIDs) {
		return gerror.NewCode(consts.CodeBadRequest, "菜单不存在")
	}
	return nil
}

// assertAdminRoleUpdateAllowed 保护系统管理员角色不被改名或停用。
func assertAdminRoleUpdateAllowed(ctx context.Context, roleID string, existing *entity.SysRole, name string, status bool) error {
	isAdmin, err := permission.IsAdminRole(ctx, roleID)
	if err != nil || !isAdmin {
		return err
	}
	if name != existing.Name {
		return gerror.NewCode(consts.CodeBadRequest, "不能修改系统管理员角色的名称")
	}
	if !status {
		return gerror.NewCode(consts.CodeBadRequest, "不能停用系统管理员角色")
	}
	return nil
}

// assertAdminRoleRemovable 保护系统管理员角色不被删除。
func assertAdminRoleRemovable(ctx context.Context, roleID string) error {
	isAdmin, err := permission.IsAdminRole(ctx, roleID)
	if err != nil || !isAdmin {
		return err
	}
	return gerror.NewCode(consts.CodeBadRequest, "不能删除系统管理员角色")
}

// assertAdminRoleMenusEditable 保护系统管理员角色不被编辑菜单授权。
func assertAdminRoleMenusEditable(ctx context.Context, roleID string) error {
	isAdmin, err := permission.IsAdminRole(ctx, roleID)
	if err != nil || !isAdmin {
		return err
	}
	return gerror.NewCode(consts.CodeBadRequest, "不能修改系统管理员角色的菜单授权")
}

func roleWildcardMenuIDs(ctx context.Context, roleID string) ([]string, error) {
	cols := dao.SysMenu.Columns()
	records, err := dao.SysMenu.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		WhereLike(cols.Perm, "%*%").
		Fields(cols.Id).
		All()
	if err != nil {
		return nil, err
	}
	all := make(map[string]bool, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		all[record[cols.Id].String()] = true
	}
	held, err := MenuIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(held))
	// 逐项处理held。
	for _, id := range held {
		if all[id] {
			out = append(out, id)
		}
	}
	return out, nil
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

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
