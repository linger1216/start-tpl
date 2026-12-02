package v1

import (
	"time"

	"github.com/gogf/gf/v2/os/gtime"
)

const timeLayout = time.RFC3339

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
		CreatedBy: optional(createdBy),
		UpdatedBy: optional(updatedBy),
		CreatedAt: timeString(createdAt),
		UpdatedAt: timeString(updatedAt),
	}
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func timeString(value *gtime.Time) *string {
	if value == nil {
		return nil
	}
	text := value.Time.UTC().Format(timeLayout)
	return &text
}
