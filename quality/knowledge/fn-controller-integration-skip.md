---
case: fn-controller-integration
title: Go 集成测试缺少 DATABASE_URL 时会 SKIP 且退出码仍为 0
date: 2026-12-25
severity: 中
tags: go, 集成测试, skip, unverified, DATABASE_URL
files: quality/cases/functional.json, quality/cases/permission.json, scripts/quality/run.mjs, server/internal/controller/quality_test.go
---

## 适用场景

新增依赖数据库或外部环境的 Go 测试、配置测试用例的验证方式，或在没有 `.env.local` 的机器上跑质量测试时。

## 现象与错误特征

- `go test -v ./server/internal/controller/` 输出 `--- SKIP: TestMenuAndRoleControllers`
- 整体退出码仍为 0，质量报告容易误判为「通过」

## 根因

控制器集成测试开头用 `if cfg.DatabaseURL == "" { t.Skip(...) }` 跳过；Go 的 `go test` 对跳过用例仍返回 0。

## 修复内容

- `quality/cases/functional.json`、`quality/cases/permission.json` 中集成用例使用 `go test -v` 并设置 `"skipMarker": "--- SKIP:"`
- `scripts/quality/lib.mjs` 的 `classifyCommandResult` 识别跳过标记后返回 `unverified` 而不是 `passed`
- `quality/cases/functional.json` 的 Go 全量用例改为 `go-tests.mjs`，逐条解析 `go test -json`，被 skip 的测试同样标为未验证

## 验证方式

- 不配 `DATABASE_URL` 运行 `pnpm quality --case fn-controller-integration`，应显示「未验证」而非「通过」
- 配好 `.env.local` 并执行 `pnpm server:init` 后重跑，应显示「通过」

## 如何避免

- 新增依赖环境的测试用例，使用 `command` + `skipMarker`，或写成 `manual`
- 需要真实执行的集成测试，先配置 `DATABASE_URL` 并准备种子数据（`pnpm server:init`）

## 关联

- 用例：`fn-controller-integration`、`perm-controller`、`fn-go-test`
