// Package department 实现部门树与部门成员维护。
package department

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type CreateInput struct {
	ActorID  string
	ParentID *string
	Name     string
	Remark   *string
}

type UpdateInput struct {
	ActorID  string
	ID       string
	ParentID *string
	Name     string
	Status   bool
	Remark   *string
}

type Member struct {
	ID        string
	UserID    string
	UserName  string
	UserEmail string
	RoleNames []string
}

func Tree(ctx context.Context) ([]entity.SysDept, error) {
	cols := dao.SysDept.Columns()
	records, err := dao.SysDept.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Sort).OrderAsc(cols.Name).All()
	if err != nil {
		return nil, err
	}
	rows := make([]entity.SysDept, 0, len(records))
	for _, record := range records {
		var row entity.SysDept
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func Create(ctx context.Context, in CreateInput) (*entity.SysDept, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "部门名不能为空")
	}
	if in.ParentID != nil && *in.ParentID != "" {
		if _, err := getRow(ctx, *in.ParentID); err != nil {
			return nil, err
		}
	}
	if err := assertNameUnique(ctx, in.ParentID, name, ""); err != nil {
		return nil, err
	}
	sortValue, err := nextSort(ctx, in.ParentID)
	if err != nil {
		return nil, err
	}
	id := ids.New()
	_, err = dao.SysDept.Ctx(ctx).Data(do.SysDept{
		Id:        id,
		ParentId:  nullable(in.ParentID),
		Name:      name,
		Sort:      sortValue,
		Status:    1,
		Remark:    nullable(in.Remark),
		CreatedBy: nullableActor(in.ActorID),
		UpdatedBy: nullableActor(in.ActorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	return getRow(ctx, id)
}

func Update(ctx context.Context, in UpdateInput) (*entity.SysDept, error) {
	current, err := getRow(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, gerror.NewCode(consts.CodeBadRequest, "部门名不能为空")
	}
	parentID := in.ParentID
	if parentID != nil && *parentID != "" {
		if *parentID != current.ParentId {
			if _, err = getRow(ctx, *parentID); err != nil {
				return nil, err
			}
		}
		if err = assertNotDescendant(ctx, in.ID, *parentID); err != nil {
			return nil, err
		}
	}
	if err = assertNameUnique(ctx, parentID, name, in.ID); err != nil {
		return nil, err
	}
	_, err = dao.SysDept.Ctx(ctx).Where(dao.SysDept.Columns().Id, in.ID).Data(do.SysDept{
		Name:      name,
		ParentId:  nullable(parentID),
		Status:    boolInt(in.Status),
		Remark:    nullableUpdate(in.Remark),
		UpdatedBy: nullableActor(in.ActorID),
	}).Update()
	if err != nil {
		return nil, err
	}
	return getRow(ctx, in.ID)
}

func Reorder(ctx context.Context, parentID *string, orderedIDs []string) (int, error) {
	if len(orderedIDs) == 0 {
		return 0, gerror.NewCode(consts.CodeBadRequest, "排序列表不能为空")
	}
	cols := dao.SysDept.Columns()
	model := dao.SysDept.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == nil || *parentID == "" {
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	records, err := model.All()
	if err != nil {
		return 0, err
	}
	siblings := make(map[string]bool, len(records))
	for _, record := range records {
		siblings[record[cols.Id].String()] = true
	}
	if len(siblings) != len(orderedIDs) {
		return 0, gerror.NewCode(consts.CodeBadRequest, "只能重排同一上级下的全部部门")
	}
	for _, id := range orderedIDs {
		if !siblings[id] {
			return 0, gerror.NewCode(consts.CodeBadRequest, "排序列表里有不属于该上级的部门")
		}
	}
	for index, id := range orderedIDs {
		if _, err = dao.SysDept.Ctx(ctx).Where(cols.Id, id).Data(do.SysDept{Sort: index}).Update(); err != nil {
			return 0, err
		}
	}
	return len(orderedIDs), nil
}

func Remove(ctx context.Context, id string, actorID string) error {
	row, err := getAny(ctx, id)
	if err != nil {
		return err
	}
	if row.DeletedAt != nil {
		return nil
	}
	cols := dao.SysDept.Columns()
	children, err := dao.SysDept.Ctx(ctx).Where(cols.ParentId, id).WhereNull(cols.DeletedAt).Count()
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCodef(consts.CodePreconditionFailed, "它下面还有 %d 个子部门,请先处理子部门(避免误删整枝)", children)
	}
	members, err := dao.SysUserDept.Ctx(ctx).
		LeftJoin("sys_user", "sys_user.id = sys_user_dept.user_id").
		Where("sys_user_dept.department_id", id).
		WhereNull("sys_user.deleted_at").
		Count()
	if err != nil {
		return err
	}
	if members > 0 {
		return gerror.NewCodef(consts.CodePreconditionFailed, "「%s」里还有 %d 个成员,请先把人移出去", row.Name, members)
	}
	_, err = dao.SysDept.Ctx(ctx).Where(cols.Id, id).Data(do.SysDept{DeletedAt: gtime.Now(), UpdatedBy: nullableActor(actorID)}).Update()
	return err
}

func Members(ctx context.Context, departmentID string) ([]Member, error) {
	if _, err := getRow(ctx, departmentID); err != nil {
		return nil, err
	}
	records, err := dao.SysUserDept.Ctx(ctx).
		LeftJoin("sys_user", "sys_user.id = sys_user_dept.user_id").
		Fields("sys_user_dept.id, sys_user_dept.user_id, sys_user.name AS user_name, sys_user.email AS user_email").
		Where("sys_user_dept.department_id", departmentID).
		WhereNull("sys_user.deleted_at").
		OrderAsc("sys_user.name").
		All()
	if err != nil {
		return nil, err
	}
	rows := make([]Member, 0, len(records))
	roleNames, err := roleNamesOf(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		userID := record["user_id"].String()
		names := roleNames[userID]
		if names == nil {
			names = []string{}
		}
		rows = append(rows, Member{
			ID:        record["id"].String(),
			UserID:    userID,
			UserName:  record["user_name"].String(),
			UserEmail: record["user_email"].String(),
			RoleNames: names,
		})
	}
	return rows, nil
}

func AddMember(ctx context.Context, departmentID, userID, actorID string) error {
	if _, err := getRow(ctx, departmentID); err != nil {
		return err
	}
	userCols := dao.SysUser.Columns()
	userCount, err := dao.SysUser.Ctx(ctx).
		Where(userCols.Id, userID).
		WhereNull(userCols.DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if userCount == 0 {
		return gerror.NewCode(consts.CodeNotFound, "这个用户不存在")
	}
	cols := dao.SysUserDept.Columns()
	exists, err := dao.SysUserDept.Ctx(ctx).
		Where(cols.DepartmentId, departmentID).
		Where(cols.UserId, userID).
		Count()
	if err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}
	_, err = dao.SysUserDept.Ctx(ctx).Data(do.SysUserDept{
		Id:           ids.New(),
		DepartmentId: departmentID,
		UserId:       userID,
		CreatedBy:    nullableActor(actorID),
	}).Insert()
	return err
}

func RemoveMember(ctx context.Context, departmentID, userID string) error {
	cols := dao.SysUserDept.Columns()
	_, err := dao.SysUserDept.Ctx(ctx).
		Where(cols.DepartmentId, departmentID).
		Where(cols.UserId, userID).
		Delete()
	return err
}

func getRow(ctx context.Context, id string) (*entity.SysDept, error) {
	cols := dao.SysDept.Columns()
	record, err := dao.SysDept.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "这个部门不存在(可能已被删除)")
	}
	return structRow(record)
}

func getAny(ctx context.Context, id string) (*entity.SysDept, error) {
	record, err := dao.SysDept.Ctx(ctx).Unscoped().Where(dao.SysDept.Columns().Id, id).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "这个部门不存在(可能已被删除)")
	}
	return structRow(record)
}

func structRow(record gdb.Record) (*entity.SysDept, error) {
	var row entity.SysDept
	if err := record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}

func assertNameUnique(ctx context.Context, parentID *string, name, exceptID string) error {
	cols := dao.SysDept.Columns()
	model := dao.SysDept.Ctx(ctx).Where(cols.Name, name).WhereNull(cols.DeletedAt)
	if parentID == nil || *parentID == "" {
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, *parentID)
	}
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "同一级下已经有叫「%s」的部门了", name)
	}
	return nil
}

func assertNotDescendant(ctx context.Context, id, parentID string) error {
	if parentID == id {
		return gerror.NewCode(consts.CodeBadRequest, "不能把部门挂到它自己下面")
	}
	cols := dao.SysDept.Columns()
	records, err := dao.SysDept.Ctx(ctx).WhereNull(cols.DeletedAt).Fields(cols.Id, cols.ParentId).All()
	if err != nil {
		return err
	}
	parentOf := make(map[string]string, len(records))
	for _, record := range records {
		parentOf[record[cols.Id].String()] = record[cols.ParentId].String()
	}
	cursor := parentID
	seen := map[string]bool{}
	for cursor != "" && !seen[cursor] {
		if cursor == id {
			return gerror.NewCode(consts.CodeBadRequest, "不能把部门挂到它自己的下级里(会成环)")
		}
		seen[cursor] = true
		cursor = parentOf[cursor]
	}
	return nil
}

func nextSort(ctx context.Context, parentID *string) (int, error) {
	cols := dao.SysDept.Columns()
	model := dao.SysDept.Ctx(ctx).WhereNull(cols.DeletedAt)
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

func roleNamesOf(ctx context.Context) (map[string][]string, error) {
	ruleCols := dao.SysCasbinRule.Columns()
	rules, err := dao.SysCasbinRule.Ctx(ctx).
		Where(ruleCols.Ptype, "g").
		WhereLike(ruleCols.V0, "user:%").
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
		var role entity.SysRole
		if err = record.Struct(&role); err != nil {
			return nil, err
		}
		nameOf[role.Id] = role.Name
	}
	out := make(map[string][]string)
	for _, record := range rules {
		userID := strings.TrimPrefix(record[ruleCols.V0].String(), "user:")
		roleID := strings.TrimPrefix(record[ruleCols.V1].String(), "role:")
		if name, ok := nameOf[roleID]; ok {
			out[userID] = append(out[userID], name)
		}
	}
	return out, nil
}

func nullableActor(id string) interface{} {
	if id == "" {
		return nil
	}
	return id
}

func nullable(value *string) interface{} {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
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
