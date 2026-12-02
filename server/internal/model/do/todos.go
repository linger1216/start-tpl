// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Todos is the golang structure of table todos for DAO operations like Where/Data.
type Todos struct {
	g.Meta    `orm:"table:todos, do:true"`
	Id        any         // 主键(自增;示例表)
	Title     any         // 待办标题
	CreatedAt *gtime.Time // 创建时间
}
