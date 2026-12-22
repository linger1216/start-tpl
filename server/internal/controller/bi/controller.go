// Package bi 提供报表报告(BI)模块的 HTTP 控制器。
package bi

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/consts"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/session"
	service "stacktpl/server/internal/service/bi"
	"stacktpl/server/internal/service/permission"
)

// Controller 承载 BI 模块的全部接口。
type Controller struct{}

func New() *Controller { return &Controller{} }

const (
	sourcePath  = "/bi/sources"
	mappingPath = "/bi/mappings"
	filterPath  = "/bi/filters"
	metricPath  = "/bi/metrics"
	sheetPath   = "/bi/sheets"
	reportPath  = "/bi/reports"
	sharePath   = "/bi/shares"
)

// biActor 统一处理登录/权限码校验与页面可见性校验。
func biActor(ctx context.Context, action string, paths ...string) (service.Actor, error) {
	var identity *session.Identity
	var err error
	if action == "" {
		identity, err = guard.Identity(ctx)
	} else {
		identity, err = guard.Require(ctx, action)
	}
	if err != nil {
		return service.Actor{}, err
	}
	if err = requireBiPages(ctx, identity.ID, action != "", paths); err != nil {
		return service.Actor{}, err
	}
	admin, err := permission.IsAdmin(ctx, identity.ID)
	if err != nil {
		return service.Actor{}, err
	}
	return service.Actor{ID: identity.ID, Admin: admin}, nil
}

// requireBiPages 校验页面权限:读接口任意一个页面可见即可,写接口要求全部相关页面可见。
func requireBiPages(ctx context.Context, actorID string, all bool, paths []string) error {
	for _, path := range paths {
		allowed, _, err := permission.CanViewPath(ctx, actorID, path)
		if err != nil {
			return err
		}
		if !all && allowed {
			return nil
		}
		if all && !allowed {
			return gerror.NewCode(consts.CodeForbidden, "没有该报表报告页面的访问权限")
		}
	}
	if all {
		return nil
	}
	return gerror.NewCode(consts.CodeForbidden, "没有该报表报告页面的访问权限")
}

func biListFilter(req v1.BiListQuery, scope string) service.ListFilter {
	return service.ListFilter{
		Page: req.Page, PageSize: req.PageSize, Keyword: req.Keyword,
		Status: req.Status, Scope: scope,
	}
}
