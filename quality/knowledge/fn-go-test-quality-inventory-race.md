---
case: fn-go-test
title: 质量总览原地叠加测试统计会改到共享缓存切片
date: 2026-12-26
severity: 高
tags: quality, 并发, data race, 缓存, inventoryCache
files: server/internal/service/quality/run.go, server/internal/service/quality/inventory_stats_test.go
---

## 适用场景

并发请求质量总览（`LoadCatalogOverview`）或任何从缓存读取切片再写回字段的场景。

## 现象与错误特征

- 并发调用质量总览时存在 data race（原地写 `inventoryCache.items` 共享底层数组）
- 统计缓存更新后，缺失统计的旧值不会清零，页面残留历史运行次数/失败次数

## 根因

`loadQualityInventory` 返回缓存切片本身；`LoadCatalogOverview` 解锁后直接 `inventory[index].RunCount = ...` 修改共享底层数组，且未命中统计时不重置字段。

## 修复内容

- `server/internal/service/quality/run.go`：新增 `applyInventoryTestStats(inventory, stats)`，复制切片后叠加统计，未命中项显式清零；`LoadCatalogOverview` 改用该函数返回值。

## 验证方式

`go test -count=1 ./server/internal/service/quality/ -run TestApplyInventoryTestStatsCopiesSliceAndResetsMissing` 通过（断言原切片不变、命中叠加、缺失清零）。

## 如何避免

- 缓存返回的切片/映射视为只读，对外叠加派生字段必须复制一层
- 写「缺失即清零」语义时显式赋零，不依赖旧值是否为空

## 关联

- 用例：`fn-go-test`
