package demo

import (
	"reflect"
	"testing"

	"stacktpl/server/api/v1"
	demosvc "stacktpl/server/internal/service/demo"
)

func TestDemoMapper(t *testing.T) {
	row := demosvc.Row{
		Id: "g1", Name: "网格", TownName: "街镇", TownId: "t1", OwnerName: "负责人", OwnerId: "u1",
		Duty: "职责", Remark: "备注", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z",
	}
	items, err := toDemoGridItems([]demosvc.Row{row})
	if err != nil || !reflect.DeepEqual(items, []v1.DemoGridItem{{
		Id: row.Id, Name: row.Name, TownName: row.TownName, TownId: row.TownId,
		OwnerName: row.OwnerName, OwnerId: row.OwnerId, Duty: row.Duty, Remark: row.Remark,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}}) {
		t.Fatalf("toDemoGridItems: %+v %v", items, err)
	}
}
