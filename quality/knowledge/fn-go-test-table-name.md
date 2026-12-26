---
case: fn-go-test
title: 集成测试用 ids.New() 拼表名会因 nanoid 含 -/_ 随机失败
date: 2026-12-25
severity: 中
tags: go, 集成测试, flaky, nanoid, 表名, SQL 标识符
files: server/internal/service/datasystem/source_database_filter_test.go
---

## 适用场景

用随机 ID（nanoid/uuid）拼接临时表名、列名等 SQL 标识符，或看到「表名只能包含字母、数字、下划线」报错时。

## 现象与错误特征

`go test ./server/...` 偶发失败，重跑又通过：

```
--- FAIL: TestFetchDatabaseConditions
    source_database_filter_test.go:92: 等于: rows=0 truncated=false issues=[] err=表名只能包含字母、数字、下划线
```

## 根因

`source_database_filter_test.go` 直接用 `ids.New()[:8]` 作为临时表名后缀。`ids.New()` 是 URL 安全字母表的 nanoid，可能包含 `-`；而 `validateDatabaseSource` 的 `identifierPattern` 只允许字母、数字、下划线，8 位后缀约五分之一概率命中 `-`。

## 修复内容

`source_database_filter_test.go` 新增 `randomTableSuffix`，先用 `strings.Map` 过滤掉非 `[a-z0-9]` 字符，再取前 8 位拼成 `tmp_ds_filter_<后缀>`。

## 验证方式

`go test ./server/internal/service/datasystem -run TestFetchDatabaseConditions -count=3` 连续通过；`pnpm quality --case fn-go-test` 通过。

## 如何避免

- 用随机 ID 拼 SQL 标识符时，必须按白名单字符集过滤，不能假设 nanoid/uuid 不含连字符
- 集成测试临时表名统一用 `[a-z0-9_]` 生成，避免随机偶发失败污染质量报告

## 关联

- 用例：`fn-go-test`
- 经验：`fn-go-test-shared-db-parallel.md`
