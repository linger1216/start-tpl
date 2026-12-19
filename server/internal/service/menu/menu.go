// Package menu 实现菜单树维护。
package menu

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/permission"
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
	name = strings.TrimSpace(name)
	path = strings.TrimSpace(path)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能为空")
	}
	if path == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "路径不能为空(表定义要求 path 非空)")
	}
	if parentID != nil && *parentID != "" {
		if _, err := getAliveMenu(ctx, *parentID); err != nil {
			return nil, err
		}
	}
	if err := assertPathFree(ctx, path, ""); err != nil {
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
		Name:      name,
		Path:      path,
		Icon:      convert.Nullable(icon),
		Sort:      sortValue,
		Visible:   boolToInt(visible),
		Type:      menuType,
		Perm:      convert.Nullable(perm),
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
	name = strings.TrimSpace(name)
	path = strings.TrimSpace(path)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能为空")
	}
	if path == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "路径不能为空(表定义要求 path 非空)")
	}
	if err := assertPathFree(ctx, path, id); err != nil {
		return nil, err
	}
	_, err := dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, id).Data(do.SysMenu{
		Name:      name,
		Path:      path,
		Icon:      convert.NullableString(icon),
		Visible:   boolToInt(visible),
		Type:      menuType,
		Perm:      convert.NullableString(perm),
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
	// 逐项处理orderedIDs。
	for _, id := range orderedIDs {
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
