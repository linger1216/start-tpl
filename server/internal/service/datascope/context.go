// Package datascope 实现行级数据权限:策略、值域插件、SQL 条件编译与预览。
package datascope

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
)

// NameMine 表示部门及其是否属于当前用户，供预览展示。
type NameMine struct {
	ID   string `json:"id,omitempty"` // 唯一标识
	Name string `json:"name"`         // 显示名称
	Mine bool   `json:"mine"`         // 是否为用户直接所属的部门
}

// PolicyContext 汇集策略匹配所需的用户、角色和部门范围。
type PolicyContext struct {
	UserID        string     // 关联用户的标识
	UserName      string     // 用户显示名称
	RoleIDs       []string   // 关联角色的标识列表
	RoleNames     []string   // 关联角色的名称列表
	Ancestors     []NameMine // 所属部门及其上级部门，用于规则匹配和展示
	Children      []NameMine // 所属部门及其下级部门，用于规则匹配和展示
	DeptIDs       []string   // 用户直接所属部门的标识
	DescendantIDs []string   // 所属部门及其下级部门的标识
}

// BuildContext 从数据库构建用户身份及部门上下级范围。
func BuildContext(ctx context.Context, userID string) (*PolicyContext, error) {
	userCols := dao.SysUser.Columns()
	record, err := dao.SysUser.Ctx(ctx).
		Where(userCols.Id, userID).
		Where(userCols.Status, 1).
		WhereNull(userCols.DeletedAt).
		One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeUnauthorized, "用户不存在或已停用")
	}
	var user entity.SysUser
	if err = record.Struct(&user); err != nil {
		return nil, err
	}

	roleIDs, roleNames, err := rolesOf(ctx, userID)
	if err != nil {
		return nil, err
	}
	deptIDs, err := directDeptIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	depts, err := allDepts(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]entity.SysDept, len(depts))
	children := make(map[string][]string, len(depts))
	// 同时建立向上查找父部门和向下查找子部门的索引。
	for _, dept := range depts {
		byID[dept.Id] = dept
		if dept.ParentId != "" {
			children[dept.ParentId] = append(children[dept.ParentId], dept.Id)
		}
	}

	activeDeptIDs := make([]string, 0, len(deptIDs))
	// 用户关联可能指向已停用或删除的部门，只保留启用部门。
	for _, id := range deptIDs {
		if _, ok := byID[id]; ok {
			activeDeptIDs = append(activeDeptIDs, id)
		}
	}
	deptIDs = activeDeptIDs
	ancestors := collectDeptAncestors(byID, deptIDs)
	mineSet := make(map[string]bool, len(deptIDs))
	for _, id := range deptIDs {
		mineSet[id] = true
	}

	descendantSeen := map[string]bool{}
	descendants := make([]string, 0)
	// 从直属部门广度遍历子部门，seen 同时负责去重和防止环形引用。
	queue := append([]string(nil), deptIDs...)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if descendantSeen[current] {
			continue
		}
		descendantSeen[current] = true
		descendants = append(descendants, current)
		queue = append(queue, children[current]...)
	}
	childRows := make([]NameMine, 0, len(descendants))
	// 逐项处理descendants。
	for _, id := range descendants {
		dept := byID[id]
		childRows = append(childRows, NameMine{ID: id, Name: dept.Name, Mine: mineSet[id]})
	}

	return &PolicyContext{
		UserID:        user.Id,
		UserName:      user.Name,
		RoleIDs:       roleIDs,
		RoleNames:     roleNames,
		Ancestors:     ancestors,
		Children:      childRows,
		DeptIDs:       deptIDs,
		DescendantIDs: descendants,
	}, nil
}

// collectDeptAncestors 沿父链向上收集直属部门及祖先，Mine 标记仅直属部门为 true。
func collectDeptAncestors(byID map[string]entity.SysDept, deptIDs []string) []NameMine {
	ancestorSeen := map[string]bool{}
	ancestors := make([]NameMine, 0)
	// 先标记全部直属部门，避免祖先遍历顺序影响 Mine 结果。
	mineSet := make(map[string]bool, len(deptIDs))
	for _, id := range deptIDs {
		mineSet[id] = true
	}
	// 逐项处理部门标识。
	for _, id := range deptIDs {
		chain := make([]string, 0, 8)
		cursor := id
		// 沿父链向上收集；限制步数避免异常环形数据造成无限循环。
		for steps := 0; cursor != "" && steps < 64; steps++ {
			chain = append(chain, cursor)
			dept, ok := byID[cursor]
			if !ok {
				break
			}
			cursor = dept.ParentId
		}
		for i := len(chain) - 1; i >= 0; i-- {
			item := chain[i]
			if ancestorSeen[item] {
				continue
			}
			ancestorSeen[item] = true
			dept := byID[item]
			ancestors = append(ancestors, NameMine{ID: item, Name: dept.Name, Mine: mineSet[item]})
		}
	}
	return ancestors
}

func rolesOf(ctx context.Context, userID string) ([]string, []string, error) {
	cols := dao.SysCasbinRule.Columns()
	records, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		WhereLike(cols.V1, "role:%").
		Fields(cols.V1).
		All()
	if err != nil {
		return nil, nil, err
	}
	roleIDs := make([]string, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		roleIDs = append(roleIDs, strings.TrimPrefix(record[cols.V1].String(), "role:"))
	}
	if len(roleIDs) == 0 {
		return []string{}, []string{}, nil
	}
	roleCols := dao.SysRole.Columns()
	roles, err := dao.SysRole.Ctx(ctx).
		WhereIn(roleCols.Id, roleIDs).
		Where(roleCols.Status, 1).
		WhereNull(roleCols.DeletedAt).
		OrderAsc(roleCols.Sort).
		OrderAsc(roleCols.Name).
		All()
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(roles))
	aliveIDs := make([]string, 0, len(roles))
	// 逐项处理角色。
	for _, role := range roles {
		aliveIDs = append(aliveIDs, role[roleCols.Id].String())
		names = append(names, role[roleCols.Name].String())
	}
	return aliveIDs, names, nil
}

func directDeptIDs(ctx context.Context, userID string) ([]string, error) {
	cols := dao.SysUserDept.Columns()
	records, err := dao.SysUserDept.Ctx(ctx).
		Where(cols.UserId, userID).
		Fields(cols.DepartmentId).
		All()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		out = append(out, record[cols.DepartmentId].String())
	}
	return out, nil
}

func allDepts(ctx context.Context) ([]entity.SysDept, error) {
	cols := dao.SysDept.Columns()
	records, err := dao.SysDept.Ctx(ctx).Where(cols.Status, 1).WhereNull(cols.DeletedAt).All()
	if err != nil {
		return nil, err
	}
	out := make([]entity.SysDept, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var dept entity.SysDept
		if err = record.Struct(&dept); err != nil {
			return nil, err
		}
		out = append(out, dept)
	}
	return out, nil
}

// matches 将主体与当前用户、启用角色或直属部门比较；* 匹配所有用户。
func (c *PolicyContext) matches(subject string) bool {
	subject = strings.TrimSpace(subject)
	if subject == "*" {
		return true
	}
	kind, id, ok := strings.Cut(subject, ":")
	if !ok || id == "" {
		return false
	}
	switch kind {
	case "user":
		return id == c.UserID
	case "role":
		// 逐项处理c.RoleIDs。
		for _, roleID := range c.RoleIDs {
			if roleID == id {
				return true
			}
		}
		return false
	case "dept":
		// 逐项处理c.DeptIDs。
		for _, deptID := range c.DeptIDs {
			if deptID == id {
				return true
			}
		}
	}
	return false
}
