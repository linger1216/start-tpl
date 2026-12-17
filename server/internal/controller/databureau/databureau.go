// Package databureau 暴露数据局视频点位与播放地址。
package databureau

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	databureausvc "stacktpl/server/internal/service/databureau"
)

// Controller 承接数据局视频 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// Resources 返回配置好的数据局视频点位。
func (c *Controller) Resources(ctx context.Context, _ *v1.DataBureauResourcesReq) (*v1.DataBureauResourcesRes, error) {
	if _, err := guard.Require(ctx, "page:global_eye:view"); err != nil {
		return nil, err
	}
	rows, err := databureausvc.Resources()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
	}
	items := make([]*v1.DataBureauResource, 0, len(rows))
	for _, row := range rows {
		items = append(items, &v1.DataBureauResource{Id: row.Id, Name: row.Name})
	}
	return &v1.DataBureauResourcesRes{Rows: items}, nil
}

// Stream 返回点位的实时预览地址。
func (c *Controller) Stream(ctx context.Context, req *v1.DataBureauStreamReq) (*v1.DataBureauStreamRes, error) {
	if _, err := guard.Require(ctx, "page:global_eye:view"); err != nil {
		return nil, err
	}
	streamURL, err := databureausvc.PreviewURL(ctx, req.ResourceId)
	if err != nil {
		if errors.Is(err, databureausvc.ErrUnknownResource) {
			return nil, gerror.NewCode(consts.CodeBadRequest, err.Error())
		}
		return nil, gerror.NewCode(consts.CodeBadGateway, err.Error())
	}
	return &v1.DataBureauStreamRes{URL: streamURL}, nil
}
