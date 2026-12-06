package datasystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
	"stacktpl/server/internal/model/entity"
)

func visibleOperators(ctx context.Context, actor Actor) *gdb.Model {
	model := dao.DataOperator.Ctx(ctx)
	if !actor.Admin {
		model = model.Where(model.Builder().Where("created_by", actor.ID).WhereOr("share", 1))
	}
	return model
}

func decodeOperator(row entity.DataOperator, actor Actor) (Operator, error) {
	result := Operator{
		Metadata:  configMetadata(row.CreatedBy, row.UpdatedBy, row.CreatedAt, row.UpdatedAt),
		ID:        row.Id, Name: row.Name, Op: row.Op, Share: row.Share, Status: row.Status,
		CanManage: actor.Admin || actor.ID == row.CreatedBy,
	}
	if row.ParamsJson != "" {
		if err := json.Unmarshal([]byte(row.ParamsJson), &result.Params); err != nil {
			return result, err
		}
	}
	return result, nil
}

func ListOperators(ctx context.Context, actor Actor, filter ListFilter) ([]Operator, int, error) {
	rows, total, err := listDataRows[entity.DataOperator](visibleOperators(ctx, actor), "name", filter)
	if err != nil {
		return nil, 0, err
	}
	results, err := dataResources(rows, func(row entity.DataOperator) (Operator, error) { return decodeOperator(row, actor) })
	return results, total, err
}

func GetOperator(ctx context.Context, actor Actor, id string) (Operator, error) {
	row, err := dataRecord[entity.DataOperator](visibleOperators(ctx, actor).Where("id", id), "治理算子")
	if err != nil {
		return Operator{}, err
	}
	return decodeOperator(row, actor)
}

func SaveOperator(ctx context.Context, actor Actor, item Operator) (Operator, error) {
	item.Name = strings.TrimSpace(item.Name)
	if item.Name == "" {
		return Operator{}, configError(errors.New("治理算子名称不能为空"))
	}
	if err := ValidateOperator(item.Op, item.Params); err != nil {
		return Operator{}, configError(err)
	}
	params, err := json.Marshal(item.Params)
	if err != nil {
		return Operator{}, err
	}

	dataWrites.Lock()
	defer dataWrites.Unlock()
	data := do.DataOperator{Name: item.Name, Op: item.Op, ParamsJson: string(params), Share: item.Share, Status: item.Status, UpdatedBy: actor.ID}
	if item.ID == "" {
		item.ID = ids.New()
		data.Id, data.CreatedBy = item.ID, actor.ID
		_, err = dao.DataOperator.Ctx(ctx).Data(data).Insert()
	} else {
		var previous Operator
		previous, err = GetOperator(ctx, actor, item.ID)
		if err == nil {
			err = requireConfigManager(previous.CanManage)
		}
		if err == nil {
			// 算子被引用时仍可改参数(改动立即对所有引用生效);只禁止把被引用的算子改成停用。
			if item.Status != 1 {
				err = requireOperatorUnused(ctx, item.ID)
			}
		}
		if err == nil {
			_, err = dao.DataOperator.Ctx(ctx).Where("id", item.ID).Data(data).Update()
		}
	}
	if err != nil {
		return Operator{}, err
	}
	return GetOperator(ctx, actor, item.ID)
}

func RemoveOperators(ctx context.Context, actor Actor, ids []string) (int, error) {
	return removeDataRecords(ctx, ids, dao.DataOperator.Ctx, func(ctx context.Context, id string) error {
		item, err := GetOperator(ctx, actor, id)
		if err != nil {
			return err
		}
		if err = requireConfigManager(item.CanManage); err != nil {
			return err
		}
		return requireOperatorUnused(ctx, id)
	})
}

// operatorUsage 列出引用某算子的治理配置,用于删除/停用前的提示。
func operatorUsage(ctx context.Context, operatorID string) ([]string, error) {
	var rows []entity.DataPipeline
	if err := dao.DataPipeline.Ctx(ctx).OrderAsc("id").Scan(&rows); err != nil {
		return nil, err
	}
	names := make([]string, 0)
	for _, row := range rows {
		var steps []Step
		if err := json.Unmarshal([]byte(row.StepsJson), &steps); err != nil {
			continue
		}
		for _, step := range steps {
			if step.OperatorID == operatorID {
				names = append(names, row.Name)
				break
			}
		}
	}
	return names, nil
}

func requireOperatorUnused(ctx context.Context, operatorID string) error {
	names, err := operatorUsage(ctx, operatorID)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return nil
	}
	return gerror.NewCodef(consts.CodeConflict, "治理算子被「%s」引用，请先调整这些治理配置", strings.Join(names, "」「"))
}

// resolveSteps 把步骤里的算子引用解析成 op/params,同时校验算子可用。
// 供读取(详情/列表)与执行(导入)共用 —— 算子一改,解析结果立即变化。
func resolveSteps(ctx context.Context, actor Actor, steps []Step) ([]Step, error) {
	if len(steps) == 0 {
		return steps, nil
	}
	operators := make(map[string]Operator, len(steps))
	for i, step := range steps {
		if strings.TrimSpace(step.OperatorID) == "" {
			return nil, configError(fmt.Errorf("第 %d 个治理步骤没有选择算子", i+1))
		}
		operator, seen := operators[step.OperatorID]
		if !seen {
			var err error
			operator, err = GetOperator(ctx, actor, step.OperatorID)
			if err != nil {
				return nil, err
			}
			operators[step.OperatorID] = operator
		}
		if operator.Status != 1 {
			return nil, configError(errors.New("治理算子「" + operator.Name + "」已停用"))
		}
		op := operator.Op
		params := operator.Params
		steps[i].Op = op
		steps[i].Params = &params
	}
	return steps, nil
}
