---
case: fn-route-tree-sync
title: TanStack 路由树生成器输出顺序不稳定，同步检查改为校验路由路径是否已登记
date: 2026-12-25
severity: 中
tags: 前端, 路由, routeTree, TanStack, 质量工具
files: scripts/quality/checks/routes-sync.mjs, web/src/routeTree.gen.ts, quality/cases/functional.json
---

## 适用场景

新增/重命名 `web/src/routes` 路由文件，或编写「生成物是否同步」类检查时。

## 现象与错误特征

最初 `fn-route-tree-sync` 通过“运行 `pnpm generate-routes` 后比较 `routeTree.gen.ts` 是否变化”判断，结果：

- 同一份源码连续运行生成器，输出会交换 `'/'` 等条目顺序（如 `FileRoutesByFullPath` 里 `/` 移到最后）
- 检查因此反复失败，并把工作区文件还原成旧版本

## 根因

TanStack Router 生成器内部遍历顺序不稳定（map/目录顺序），生成结果语义一致但字节不一致；另外 `(main)/route.tsx` 是无路径布局路由，不应按普通路由路径登记。

## 修复内容

- `scripts/quality/checks/routes-sync.mjs` 不再比较生成全文，而是扫描 `web/src/routes/**/*.tsx`（跳过 `__root.tsx` 与无路径布局 `route.tsx`），把文件名换算成路由路径，校验 `routeTree.gen.ts` 中已包含该路径
- 用例标准更新为「未登记路由数 = 0（改动路由后运行 pnpm generate-routes）」

## 验证方式

运行 `pnpm quality --case fn-route-tree-sync`，应通过并输出已检查的 53 个路由路径。

## 如何避免

- 新增/改名路由后运行 `pnpm generate-routes` 并提交 `web/src/routeTree.gen.ts`
- 写生成物同步检查时，校验语义（路径/导出是否存在），不要假设生成器输出字节稳定

## 关联

- 检查项：`fn-route-tree-sync`
