// Package menu 实现菜单树维护。
package menu

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	permlib "stacktpl/server/internal/library/perm"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
)

const (
	menuTypeDirectory = 1
	menuTypePage      = 2
	menuTypeButton    = 3
)

// List 返回全部存活菜单,按 sort / name 排序。
func List(ctx context.Context) ([]entity.SysMenu, error) {
	cols := dao.SysMenu.Columns()
	records, err := dao.SysMenu.Ctx(ctx).
		WhereNull(cols.DeletedAt).
		OrderAsc(cols.Sort).
		OrderAsc(cols.Name).
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]entity.SysMenu, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysMenu
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func Create(
	ctx context.Context,
	actorID string,
	parentID *string,
	name, path string,
	icon *string,
	visible bool,
	menuType int,
	perm *string,
) (*entity.SysMenu, error) {
	normalizedName, normalizedPath, normalizedPerm, err := validateMenuFields(name, path, menuType, perm)
	if err != nil {
		return nil, err
	}
	if parentID != nil && *parentID != "" {
		parent, err := getAliveMenu(ctx, *parentID)
		if err != nil {
			return nil, err
		}
		if parent.Type == menuTypeButton {
			return nil, gerror.NewCode(consts.CodeBadRequest, "按钮下不能新增子菜单")
		}
	}
	if err := assertPathFree(ctx, normalizedPath, ""); err != nil {
		return nil, err
	}

	sortValue, err := nextMenuSort(ctx, parentID)
	if err != nil {
		return nil, err
	}
	id := ids.New()
	_, err = dao.SysMenu.Ctx(ctx).Data(do.SysMenu{
		Id:        id,
		ParentId:  convert.Nullable(parentID),
		Name:      normalizedName,
		Path:      normalizedPath,
		Icon:      convert.Nullable(icon),
		Sort:      sortValue,
		Visible:   boolToInt(visible),
		Type:      menuType,
		Perm:      convert.Nullable(normalizedPerm),
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	permission.InvalidateCache()
	return getAliveMenu(ctx, id)
}

func Update(
	ctx context.Context,
	actorID, id, name, path string,
	icon *string,
	visible bool,
	menuType int,
	perm *string,
) (*entity.SysMenu, error) {
	if _, err := getAliveMenu(ctx, id); err != nil {
		return nil, err
	}
	normalizedName, normalizedPath, normalizedPerm, err := validateMenuFields(name, path, menuType, perm)
	if err != nil {
		return nil, err
	}
	if menuType == menuTypeButton {
		children, err := countAliveChildMenus(ctx, id)
		if err != nil {
			return nil, err
		}
		if children > 0 {
			return nil, gerror.NewCode(consts.CodeBadRequest, "有子菜单的菜单不能改为按钮")
		}
	}
	if err := assertPathFree(ctx, normalizedPath, id); err != nil {
		return nil, err
	}
	_, err = dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, id).Data(do.SysMenu{
		Name:      normalizedName,
		Path:      normalizedPath,
		Icon:      convert.NullableString(icon),
		Visible:   boolToInt(visible),
		Type:      menuType,
		Perm:      convert.NullableString(normalizedPerm),
		UpdatedBy: convert.NullableActor(actorID),
	}).Update()
	if err != nil {
		return nil, err
	}
	permission.InvalidateCache()
	return getAliveMenu(ctx, id)
}

func Remove(ctx context.Context, id string, actorID string) error {
	row, err := getMenuIncludingDeleted(ctx, id)
	if err != nil {
		return err
	}
	// 按 id 删除是幂等的:已删过就直接成功。
	if row.DeletedAt != nil {
		return nil
	}
	cols := dao.SysMenu.Columns()
	children, err := dao.SysMenu.Ctx(ctx).
		Where(cols.ParentId, id).
		WhereNull(cols.DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCodef(consts.CodePreconditionFailed, "它下面还有 %d 个菜单,请先删子菜单(避免误删整枝)", children)
	}
	if err = removeMenuPolicies(ctx, id); err != nil {
		return err
	}
	_, err = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Data(do.SysMenu{
		DeletedAt: gtime.Now(),
		UpdatedBy: convert.NullableActor(actorID),
		Path:      softdelete.Tombstone(row.Path, row.Id, 128),
	}).Update()
	permission.InvalidateCache()
	return err
}

// Reorder 重排同一父节点下的全部子节点。
func Reorder(ctx context.Context, parentID *string, orderedIDs []string) (int, []entity.SysMenu, error) {
	if len(orderedIDs) == 0 {
		return 0, nil, gerror.NewCode(consts.CodeBadRequest, "排序列表不能为空")
	}
	cols := dao.SysMenu.Columns()
	model := dao.SysMenu.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == nil || *parentID == "" {
		// 历史根菜单的 parent_id 可能存成空串，接口都会归一成 null；重排必须同时认这两种根节点。
		model = model.Where(model.Builder().WhereNull(cols.ParentId).WhereOr(cols.ParentId, ""))
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	records, err := model.All()
	if err != nil {
		return 0, nil, err
	}
	siblings := make(map[string]bool, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		siblings[record[cols.Id].String()] = true
	}
	if len(siblings) != len(orderedIDs) {
		return 0, nil, gerror.NewCode(consts.CodeBadRequest, "只能重排同一父节点下的全部子节点")
	}
	seenOrdered := make(map[string]bool, len(orderedIDs))
	// 逐项处理orderedIDs。
	for _, id := range orderedIDs {
		if seenOrdered[id] {
			return 0, nil, gerror.NewCode(consts.CodeBadRequest, "排序列表不能包含重复节点")
		}
		seenOrdered[id] = true
		if !siblings[id] {
			return 0, nil, gerror.NewCode(consts.CodeBadRequest, "排序列表里有不属于该父节点的菜单")
		}
	}
	// 逐项处理orderedIDs。
	for index, id := range orderedIDs {
		if _, err = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Data(do.SysMenu{Sort: index}).Update(); err != nil {
			return 0, nil, err
		}
	}
	// 侧边栏读的是 permission 里的菜单快照，重排只改 sort 也必须让快照失效，否则仍按旧顺序返回。
	permission.InvalidateCache()
	rows, err := List(ctx)
	return len(orderedIDs), rows, err
}

// validateMenuFields 校验菜单公共字段并返回 trim 后的名称、路径与权限标识。
func validateMenuFields(name, path string, menuType int, rawPerm *string) (string, string, *string, error) {
	name = strings.TrimSpace(name)
	path = strings.TrimSpace(path)
	if name == "" {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能为空")
	}
	if utf8.RuneCountInString(name) > 128 {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能超过 128 个字符")
	}
	if path == "" {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "路径不能为空(表定义要求 path 非空)")
	}
	if utf8.RuneCountInString(path) > 255 {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "路径不能超过 255 个字符")
	}
	if menuType != menuTypeDirectory && menuType != menuTypePage && menuType != menuTypeButton {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "菜单类型无效,只能是 1(目录)/2(菜单)/3(按钮)")
	}
	normalizedPerm, err := normalizeMenuPerm(rawPerm)
	if err != nil {
		return "", "", nil, err
	}
	if menuType == menuTypeButton && normalizedPerm == nil {
		return "", "", nil, gerror.NewCode(consts.CodeBadRequest, "按钮必须填写权限标识")
	}
	return name, path, normalizedPerm, nil
}

// normalizeMenuPerm 校验权限标识长度与形状,空白值归一为 nil。
func normalizeMenuPerm(rawPerm *string) (*string, error) {
	if rawPerm == nil {
		return nil, nil
	}
	value := strings.TrimSpace(*rawPerm)
	if value == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(value) > 64 {
		return nil, gerror.NewCode(consts.CodeBadRequest, "权限标识不能超过 64 个字符")
	}
	if !permlib.Format.MatchString(value) {
		return nil, gerror.NewCode(consts.CodeBadRequest, "权限标识格式不正确,应为 域:资源:动作(如 sys:menu:add)")
	}
	return &value, nil
}

// countAliveChildMenus 统计节点下仍存活的直接子菜单数量。
func countAliveChildMenus(ctx context.Context, id string) (int, error) {
	cols := dao.SysMenu.Columns()
	return dao.SysMenu.Ctx(ctx).
		Where(cols.ParentId, id).
		WhereNull(cols.DeletedAt).
		Count()
}

func getAliveMenu(ctx context.Context, id string) (*entity.SysMenu, error) {
	cols := dao.SysMenu.Columns()
	record, err := dao.SysMenu.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	var row entity.SysMenu
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func getMenuIncludingDeleted(ctx context.Context, id string) (*entity.SysMenu, error) {
	// Unscoped:删除过程要拿到已软删的行(幂等判断用)。
	record, err := dao.SysMenu.Ctx(ctx).Unscoped().Where(dao.SysMenu.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	var row entity.SysMenu
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func assertPathFree(ctx context.Context, path, exceptID string) error {
	cols := dao.SysMenu.Columns()
	model := dao.SysMenu.Ctx(ctx).Where(cols.Path, path).WhereNull(cols.DeletedAt)
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCode(consts.CodeConflict, "这个路径已被其他菜单占用")
	}
	return nil
}

func nextMenuSort(ctx context.Context, parentID *string) (int, error) {
	cols := dao.SysMenu.Columns()
	model := dao.SysMenu.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == nil || *parentID == "" {
		model = model.Where(model.Builder().WhereNull(cols.ParentId).WhereOr(cols.ParentId, ""))
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	value, err := model.Max(cols.Sort)
	if err != nil {
		return 0, err
	}
	return int(value) + 1, nil
}

func removeMenuPolicies(ctx context.Context, menuID string) error {
	cols := dao.SysCasbinRule.Columns()
	_, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "p").
		Where(cols.V1, "menu:"+menuID).
		Unscoped().Delete()
	return err
}

// nullableUpdate 在更新路径把空值显式写成 NULL(DO 的 nil 会被 ORM 忽略)。
func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
