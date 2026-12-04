package v1

import (
	"github.com/gogf/gf/v2/os/gtime"

	"stacktpl/server/internal/library/convert"
)

// CommonDto 是所有业务实体的公共返回字段。
// `deleted_at` 不返回:软删行已被过滤,客户端不需要看墓碑。
type CommonDto struct {
	Id        string  `json:"id"`
	Status    int     `json:"status"`
	CreatedBy *string `json:"createdBy"`
	UpdatedBy *string `json:"updatedBy"`
	CreatedAt *string `json:"createdAt"`
	UpdatedAt *string `json:"updatedAt"`
}

// RemovedRes 是删除接口的统一返回:删除成功的记录数。
type RemovedRes struct {
	Removed int `json:"removed"`
}

// PageReq 是列表接口的公共查询参数。
type PageReq struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Status   *int   `json:"status"`
}

func NewCommon(id string, status int, createdBy, updatedBy string, createdAt, updatedAt *gtime.Time) CommonDto {
	return CommonDto{
		Id:        id,
		Status:    status,
		CreatedBy: convert.Optional(createdBy),
		UpdatedBy: convert.Optional(updatedBy),
		CreatedAt: convert.TimeString(createdAt),
		UpdatedAt: convert.TimeString(updatedAt),
	}
}
