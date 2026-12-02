// Package para 提供系统参数的按键读写。
package para

import (
	"context"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/library/convert"
	"stacktpl/server/internal/library/ids"
	"stacktpl/server/internal/model/do"
)

func ByKey(ctx context.Context, key string) (string, error) {
	cols := dao.SysPara.Columns()
	value, err := dao.SysPara.Ctx(ctx).
		Where(cols.ParaKey, key).
		WhereNull(cols.DeletedAt).
		Value(cols.ParaValue)
	if err != nil || value.IsNil() {
		return "", err
	}
	return value.String(), nil
}

// Update 按键 upsert;页面偏好类参数允许首次写入。
func Update(ctx context.Context, key, value, actorID string) error {
	cols := dao.SysPara.Columns()
	result, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).Data(do.SysPara{ParaValue: value, UpdatedBy: convert.NullableActor(actorID)}).Update()
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected > 0 {
		return nil
	}
	count, err := dao.SysPara.Ctx(ctx).Where(cols.ParaKey, key).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err = dao.SysPara.Ctx(ctx).Data(do.SysPara{
		Id:        ids.New(),
		ParaKey:   key,
		ParaValue: value,
		ParaType:  3,
		ParaGroup: "页面偏好",
		Status:    1,
		Editable:  1,
		Remark:    "页面偏好(自动创建)",
		CreatedBy: convert.NullableActor(actorID),
		UpdatedBy: convert.NullableActor(actorID),
	}).Insert()
	return err
}
