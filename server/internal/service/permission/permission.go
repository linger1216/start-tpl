// Package permission 计算功能权限:菜单可见性 + Casbin 判定。
package permission

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/casbin/casbin/v2"
	casbinmodel "github.com/casbin/casbin/v2/model"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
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

// modelText 定义内存中的 Casbin 模型，数据库规则会在 loadSnapshot 中转换后装入。
// r 是一次请求，p 是允许策略，g 是角色关系；sub、obj、act 分别代表主体、资源和动作。
// 例如 g(user:U, role:R) 使用户 U 继承角色 R；p(role:R, menu:M, access) 授予菜单。
// matcher 允许主体相等、通过 g 继承或主体为 *，资源和动作也支持精确值或 *。
// 一条完整的判定链可以这样读：
//
//	g, user:U, role:R    把用户 U 加入角色 R。
//	p, role:R, menu:M, access    给角色 R 授权菜单 M。
//	若菜单 M 的 Perm 为 sys:user:edit，加载快照时会额外生成
//	p, role:R, sys:user:edit, access。
//	controller 调用 Require(ctx, "sys:user:edit") 时，Casbin 沿 g 找到 R，
//	再匹配派生出的 p 行，最终返回允许。
//
// some(where ...) 表示至少一条允许策略命中即可，不存在独立的拒绝策略。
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

// snapshot 缓存权限判定所需的菜单、角色关系和 Casbin 执行器。
type snapshot struct {
	enforcer   *casbin.Enforcer          // 用于执行权限判定的 Casbin 实例
	configured bool                      // 是否存在授权策略，用于区分权限未启用的情况
	menus      []entity.SysMenu          // 可参与授权的启用菜单
	menuByID   map[string]entity.SysMenu // 按菜单标识索引的菜单
	pages      map[string]string         // 按页面路径索引的显示名称
	userRoles  map[string][]string       // 按用户标识索引的直接角色
}

// cache 属于当前进程。互斥锁保护快照及其构建，避免并发请求重复装载；
// 数据库查询和 Casbin 构建失败时不会写入新快照，错误会返回给调用方。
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

// loadSnapshot 把菜单、角色关系和授权规则装入内存，供后续请求复用。
// 写入权限数据后应调用 InvalidateCache；其他进程的缓存最迟在 TTL 到期后刷新。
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
	// 建立菜单索引；页面路径索引用于页面守卫查询，按钮不作为导航页面。
	for _, menu := range menus {
		snap.menuByID[menu.Id] = menu
		if menu.Type != buttonType && strings.HasPrefix(menu.Path, "/") {
			snap.pages[menu.Path] = menu.Name
		}
	}

	// 查询启用角色并构建集合，后面处理 g/p 时可以快速排除失效角色。
	// 管理员通过名称识别，找到后会在内存中追加一条全资源、全动作的策略。
	roleCols := dao.SysRole.Columns()
	roles, err := dao.SysRole.Ctx(ctx).Where(roleCols.Status, 1).Fields(roleCols.Id, roleCols.Name).All()
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool, len(roles))
	adminSubject := ""
	// 只收集启用的角色；后续同时过滤停用角色的授权和角色继承关系。
	for _, role := range roles {
		subject := "role:" + role[roleCols.Id].String()
		active[subject] = true
		if role[roleCols.Name].String() == adminRoleName {
			adminSubject = subject
		}
	}
	rules, err := dao.SysCasbinRule.Ctx(ctx).All()
	if err != nil {
		return nil, err
	}
	type rule struct{ Ptype, V0, V1, V2 string }
	parsed := make([]rule, 0, len(rules))
	// sys_casbin_rule 使用 p 行保存授权、g 行保存角色关系。
	// V0/V1/V2 随 Ptype 解释：p 的 V0 是主体、V1 是菜单对象、V2 是动作；
	// g 的 V0 是用户或子角色、V1 是所属角色。统一的 user:/role:/menu: 前缀区分对象。
	for _, record := range rules {
		var r entity.SysCasbinRule
		if err = record.Struct(&r); err != nil {
			return nil, err
		}
		// 即使某条授权属于停用角色，也算权限系统已配置，避免误进入未启用时的放行模式。
		if r.Ptype == "p" {
			snap.configured = true
		}
		if strings.HasPrefix(r.V0, "role:") && !active[r.V0] {
			continue
		}
		if r.Ptype == "g" && strings.HasPrefix(r.V1, "role:") && !active[r.V1] {
			continue
		}
		parsed = append(parsed, rule{Ptype: r.Ptype, V0: r.V0, V1: r.V1, V2: r.V2})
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
	// 逐项处理菜单。
	for _, menu := range menus {
		universe = append(universe, perm.PagePermission(menu.Path))
		if menu.Perm != "" {
			universe = append(universe, menu.Perm)
		}
	}

	// 把数据库规则转换为执行器的策略：角色到角色的继承直接装入 g。
	// p 行先保留 menu:<id>，再派生按钮权限码和 page:<...>:view 页面码。
	// 因此同一菜单授权既能控制导航，也能供 controller 的 guard.Require 检查。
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
			// 历史数据中的空动作沿用 access，便于旧授权继续用于接口判定。
			act := r.V2
			if act == "" {
				act = "access"
			}
			_, _ = e.AddPolicy(r.V0, r.V1, act)
			if menu.Perm != "" {
				if strings.Contains(menu.Perm, "*") {
					// Casbin 模型对资源使用精确匹配，先把菜单中的通配权限展开为已知权限码。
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
	// 最后将用户与其直接角色关联；角色继承由上面的 g 策略继续解析。
	for uid, roleIDs := range snap.userRoles {
		// 逐项处理角色标识。
		for _, roleID := range roleIDs {
			_, _ = e.AddGroupingPolicy("user:"+uid, "role:"+roleID)
		}
	}
	// 管理员角色用通配策略表达,权限判定完全走 Casbin。
	// 这条策略只添加到当前快照，不写回 sys_casbin_rule。
	// 管理员仍须拥有直接 g 关系，或通过模型中已有的角色继承关系命中该主体。
	if adminSubject != "" {
		_, _ = e.AddPolicy(adminSubject, "*", "*")
	}

	snap.enforcer = e
	cache.snap = snap
	cache.at = time.Now()
	return snap, nil
}

// IsAdmin 判断用户是否有「系统管理员」直接角色。
func IsAdmin(ctx context.Context, userID string) (bool, error) {
	// 此处只接受直接分配的启用管理员角色；不沿角色继承链判断。
	adminRoleID, found, err := currentAdminRoleID(ctx, true)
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

// RequireRoleMembershipChange 保护管理员成员关系，包括暂时停用的管理员角色。
func RequireRoleMembershipChange(ctx context.Context, actorID string, roleIDs ...string) error {
	if len(roleIDs) == 0 {
		return nil
	}
	id, found, err := currentAdminRoleID(ctx, false)
	if err != nil || !found || !slices.Contains(roleIDs, id) {
		return err
	}
	allowed, err := IsAdmin(ctx, actorID)
	if err != nil {
		return err
	}
	if !allowed {
		return gerror.NewCode(consts.CodeForbidden, "只有系统管理员才能变更管理员角色成员")
	}
	return nil
}

// IsAdminRole 判断某个角色是否「系统管理员」。
func IsAdminRole(ctx context.Context, roleID string) (bool, error) {
	adminRoleID, found, err := currentAdminRoleID(ctx, false)
	if err != nil || !found {
		return false, err
	}
	return roleID == adminRoleID, nil
}

func currentAdminRoleID(ctx context.Context, activeOnly bool) (string, bool, error) {
	cols := dao.SysRole.Columns()
	query := dao.SysRole.Ctx(ctx).Where(cols.Name, adminRoleName)
	if activeOnly {
		query = query.Where(cols.Status, 1)
	}
	value, err := query.Value(cols.Id)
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
	// 隐式权限包含继承结果；只提取对象并去重，供菜单和权限码展示。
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
	// 每个 code 都以 access 动作独立判定，任一命中立即返回。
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

// IsConfigured 报告权限体系是否已经配置(p 行是否存在)。
func IsConfigured(ctx context.Context) (bool, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return false, err
	}
	return snap.configured, nil
}

// HasAnyPermission 判断用户是否满足任一权限码:未启用放行、管理员放行、否则看 Casbin。
func HasAnyPermission(ctx context.Context, userID string, codes ...string) (bool, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return false, err
	}
	// 未配置任何 p 行表示权限系统尚未启用；controller 仍会先校验登录。
	if !snap.configured {
		return true, nil
	}
	return EnforceAnyPermission(ctx, userID, codes)
}

// VisibleMenusAndPermissions 为前端组装导航与权限码。
// 返回的菜单仅包含非按钮菜单，按钮权限仍会放入 perms。
// perms 为 nil 表示权限体系未启用；空切片表示体系已启用但没有可见权限。
func VisibleMenusAndPermissions(ctx context.Context, userID string) ([]entity.SysMenu, []string, error) {
	snap, err := loadSnapshot(ctx)
	if err != nil {
		return nil, nil, err
	}
	navigable := make([]entity.SysMenu, 0, len(snap.menus))
	// 逐项处理snap.menus。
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
	// 逐项处理objs。
	for _, obj := range objs {
		// Casbin 通配策略(管理员)展开为全部菜单与权限码。
		if obj == "*" {
			perms := make([]string, 0, len(snap.menus))
			// 逐项处理snap.menus。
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
	// menu: 对象用于筛导航，其他对象作为权限码返回；两者来自同一批隐式策略。
	allowed := map[string]bool{}
	perms := make([]string, 0, len(objs))
	// 逐项处理objs。
	for _, obj := range objs {
		if strings.HasPrefix(obj, menuPrefix) {
			allowed[strings.TrimPrefix(obj, menuPrefix)] = true
			continue
		}
		perms = append(perms, obj)
	}
	rows := make([]entity.SysMenu, 0, len(navigable))
	// 逐项处理navigable。
	for _, menu := range navigable {
		if allowed[menu.Id] {
			rows = append(rows, menu)
		}
	}
	if len(rows) == 0 {
		return nil, []string{}, nil
	}
	// 逐项处理结果行。
	for _, menu := range rows {
		if strings.HasPrefix(menu.Path, "/") {
			perms = append(perms, perm.PagePermission(menu.Path))
		}
	}
	return rows, dedupeStrings(perms), nil
}

// CanViewPath 将菜单路径映射为 page:<路径>:view 并询问 Casbin。
// pageName 只在路径存在于启用菜单时返回，供调用方展示页面名称。
// 此函数用于页面访问检查；具体写接口仍需通过各自的 guard.Require。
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
	// 未配置、公共页面和没有登记为菜单的路径按当前约定放行。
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
	// 逐项处理查询结果。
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
	// 逐项处理条目。
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}
