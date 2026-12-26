---
case: sec-http-hardening
title: 列表关键字 LIKE 查询未转义 %/_ 通配符
date: 2026-12-26
severity: 低
tags: LIKE, 转义, 模糊查询, 通配符, ESCAPE
files: server/internal/library/convert/convert.go, server/internal/library/convert/helpers_test.go, server/internal/service/gis/gis.go, server/internal/service/noticetemplate/noticetemplate.go, server/internal/service/file/file.go, server/internal/service/user/user.go, server/internal/service/exporttask/exporttask.go, server/internal/service/log/log.go, server/internal/service/datasystem/repository.go
---

## 适用场景

列表/检索接口把用户 keywords 拼成 `%keyword%` 做模糊查询。

## 现象与错误特征

- `TestEscapeLikeEscapesWildcards` 失败：未实现转义
- 搜索 `%` 或 `_` 时命中全部记录或按单字符模式匹配

## 根因

各服务各自 `pattern := "%" + keyword + "%"`，`%`、`_` 与 `!` 被 MySQL 当作通配符/转义符。

## 修复内容

- `convert.go`：新增 `EscapeLike(value)`，按 `ESCAPE '!'` 转义 `!`→`!!`、`%`→`!%`、`_`→`!_`
- gis `where.addLike`、Pois typeName、noticetemplate、file Page/List、user Page、exporttask Page、log Page、datasystem `fixedFieldSearch` 全部改用 `convert.EscapeLike` 并在 SQL 加 `ESCAPE '!'`；同步更新 `gis_logic_test.go` 期望 SQL

## 验证方式

`go test -count=1 ./server/internal/library/convert/ -run TestEscapeLikeEscapesWildcards` 与 `go test -count=1 ./server/internal/service/gis/ -run TestWhere` 通过。

## 如何避免

- 新增 LIKE 查询统一调用 `convert.EscapeLike` 并显式 `ESCAPE '!'`，与 `task.likeContains` 口径保持一致

## 关联

- 用例：`sec-http-hardening`
