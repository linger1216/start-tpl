// Package permission 计算功能权限:菜单可见性 + Casbin 判定。
package permission

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/perm"
	"stacktpl/server/internal/model/entity"
)

const (
	adminRoleName = "系统管理员"
	menuPrefix    = "menu:"
	buttonType    = 3
	cacheTTL      = 30 * time.Second
)

// AlwaysViewable 是不受菜单授权限制的页面。
var AlwaysViewable = map[string]bool{"/": true, "/notices": true}

const modelText = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = (r.sub == p.sub || g(r.sub, p.sub) || p.sub == "*") && (r.obj == p.obj || p.obj == "*") && (r.act == p.act || p.act == "*")
`

type snapshot struct {
	enforcer   *casbin.Enforcer
	configured bool
	menus      []entity.SysMenu
	menuByID   map[string]entity.SysMenu
	pages      map[string]string
	userRoles  map[string][]string
}

var cache struct {
	sync.Mutex
	at   time.Time
	snap *snapshot
}

// InvalidateCache 在菜单/角色/授权变更后调用。
func InvalidateCache() {
	cache.Lock()
	cache.snap = nil
	cache.Unlock()
}

func loadSnapshot(ctx context.Context) (*snapshot, error) {
	cache.Lock()
	defer cache.Unlock()
	if cache.snap != nil && time.Since(cache.at) < cacheTTL {
		return cache.snap, nil
	}

	menus, err := listAliveMenus(ctx)
	if err != nil {
		return nil, err
	}
	snap := &snapshot{
		menus:     menus,
		menuByID:  make(map[string]entity.SysMenu, len(menus)),
		pages:     make(map[string]string),
		userRoles: map[string][]string{},
	}
	for _, menu := range menus {
		snap.menuByID[menu.Id] = menu
		if menu.Type != buttonType && strings.HasPrefix(menu.Path, "/") {
			snap.pages[menu.Path] = menu.Name
		}
	}

	rules, err := dao.SysCasbinRule.Ctx(ctx).All()
	if err != nil {
		return nil, err
	}
	type rule struct{ Ptype, V0, V1, V2 string }
	parsed := make([]rule, 0, len(rules))
	for _, record := range rules {
		var r entity.SysCasbinRule
		if err = record.Struct(&r); err != nil {
			return nil, err
		}
		parsed = append(parsed, rule{Ptype: r.Ptype, V0: r.V0, V1: r.V1, V2: r.V2})
		if r.Ptype == "p" {
			snap.configured = true
		}
		if r.Ptype == "g" && strings.HasPrefix(r.V0, "user:") && strings.HasPrefix(r.V1, "role:") {
			uid := strings.TrimPrefix(r.V0, "user:")
			snap.userRoles[uid] = append(snap.userRoles[uid], strings.TrimPrefix(r.V1, "role:"))
		}
	}

	m, err := casbinmodel.NewModelFromString(modelText)
	if err != nil {
		return nil, err
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		return nil, err
	}

	// 通配权限展开用的全集:所有菜单/按钮码 + 页面合成码。
	var universe []string
	for _, menu := range menus {
		universe = append(universe, perm.PagePermission(menu.Path))
		if menu.Perm != "" {
			universe = append(universe, menu.Perm)
		}
	}

	for _, r := range parsed {
		switch r.Ptype {
		case "g":
			if strings.HasPrefix(r.V0, "role:") && strings.HasPrefix(r.V1, "role:") {
				_, _ = e.AddGroupingPolicy(r.V0, r.V1)
			}
		case "p":
			menu, ok := snap.menuByID[strings.TrimPrefix(r.V1, menuPrefix)]
			if !ok || !strings.HasPrefix(r.V1, menuPrefix) {
				continue
			}
			act := r.V2
			if act == "" {
				act = "access"
			}
			_, _ = e.AddPolicy(r.V0, r.V1, act)
			if menu.Perm != "" {
				if strings.Contains(menu.Perm, "*") {
					for _, code := range universe {
						if perm.MatchPermission(menu.Perm, code) {
							_, _ = e.AddPolicy(r.V0, code, act)
						}
					}
				} else {
					_, _ = e.AddPolicy(r.V0, menu.Perm, act)
				}
			}
			if strings.HasPrefix(menu.Path, "/") {
				_, _ = e.AddPolicy(r.V0, perm.PagePermission(menu.Path), act)
			}
		}
	}
	for uid, roleIDs := range snap.userRoles {
		for _, roleID := range roleIDs {
			_, _ = e.AddGroupingPolicy("user:"+uid, "role:"+roleID)
		}
	}
	// 管理员角色用通配策略表达,权限判定完全走 Casbin。
	if adminRoleID, found, err := currentAdminRoleID(ctx); err != nil {
		return nil, err
	} else if found {
		_, _ = e.AddPolicy("role:"+adminRoleID, "*", "*")
	}

	snap.enforcer = e
	cache.snap = snap
	cache.at = time.Now()
	return snap, nil
}

// IsAdmin 判断用户是否有「系统管理员」直接角色。
func IsAdmin(ctx context.Context, userID string) (bool, error) {
	adminRoleID, found, err := currentAdminRoleID(ctx)
	if err != nil || !found {
		return false, err
	}
	cols := dao.SysCasbinRule.Columns()
	count, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "g").
		Where(cols.V0, "user:"+userID).
		Where(cols.V1, "role:"+adminRoleID).
		Count()
	return count > 0, err
}

// IsAdminRole 判断某个角色是否「系统管理员」。
func IsAdminRole(ctx context.Context, roleID string) (bool, error) {
	adminRoleID, found, err := currentAdminRoleID(ctx)
	if err != nil || !found {
		return false, err
	}
	return roleID == adminRoleID, nil
}

func currentAdminRoleID(ctx context.Context) (string, bool, error) {
	cols := dao.SysRole.Columns()
	value, err := dao.SysRole.Ctx(ctx).
		Where(cols.Name, adminRoleName).
		WhereNull(cols.DeletedAt).
		Value(cols.Id)
	if err != nil || value.IsNil() {
		return "", false, err
	}
	return value.String(), true, nil
}

// PermissionObjectsOf 返回用户实际拥有的 obj(菜单、按钮码、页面码)。
func PermissionObjectsOf(ctx context.Context, userID string) ([]string, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	permissions, err := snap.enforcer.GetImplicitPermissionsForUser("user:" + userID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(permissions))
	objs := make([]string, 0, len(permissions))
	for _, rule := range permissions {
		if len(rule) < 2 {
			continue
		}
		if _, ok := seen[rule[1]]; ok {
			continue
		}
		seen[rule[1]] = struct{}{}
		objs = append(objs, rule[1])
	}
	return objs, nil
}

// EnforceAnyPermission 判断用户是否命中任一权限码。
func EnforceAnyPermission(ctx context.Context, userID string, codes []string) (bool, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return false, err
	}
	for _, code := range codes {
		ok, err := snap.enforcer.Enforce("user:"+userID, code, "access")
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// HasAnyPermission 判断用户是否满足任一权限码:未启用放行、管理员放行、否则看 Casbin。
func HasAnyPermission(ctx context.Context, userID string, codes ...string) (bool, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return false, err
	}
	if !snap.configured {
		return true, nil
	}
	return EnforceAnyPermission(ctx, userID, codes)
}

// VisibleMenusAndPermissions 返回可见菜单与权限码;perms 为 nil 表示权限体系未启用。
func VisibleMenusAndPermissions(ctx context.Context, userID string) ([]entity.SysMenu, []string, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return nil, nil, err
	}
	navigable := make([]entity.SysMenu, 0, len(snap.menus))
	for _, menu := range snap.menus {
		if menu.Type != buttonType {
			navigable = append(navigable, menu)
		}
	}
	if !snap.configured {
		return navigable, nil, nil
	}
	if userID == "" {
		return nil, []string{}, nil
	}
	objs, err := PermissionObjectsOf(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	for _, obj := range objs {
		// Casbin 通配策略(管理员)展开为全部菜单与权限码。
		if obj == "*" {
			perms := make([]string, 0, len(snap.menus))
			for _, menu := range snap.menus {
				if menu.Perm != "" {
					perms = append(perms, menu.Perm)
				}
				if menu.Type != buttonType && strings.HasPrefix(menu.Path, "/") {
					perms = append(perms, perm.PagePermission(menu.Path))
				}
			}
			return navigable, dedupeStrings(perms), nil
		}
	}
	allowed := map[string]bool{}
	perms := make([]string, 0, len(objs))
	for _, obj := range objs {
		if strings.HasPrefix(obj, menuPrefix) {
			allowed[strings.TrimPrefix(obj, menuPrefix)] = true
			continue
		}
		perms = append(perms, obj)
	}
	rows := make([]entity.SysMenu, 0, len(navigable))
	for _, menu := range navigable {
		if allowed[menu.Id] {
			rows = append(rows, menu)
		}
	}
	if len(rows) == 0 {
		return nil, []string{}, nil
	}
	for _, menu := range rows {
		if strings.HasPrefix(menu.Path, "/") {
			perms = append(perms, perm.PagePermission(menu.Path))
		}
	}
	return rows, dedupeStrings(perms), nil
}

// CanViewPath 判断用户能否打开某个页面。
func CanViewPath(ctx context.Context, userID, path string) (bool, *string, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return false, nil, err
	}
	pageName, known := snap.pages[path]
	var name *string
	if known {
		name = &pageName
	}
	if !snap.configured || AlwaysViewable[path] || !known {
		return true, name, nil
	}
	ok, err := EnforceAnyPermission(ctx, userID, []string{perm.PagePermission(path)})
	if err != nil {
		return false, name, err
	}
	return ok, name, nil
}

func listAliveMenus(ctx context.Context) ([]entity.SysMenu, error) {
	cols := dao.SysMenu.Columns()
	records, err := dao.SysMenu.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		Where(cols.Status, 1).
		OrderAsc(cols.Sort).
		OrderAsc(cols.Name).
		All()
	if err != nil {
		return nil, err
	}
	menus := make([]entity.SysMenu, 0, len(records))
	for _, record := range records {
		var menu entity.SysMenu
		if err = record.Struct(&menu); err != nil {
			return nil, err
		}
		menus = append(menus, menu)
	}
	return menus, nil
}

func dedupeStrings(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
