// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Todos is the golang structure for table todos.
type Todos struct {
	Id        int         `json:"id"        orm:"id"         description:"主键(自增;示例表)"` // 主键(自增;示例表)
	Title     string      `json:"title"     orm:"title"      description:"待办标题"`       // 待办标题
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`       // 创建时间
}
