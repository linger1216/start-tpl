package demo

import (
	"stacktpl/server/api/v1"
	"stacktpl/server/internal/library/convert"
	demosvc "stacktpl/server/internal/service/demo"
)

func toDemoGridItems(rows []demosvc.Row) ([]v1.DemoGridItem, error) {
	return convert.MapStructs[v1.DemoGridItem](rows)
}
