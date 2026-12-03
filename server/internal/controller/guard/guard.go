// Package guard 提供控制器层的会话与权限校验。
package guard

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/library/session"
	authsvc "stacktpl/server/internal/service/auth"
	"stacktpl/server/internal/service/permission"
)

// Identity 从当前 HTTP 请求提取令牌，再查询有效会话和用户。
// 令牌缺失、过期或用户不可用时返回 401；仅登录检查可直接使用此函数。
func Identity(ctx context.Context) (*session.Identity, error) {
	return authsvc.CurrentIdentity(ctx, session.TokenFromRequest(g.RequestFromCtx(ctx)))
}

// Require 先认证会话，再判断权限码；多个 codes 是“满足任意一个”。
// 身份无效返回 401，权限不足返回 403，成功时返回身份供调用方记录操作人。
// 当数据库尚无 p 授权规则时，HasAnyPermission 按项目约定放行已登录用户。
func Require(ctx context.Context, codes ...string) (*session.Identity, error) {
	identity, err := Identity(ctx)
	if err != nil {
		return nil, err
	}
	allowed, err := permission.HasAnyPermission(ctx, identity.ID, codes...)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, gerror.NewCode(consts.CodeForbidden, "没有权限:"+strings.Join(codes, " 或 "))
	}
	return identity, nil
}
