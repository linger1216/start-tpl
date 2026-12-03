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

// Identity 返回当前会话用户;未登录返回 401。
func Identity(ctx context.Context) (*session.Identity, error) {
	return authsvc.CurrentIdentity(ctx, session.TokenFromRequest(g.RequestFromCtx(ctx)))
}

// Require 要求当前用户满足任一权限码,返回会话用户。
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
