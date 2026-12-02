// Package menu 实现菜单树维护。
package menu

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/library/softdelete"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/authz"
)

type CreateInput struct {
	ActorID  string
	ParentID *string
	Name     string
	Path     string
	Icon     *string
	Visible  bool
	Type     int
	Perm     *string
}

type UpdateInput struct {
	ActorID string
	ID      string
	Name    string
	Path    string
	Icon    *string
	Visible bool
	Type    int
	Perm    *string
}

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
	for _, record := range records {
		var row entity.SysMenu
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func Create(ctx context.Context, in CreateInput) (*entity.SysMenu, error) {
	name := strings.TrimSpace(in.Name)
	path := strings.TrimSpace(in.Path)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能为空")
	}
	if path == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "路径不能为空(表定义要求 path 非空)")
	}
	if in.ParentID != nil && *in.ParentID != "" {
		if _, err := getAlive(ctx, *in.ParentID); err != nil {
			return nil, err
		}
	}
	if err := assertPathFree(ctx, path, ""); err != nil {
		return nil, err
	}

	sortValue, err := nextSort(ctx, in.ParentID)
	if err != nil {
		return nil, err
	}
	id := ids.New()
	_, err = dao.SysMenu.Ctx(ctx).Data(do.SysMenu{
		Id:        id,
		ParentId:  nullable(in.ParentID),
		Name:      name,
		Path:      path,
		Icon:      nullable(in.Icon),
		Sort:      sortValue,
		Visible:   boolInt(in.Visible),
		Type:      in.Type,
		Perm:      nullable(in.Perm),
		CreatedBy: nullableActor(in.ActorID),
		UpdatedBy: nullableActor(in.ActorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	authz.Invalidate()
	return getAlive(ctx, id)
}

func Update(ctx context.Context, in UpdateInput) (*entity.SysMenu, error) {
	if _, err := getAlive(ctx, in.ID); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	path := strings.TrimSpace(in.Path)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "菜单名不能为空")
	}
	if path == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "路径不能为空(表定义要求 path 非空)")
	}
	if err := assertPathFree(ctx, path, in.ID); err != nil {
		return nil, err
	}
	_, err := dao.SysMenu.Ctx(ctx).Where(dao.SysMenu.Columns().Id, in.ID).Data(do.SysMenu{
		Name:      name,
		Path:      path,
		Icon:      nullableUpdate(in.Icon),
		Visible:   boolInt(in.Visible),
		Type:      in.Type,
		Perm:      nullableUpdate(in.Perm),
		UpdatedBy: nullableActor(in.ActorID),
	}).Update()
	if err != nil {
		return nil, err
	}
	authz.Invalidate()
	return getAlive(ctx, in.ID)
}

func Remove(ctx context.Context, id string, actorID string) error {
	row, err := getAny(ctx, id)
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
	if err = removePolicies(ctx, id); err != nil {
		return err
	}
	_, err = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Data(do.SysMenu{
		DeletedAt: gtime.Now(),
		UpdatedBy: nullableActor(actorID),
		Path:      softdelete.Tombstone(row.Path, row.Id, 128),
	}).Update()
	authz.Invalidate()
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
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	records, err := model.All()
	if err != nil {
		return 0, nil, err
	}
	siblings := make(map[string]bool, len(records))
	for _, record := range records {
		siblings[record[cols.Id].String()] = true
	}
	if len(siblings) != len(orderedIDs) {
		return 0, nil, gerror.NewCode(consts.CodeBadRequest, "只能重排同一父节点下的全部子节点")
	}
	for _, id := range orderedIDs {
		if !siblings[id] {
			return 0, nil, gerror.NewCode(consts.CodeBadRequest, "排序列表里有不属于该父节点的菜单")
		}
	}
	for index, id := range orderedIDs {
		if _, err = dao.SysMenu.Ctx(ctx).Where(cols.Id, id).Data(do.SysMenu{Sort: index}).Update(); err != nil {
			return 0, nil, err
		}
	}
	rows, err := List(ctx)
	return len(orderedIDs), rows, err
}

func getAlive(ctx context.Context, id string) (*entity.SysMenu, error) {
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

func getAny(ctx context.Context, id string) (*entity.SysMenu, error) {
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

func nextSort(ctx context.Context, parentID *string) (int, error) {
	cols := dao.SysMenu.Columns()
	model := dao.SysMenu.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == nil || *parentID == "" {
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	value, err := model.Max(cols.Sort)
	if err != nil {
		return 0, err
	}
	return int(value) + 1, nil
}

func removePolicies(ctx context.Context, menuID string) error {
	cols := dao.SysCasbinRule.Columns()
	_, err := dao.SysCasbinRule.Ctx(ctx).
		Where(cols.Ptype, "p").
		Where(cols.V1, "menu:"+menuID).
		Delete()
	return err
}

func nullable(value *string) interface{} {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

// nullableUpdate 在更新路径把空值显式写成 NULL(DO 的 nil 会被 ORM 忽略)。
func nullableUpdate(value *string) interface{} {
	if value == nil || strings.TrimSpace(*value) == "" {
		return gdb.Raw("NULL")
	}
	return strings.TrimSpace(*value)
}

func nullableActor(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
