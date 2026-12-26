---
case: fn-go-test
title: Go 集成测试共享数据库，必须 -p 1 串行跑包
date: 2026-12-25
severity: 高
tags: go, 集成测试, 并发, flaky, 权限缓存, mysql
files: package.json, .github/workflows/ci.yml, quality/cases/functional.json, server/internal/controller/quality_test.go
---

## 适用场景

运行 `go test ./server/...` 或新增共享数据库/全局缓存的 Go 测试时。

## 现象与错误特征

`go test ./server/...` 偶发失败，且每次失败位置不同，单独跑该包又通过。已出现过的报错：

- `settings_test.go:144: GET /dicts: 403 message:没有权限:page:settings_dictionary:view`
- `TestDataSubjectTypeGuardsAndKeywordSearch`（controller/datasystem）
- `TestReferencedDatabaseDatasetMetricQuery`（service/bi）

## 根因

Go 默认并行跑多个测试包，而这些包的集成测试共用同一个 MySQL 库和进程内权限缓存：一个包写入/清理测试数据或调用 `permission.InvalidateCache()` 时会影响另一个包正在执行的用例。新增控制器测试如果清理时漏掉 `permission.InvalidateCache()`，会把旧权限快照留给后续用例。

## 修复内容

- `package.json` 的 `go:test` 改为 `go test -p 1 ./server/...`，CI 与质量运行器统一走 `pnpm go:test`
- 新增 `server/internal/controller/quality_test.go` 在 `t.Cleanup` 删除测试数据后调用 `permission.InvalidateCache()`
- 质量运行器 `go-tests.mjs` 使用 `go test -json -p 1 ./server/...`，逐条记录测试结果

## 验证方式

- 连续运行 `go test -p 1 -count=1 ./server/...` 多次均通过
- `pnpm quality --case fn-go-test` 通过，测试明细包含 496 条 Go 测试且 0 失败

## 如何避免

- 依赖数据库或全局缓存的集成测试：包内不要 `t.Parallel()`，包之间依赖 `-p 1` 串行
- 测试清理数据后调用 `permission.InvalidateCache()`
- 不要直接用 `go test ./server/...` 跑全量，统一用 `pnpm go:test`

## 关联

- 用例：`fn-go-test`、`perm-controller`
- 经验：`fn-go-test-table-name.md`
