// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// DataSource is the golang structure of table data_source for DAO operations like Where/Data.
type DataSource struct {
	g.Meta          `orm:"table:data_source, do:true"`
	Id              any         //
	Name            any         //
	SourceType      any         // excel / http / database
	ConfigJson      any         // Excel 工作表、表头和有效输入字段
	Share           any         // 授权范围内是否共享配置
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
	DeletedAt       *gtime.Time //
	CreatedBy       any         //
	UpdatedBy       any         //
	Status          any         //
	NextSyncAt      *gtime.Time // 下次同步时间,空表示不参与定时
	LastSyncHash    any         //
	HealthStatus    any         // 健康状态: healthy/unhealthy,空为未检测
	HealthError     any         // 最近一次健康检查失败原因
	HealthCheckedAt *gtime.Time // 最近一次健康检查时间
}
