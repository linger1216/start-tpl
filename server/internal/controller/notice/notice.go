// Package notice 暴露站内通知、投递记录与 SSE。
package notice

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	"stacktpl/server/internal/library/sse"
	noticesvc "stacktpl/server/internal/service/notice"
	"stacktpl/server/internal/service/permission"
)

// Controller 承接通知 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// List 处理我的通知请求。
func (c *Controller) List(ctx context.Context, req *v1.ListNoticesReq) (*v1.ListNoticesRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	result, err := noticesvc.List(ctx, identity.ID, req.Limit)
	if err != nil {
		return nil, err
	}
	return toNoticeList(result)
}

// Read 处理标记已读请求。
func (c *Controller) Read(ctx context.Context, req *v1.ReadNoticeReq) (*v1.ReadNoticeRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	if err = noticesvc.MarkRead(ctx, identity.ID, req.Id); err != nil {
		return nil, err
	}
	return &v1.ReadNoticeRes{Success: true}, nil
}

// ReadAll 处理全部已读请求。
func (c *Controller) ReadAll(ctx context.Context, req *v1.ReadAllNoticesReq) (*v1.ReadAllNoticesRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	updated, err := noticesvc.MarkAllRead(ctx, identity.ID)
	if err != nil {
		return nil, err
	}
	return &v1.ReadAllNoticesRes{Updated: updated}, nil
}

// Create 处理手动发通知请求。
func (c *Controller) Create(ctx context.Context, req *v1.CreateNoticeReq) (*v1.CreateNoticeRes, error) {
	identity, err := guard.Require(ctx, "sys:notice:add")
	if err != nil {
		return nil, err
	}
	created, err := noticesvc.Create(ctx, identity.ID, noticesvc.CreateInput{
		UserIDs: req.UserIds, Title: req.Title, Body: req.Body, Path: req.Path, Level: req.Level,
	})
	audit.Write(ctx, audit.Entry{
		Path: "/notices", Label: "发送站内通知", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: fmt.Sprintf("%d 人:%s", len(req.UserIds), req.Title), Err: err,
	})
	if err != nil {
		return nil, err
	}
	return &v1.CreateNoticeRes{Created: created}, nil
}

// History 处理投递记录请求。
func (c *Controller) History(ctx context.Context, req *v1.NoticeHistoryReq) (*v1.NoticeHistoryRes, error) {
	if err := requireHistory(ctx); err != nil {
		return nil, err
	}
	rows, err := noticesvc.History(ctx, req.Limit)
	if err != nil {
		return nil, err
	}
	items, err := toNoticeDeliveryItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.NoticeHistoryRes{Rows: items}, nil
}

// Attempts 处理投递尝试记录请求。
func (c *Controller) Attempts(ctx context.Context, req *v1.NoticeAttemptsReq) (*v1.NoticeAttemptsRes, error) {
	if err := requireHistory(ctx); err != nil {
		return nil, err
	}
	rows, err := noticesvc.Attempts(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	items, err := toNoticeAttemptItems(rows)
	if err != nil {
		return nil, err
	}
	return &v1.NoticeAttemptsRes{Rows: items}, nil
}

// Stream 保持 SSE 连接,推送 notice.new / notice.refresh。
func (c *Controller) Stream(ctx context.Context, req *v1.NoticeStreamReq) (*v1.NoticeStreamRes, error) {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return nil, err
	}
	r := g.RequestFromCtx(ctx)
	header := r.Response.Header()
	header.Set("Content-Type", "text/event-stream; charset=utf-8")
	header.Set("Cache-Control", "no-cache, no-transform")
	header.Set("Connection", "keep-alive")
	header.Set("X-Accel-Buffering", "no")
	r.Response.WriteHeader(200)
	r.Response.Write(": connected " + time.Now().Format(time.RFC3339) + "\n\n")
	r.Response.Flush()

	events, unsubscribe := sse.Default.Subscribe("notice:" + identity.ID)
	defer unsubscribe()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return nil, nil
		case <-events:
			r.Response.Write("event: notice.new\ndata: {}\n\n")
			r.Response.Flush()
		case <-ticker.C:
			r.Response.Write("event: notice.refresh\ndata: {}\n\n")
			r.Response.Flush()
		}
	}
}

// requireHistory 保护跨用户投递记录:权限体系未配置时只允许管理员。
func requireHistory(ctx context.Context) error {
	identity, err := guard.Identity(ctx)
	if err != nil {
		return err
	}
	configured, err := permission.IsConfigured(ctx)
	if err != nil {
		return err
	}
	if !configured {
		admin, err := permission.IsAdmin(ctx, identity.ID)
		if err != nil {
			return err
		}
		if !admin {
			return gerror.NewCode(consts.CodeForbidden, "没有权限查看投递记录")
		}
		return nil
	}
	allowed, err := permission.HasAnyPermission(ctx, identity.ID, "sys:notice:history")
	if err != nil {
		return err
	}
	if !allowed {
		return gerror.NewCode(consts.CodeForbidden, "没有权限查看投递记录")
	}
	return nil
}
