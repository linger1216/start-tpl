// Package quality 暴露质量用例目录、运行记录与修复经验接口。
package quality

import (
	"context"

	"stacktpl/server/api/v1"
	"stacktpl/server/internal/controller/guard"
	"stacktpl/server/internal/library/audit"
	qualitysvc "stacktpl/server/internal/service/quality"
)

// Controller 承接质量 HTTP 请求。
type Controller struct{}

// New 创建供 GoFrame 路由绑定的控制器。
func New() *Controller { return &Controller{} }

// ListCatalog 处理质量用例目录请求。
func (c *Controller) ListCatalog(ctx context.Context, req *v1.GetQualityCatalogReq) (*v1.QualityCatalogRes, error) {
	if _, err := guard.Require(ctx, "page:quality:view"); err != nil {
		return nil, err
	}
	overview, err := qualitysvc.LoadCatalogOverview(ctx)
	if err != nil {
		return nil, err
	}
	inventoryCounts := map[string]int{}
	for _, item := range overview.Inventory {
		inventoryCounts[item.Category]++
	}
	categories := make([]v1.QualityCategoryItem, 0, len(overview.Categories))
	for _, category := range overview.Categories {
		items := make([]v1.QualityCaseItem, 0, len(category.Cases))
		passed, failed, unverified := 0, 0, 0
		for _, item := range category.Cases {
			snapshot := overview.LatestByCase[item.Id]
			switch snapshot.Status {
			case "passed":
				passed++
			case "failed":
				failed++
			case "unverified":
				unverified++
			}
			items = append(items, v1.QualityCaseItem{
				Id:           item.Id,
				Title:        item.Title,
				Checks:       item.Checks,
				Standard:     item.Standard,
				LatestStatus: snapshot.Status,
				LatestReason: snapshot.Reason,
			})
		}
		categories = append(categories, v1.QualityCategoryItem{
			Category:       category.Category,
			Name:           category.Name,
			Standard:       category.Standard,
			Total:          len(items),
			Passed:         passed,
			Failed:         failed,
			Unverified:     unverified,
			InventoryTotal: inventoryCounts[category.Category],
			Cases:          items,
		})
	}
	inventory := make([]v1.QualityInventoryItem, 0, len(overview.Inventory))
	for _, item := range overview.Inventory {
		latestStatus := ""
		if snapshot, ok := overview.LatestByTest[item.Id]; ok {
			latestStatus = snapshot.Status
		}
		inventory = append(inventory, v1.QualityInventoryItem{
			Id:           item.Id,
			Category:     item.Category,
			Source:       item.Source,
			File:         item.File,
			Name:         item.Name,
			Title:        item.Title,
			LatestStatus: latestStatus,
			RunCount:     item.RunCount,
			FailCount:    item.FailCount,
		})
	}
	res := &v1.QualityCatalogRes{
		Categories:     categories,
		Inventory:      inventory,
		InventoryTotal: len(inventory),
		KnowledgeTotal: len(overview.Knowledge),
	}
	if overview.LatestRun != nil {
		item := toQualityRunItem(*overview.LatestRun)
		res.LatestRun = &item
	}
	return res, nil
}

// ListRuns 处理质量运行记录列表请求。
func (c *Controller) ListRuns(ctx context.Context, req *v1.ListQualityRunsReq) (*v1.ListQualityRunsRes, error) {
	if _, err := guard.Require(ctx, "page:quality:view"); err != nil {
		return nil, err
	}
	rows, total, err := qualitysvc.ListRuns(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	items := make([]v1.QualityRunItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toQualityRunItem(row))
	}
	return &v1.ListQualityRunsRes{Rows: items, Total: total}, nil
}

// GetRun 处理质量运行详情请求。
func (c *Controller) GetRun(ctx context.Context, req *v1.GetQualityRunReq) (*v1.GetQualityRunRes, error) {
	if _, err := guard.Require(ctx, "page:quality:view"); err != nil {
		return nil, err
	}
	detail, err := qualitysvc.GetRun(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	item := toQualityRunDetail(*detail)
	return &item, nil
}

// StartRun 处理发起质量测试请求。
func (c *Controller) StartRun(ctx context.Context, req *v1.StartQualityRunReq) (*v1.StartQualityRunRes, error) {
	identity, err := guard.Require(ctx, "sys:quality:run")
	if err != nil {
		return nil, err
	}
	detail, err := qualitysvc.StartRun(ctx, identity.ID, qualitysvc.StartRunInput{
		Categories: req.Categories,
		Cases:      req.Cases,
	})
	scope := ""
	if detail != nil {
		scope = detail.TriggerScope
	}
	audit.Write(ctx, audit.Entry{
		Path: "/quality/runs", Label: "发起质量测试", OperatorID: identity.ID, OperatorName: identity.Name,
		Target: scope, Err: err,
	})
	if err != nil {
		return nil, err
	}
	item := toQualityRunDetail(*detail)
	return &item, nil
}

// ListKnowledge 处理修复经验列表请求。
func (c *Controller) ListKnowledge(ctx context.Context, req *v1.ListQualityKnowledgeReq) (*v1.ListQualityKnowledgeRes, error) {
	if _, err := guard.Require(ctx, "page:quality:view"); err != nil {
		return nil, err
	}
	rows, err := qualitysvc.ListKnowledge()
	if err != nil {
		return nil, err
	}
	return &v1.ListQualityKnowledgeRes{Rows: toQualityKnowledgeItems(rows)}, nil
}
