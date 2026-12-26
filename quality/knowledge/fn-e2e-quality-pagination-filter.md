---
case: fn-e2e
title: 前端过滤后的表格不能把未过滤总数传给分页器
date: 2026-12-25
severity: 中
tags: 前端, 分页, 过滤, LedgerCard, 质量管理
files: web/src/components/modules/quality/catalog-tab.tsx, web/src/components/modules/quality/runs-tab.tsx, web/src/components/modules/quality/knowledge-tab.tsx, web/e2e/quality.spec.ts
---

## 适用场景

给列表页加前端搜索/类别/来源过滤，或使用 `LedgerCard` + 本地过滤数据时。

## 现象与错误特征

质量管理页「全部测试用例」/「质量检查项」选择过滤后，表格只剩匹配行，但分页器仍显示未过滤总数（如筛选成 1 条却显示「共 4 条」），总页数与实际条目数不符。

## 根因

`useLedgerTable` 的 `data` 传入的已经是前端过滤后的数组，而 `LedgerCard` 的 `total` 又显式传了未过滤的 `rows.length`（运行记录页传了服务端 `total`）。`PaginationControl` 用 `total` 计算总页数，于是分页与当前表格数据不一致。

## 修复内容

- 移除 `catalog-tab.tsx`（检查项与测试用例两个表）、`runs-tab.tsx`、`knowledge-tab.tsx` 中 `LedgerCard` 的 `total` 覆盖，让分页器默认使用 `table.getFilteredRowModel().rows.length`（即当前 data 的长度）
- `web/e2e/quality.spec.ts` 增加回归断言：测试用例筛选 `TestMatches` 后分页显示「共 1 条」，清空后恢复「共 4 条」

## 验证方式

- `pnpm exec playwright test quality` 通过
- 手动在质量管理页筛选类别/来源/关键字，确认分页「共 N 条」与表格行数及总页数一致

## 如何避免

- 前端已过滤的本地数据不要传 `total` 给 `LedgerCard`；只有服务端分页且表格未二次过滤时才传服务端 total
- 列表页加过滤功能时同步补一条 e2e 断言检查分页计数

## 关联

- 用例：`fn-e2e`
