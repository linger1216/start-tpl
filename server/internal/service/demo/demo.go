// Package demo 是数据权限接入业务查询的样板:网格履职列表。
package demo

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/dao"
	"stacktpl/server/internal/model/entity"
	"stacktpl/server/internal/service/datascope"
)

type Row struct {
	Id        string `json:"id"`   // 唯一标识
	Name      string `json:"name"` // 显示名称
	TownName  string `json:"townName"`
	TownId    string `json:"townId"`
	OwnerName string `json:"ownerName"`
	OwnerId   string `json:"ownerId"`
	Duty      string `json:"duty"`
	Remark    string `json:"remark"` // 可选备注
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// List 返回当前用户按数据范围可见、未删除的网格。
func List(ctx context.Context, userID string) ([]Row, error) {
	cols := dao.DemoGrid.Columns()
	query := dao.DemoGrid.Ctx(ctx).WhereNull(cols.DeletedAt)
	condition, err := datascope.ConditionFor(ctx, userID, "demo_grid")
	if err != nil {
		return nil, err
	}
	query = condition.Apply(query)
	records, err := query.OrderAsc(cols.TownName).OrderAsc(cols.Name).All()
	if err != nil {
		return nil, err
	}
	rows := make([]Row, 0, len(records))
	// 逐项处理查询结果。
	for _, record := range records {
		var row entity.DemoGrid
		if err = record.Struct(&row); err != nil {
			return nil, err
		}
		rows = append(rows, Row{
			Id: row.Id, Name: row.Name, TownName: row.TownName, TownId: row.TownId,
			OwnerName: row.OwnerName, OwnerId: row.OwnerId, Duty: row.Duty, Remark: row.Remark,
			CreatedAt: convertTime(row.CreatedAt), UpdatedAt: convertTime(row.UpdatedAt),
		})
	}
	return rows, nil
}

func convertTime(value *gtime.Time) string {
	if value == nil {
		return ""
	}
	return value.String()
}
