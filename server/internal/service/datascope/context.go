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

type NameMine struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Mine bool   `json:"mine"`
}

type PolicyContext struct {
	UserID        string
	UserName      string
	RoleIDs       []string
	RoleNames     []string
	Ancestors     []NameMine
	Children      []NameMine
	DeptIDs       []string
	DescendantIDs []string
}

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
	for _, dept := range depts {
		byID[dept.Id] = dept
		if dept.ParentId != "" {
			children[dept.ParentId] = append(children[dept.ParentId], dept.Id)
		}
	}

	activeDeptIDs := make([]string, 0, len(deptIDs))
	for _, id := range deptIDs {
		if _, ok := byID[id]; ok {
			activeDeptIDs = append(activeDeptIDs, id)
		}
	}
	deptIDs = activeDeptIDs
	ancestorSeen := map[string]bool{}
	ancestors := make([]NameMine, 0)
	mineSet := make(map[string]bool, len(deptIDs))
	for _, id := range deptIDs {
		mineSet[id] = true
		chain := make([]string, 0, 8)
		cursor := id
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

	descendantSeen := map[string]bool{}
	descendants := make([]string, 0)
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
	for _, record := range records {
		var dept entity.SysDept
		if err = record.Struct(&dept); err != nil {
			return nil, err
		}
		out = append(out, dept)
	}
	return out, nil
}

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
		for _, roleID := range c.RoleIDs {
			if roleID == id {
				return true
			}
		}
		return false
	case "dept":
		for _, deptID := range c.DeptIDs {
			if deptID == id {
				return true
			}
		}
	}
	return false
}
