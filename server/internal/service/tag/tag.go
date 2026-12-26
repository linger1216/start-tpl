// Package tag 实现标签维度/标签树维护(设置页)。
package tag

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
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

type Row struct {
	entity.SysTag
}

func List(ctx context.Context) ([]Row, error) {
	cols := dao.SysTag.Columns()
	records, err := dao.SysTag.Ctx(ctx).WhereNull(cols.DeletedAt).OrderAsc(cols.Sort).OrderAsc(cols.Label).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.SysTag
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{SysTag: row})
	}
	return rows, nil
}

func Create(ctx context.Context, parentID *string, label, value, desc, actorID string) (*entity.SysTag, error) {
	label = strings.TrimSpace(label)
	if err := validateLabel(label); err != nil {
		return nil, err
	}
	parent, err := normalizeParent(ctx, parentID)
	if err != nil {
		return nil, err
	}
	if err = assertLabelFree(ctx, parent, label, ""); err != nil {
		return nil, err
	}
	sortValue, err := nextSort(ctx, parent)
	if err != nil {
		return nil, err
	}
	id := ids.New()
	parentValue := any(gdb.Raw("NULL"))
	if parent != "" {
		parentValue = parent
	}
	_, err = dao.SysTag.Ctx(ctx).Data(do.SysTag{
		Id:        id,
		ParentId:  parentValue,
		Label:     label,
		Value:     convert.NullableString(&value),
		Desc:      convert.NullableString(&desc),
		Sort:      sortValue,
		Status:    1,
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	if err != nil {
		return nil, err
	}
	return getAlive(ctx, id)
}

func Update(ctx context.Context, id, label, value, desc, actorID string) (*entity.SysTag, error) {
	current, err := getAlive(ctx, id)
	if err != nil {
		return nil, err
	}
	label = strings.TrimSpace(label)
	if err = validateLabel(label); err != nil {
		return nil, err
	}
	if err = assertLabelFree(ctx, current.ParentId, label, id); err != nil {
		return nil, err
	}
	cols := dao.SysTag.Columns()
	_, err = dao.SysTag.Ctx(ctx).Where(cols.Id, id).Data(do.SysTag{
		Label:     label,
		Value:     convert.NullableString(&value),
		Desc:      convert.NullableString(&desc),
		UpdatedBy: convert.NullableActor(actorID),
	}).Update()
	if err != nil {
		return nil, err
	}
	return getAlive(ctx, id)
}

// Remove 递归软删子树,并硬删所有关联行。
func Remove(ctx context.Context, id, actorID string) (int, int, error) {
	if _, err := getAlive(ctx, id); err != nil {
		return 0, 0, err
	}
	all, err := List(ctx)
	if err != nil {
		return 0, 0, err
	}
	children := make(map[string][]string, len(all))
	// 逐项处理all。
	for _, row := range all {
		children[row.ParentId] = append(children[row.ParentId], row.Id)
	}
	idsValue := make([]string, 0)
	stack := []string{id}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		idsValue = append(idsValue, current)
		stack = append(stack, children[current]...)
	}
	removedLinks := 0
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		ruleCols := dao.SysTagRelation.Columns()
		result, err := dao.SysTagRelation.Ctx(ctx).TX(tx).WhereIn(ruleCols.TagId, idsValue).Unscoped().Delete()
		if err != nil {
			return err
		}
		affected, _ := result.RowsAffected()
		removedLinks = int(affected)
		tagCols := dao.SysTag.Columns()
		_, err = dao.SysTag.Ctx(ctx).TX(tx).WhereIn(tagCols.Id, idsValue).Data(do.SysTag{
			DeletedAt: gtime.Now(),
			UpdatedBy: convert.NullableActor(actorID),
		}).Update()
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	return len(idsValue), int(removedLinks), nil
}

// Move 把节点移到目标父下,并按 orderedIDs 重写同级排序。
func Move(ctx context.Context, id string, parentID *string, orderedIDs []string, actorID string) (int, error) {
	current, err := getAlive(ctx, id)
	if err != nil {
		return 0, err
	}
	parent, err := normalizeParent(ctx, parentID)
	if err != nil {
		return 0, err
	}
	if parent != "" {
		if parent == id {
			return 0, gerror.NewCode(consts.CodeBadRequest, "不能挂到自身下面")
		}
		if descendant, err := isDescendant(ctx, id, parent); err != nil {
			return 0, err
		} else if descendant {
			return 0, gerror.NewCode(consts.CodeBadRequest, "不能把节点挂到它的下级里")
		}
	}
	siblings, err := siblingIDs(ctx, parent)
	if err != nil {
		return 0, err
	}
	required := make([]string, 0, len(siblings))
	// 逐项处理siblings。
	for _, sibling := range siblings {
		if sibling != id {
			required = append(required, sibling)
		}
	}
	// 前端提交的清单可能包含被拖动节点,也可能排除它;两种都接受。
	orderedWithoutID := make([]string, 0, len(orderedIDs))
	// 逐项处理orderedIDs。
	for _, item := range orderedIDs {
		if item != id {
			orderedWithoutID = append(orderedWithoutID, item)
		}
	}
	seenOrdered := make(map[string]bool, len(orderedIDs))
	for _, item := range orderedIDs {
		if seenOrdered[item] {
			return 0, gerror.NewCode(consts.CodeBadRequest, "排序列表不能包含重复节点")
		}
		seenOrdered[item] = true
	}
	if !sameSet(required, orderedWithoutID) && !sameSet(siblings, orderedIDs) {
		return 0, gerror.NewCode(consts.CodeBadRequest, "排序列表必须包含目标父节点下的全部子节点")
	}
	allowed := make(map[string]bool, len(siblings))
	// 逐项处理siblings。
	for _, sibling := range siblings {
		allowed[sibling] = true
	}
	allowed[id] = true
	// 逐项处理orderedIDs。
	for _, item := range orderedIDs {
		if !allowed[item] {
			return 0, gerror.NewCode(consts.CodeBadRequest, "排序列表里有不属于该父节点的节点")
		}
	}
	cols := dao.SysTag.Columns()
	err = dbtx.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		parentValue := any(gdb.Raw("NULL"))
		if parent != "" {
			parentValue = parent
		}
		data := do.SysTag{ParentId: parentValue, UpdatedBy: convert.NullableActor(actorID)}
		if _, err := dao.SysTag.Ctx(ctx).TX(tx).Where(cols.Id, id).Data(data).Update(); err != nil {
			return err
		}
		// 逐项处理orderedIDs。
		for index, siblingID := range orderedIDs {
			if _, err := dao.SysTag.Ctx(ctx).TX(tx).Where(cols.Id, siblingID).Data(do.SysTag{
				ParentId:  data.ParentId,
				Sort:      index,
				UpdatedBy: convert.NullableActor(actorID),
			}).Update(); err != nil {
				return err
			}
		}
		if !contains(orderedIDs, id) {
			if _, err := dao.SysTag.Ctx(ctx).TX(tx).Where(cols.Id, id).Data(do.SysTag{
				Sort:      len(orderedIDs),
				UpdatedBy: convert.NullableActor(actorID),
			}).Update(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	// current 只用于确认节点存在;移动后返回同级数量。
	_ = current
	return len(orderedIDs), nil
}

func normalizeParent(ctx context.Context, parentID *string) (string, error) {
	if parentID == nil || strings.TrimSpace(*parentID) == "" {
		return "", nil
	}
	parent := strings.TrimSpace(*parentID)
	if _, err := getAlive(ctx, parent); err != nil {
		return "", err
	}
	return parent, nil
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]bool, len(a))
	// 逐项处理a。
	for _, item := range a {
		seen[item] = true
	}
	// 逐项处理b。
	for _, item := range b {
		if !seen[item] {
			return false
		}
	}
	return true
}

func contains(items []string, target string) bool {
	// 逐项处理条目。
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func validateLabel(label string) error {
	if label == "" {
		return gerror.NewCode(consts.CodeBadRequest, "名称不能为空")
	}
	if len([]rune(label)) > 32 {
		return gerror.NewCode(consts.CodeBadRequest, "名称不能超过 32 个字符")
	}
	return nil
}

func assertLabelFree(ctx context.Context, parentID, label, exceptID string) error {
	cols := dao.SysTag.Columns()
	model := dao.SysTag.Ctx(ctx).Where(cols.Label, label).WhereNull(cols.DeletedAt)
	if parentID != "" {
		model = model.Where(cols.ParentId, parentID)
	} else {
		model = model.WhereNull(cols.ParentId)
	}
	if exceptID != "" {
		model = model.WhereNot(cols.Id, exceptID)
	}
	count, err := model.Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return gerror.NewCodef(consts.CodeConflict, "同级下已有「%s」", label)
	}
	return nil
}

func nextSort(ctx context.Context, parentID string) (int, error) {
	cols := dao.SysTag.Columns()
	model := dao.SysTag.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == "" {
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, parentID)
	}
	value, err := model.Max(cols.Sort)
	if err != nil {
		return 0, err
	}
	return int(value) + 1, nil
}

func siblingIDs(ctx context.Context, parentID string) ([]string, error) {
	cols := dao.SysTag.Columns()
	model := dao.SysTag.Ctx(ctx).WhereNull(cols.DeletedAt)
	if parentID == "" {
		model = model.WhereNull(cols.ParentId)
	} else {
		model = model.Where(cols.ParentId, parentID)
	}
	records, err := model.Fields(cols.Id).All()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		out = append(out, record[cols.Id].String())
	}
	sort.Strings(out)
	return out, nil
}

func isDescendant(ctx context.Context, ancestorID, candidateID string) (bool, error) {
	rows, err := List(ctx)
	if err != nil {
		return false, err
	}
	parentOf := make(map[string]string, len(rows))
	// 逐项处理结果行。
	for _, row := range rows {
		parentOf[row.Id] = row.ParentId
	}
	cursor := candidateID
	for cursor != "" {
		if cursor == ancestorID {
			return true, nil
		}
		cursor = parentOf[cursor]
	}
	return false, nil
}

func getAlive(ctx context.Context, id string) (*entity.SysTag, error) {
	cols := dao.SysTag.Columns()
	record, err := dao.SysTag.Ctx(ctx).Where(cols.Id, id).WhereNull(cols.DeletedAt).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, gerror.NewCode(consts.CodeNotFound, "标签不存在(可能已被删除)")
	}
	var row entity.SysTag
	if err = record.Struct(&row); err != nil {
		return nil, err
	}
	return &row, nil
}
