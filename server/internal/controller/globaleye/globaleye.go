// Package globaleye 暴露全球眼视频通道树与播放地址。
package globaleye

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	globaleyesvc "stacktpl/server/internal/service/globaleye"
)

// Controller 承接全球眼 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// Tree 处理通道树请求。
func (c *Controller) Tree(ctx context.Context, req *v1.GlobalEyeTreeReq) (*v1.GlobalEyeTreeRes, error) {
	if _, err := guard.Require(ctx, "page:global_eye:view"); err != nil {
		return nil, err
	}
	client, err := globaleyesvc.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	rows, err := client.Tree(ctx, req.Refresh)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadGateway, err.Error())
	}
	items, err := toGlobalEyeNodes(rows)
	if err != nil {
		return nil, err
	}
	return &v1.GlobalEyeTreeRes{Rows: items}, nil
}

// Stream 处理通道 HLS 地址请求。
func (c *Controller) Stream(ctx context.Context, req *v1.GlobalEyeStreamReq) (*v1.GlobalEyeStreamRes, error) {
	if _, err := guard.Require(ctx, "page:global_eye:view"); err != nil {
		return nil, err
	}
	client, err := globaleyesvc.Get()
	if err != nil {
		return nil, gerror.NewCode(consts.CodeUnavailable, err.Error())
	}
	result, err := client.StreamURL(ctx, req.ChannelId)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeBadGateway, err.Error())
	}
	stream, err := toGlobalEyeStream(result)
	if err != nil {
		return nil, err
	}
	return stream, nil
}
