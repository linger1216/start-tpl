---
case: fn-api-contract
title: 接口校验长度与库列不一致，批量删除 ID 拆分未 trim
date: 2026-12-26
severity: 中
tags: api, max-length, 校验, ids, trim, 批量删除
files: server/api/v1/role.go, server/api/v1/department.go, server/api/v1/menu.go, server/internal/controller/role/role.go, server/internal/controller/user/user.go, server/internal/controller/file/file.go, server/internal/library/convert/convert.go, server/internal/library/convert/helpers_test.go
---

## 适用场景

接口 Req 声明校验长度并与数据库列对比；`DELETE ?ids=` 传空格（如 `a, b`）做批量删除。

## 现象与错误特征

- `TestPermOrgRequestsDeclareValidationRules` 失败：角色名/部门名 `max-length:128` 与库列 `varchar(32)`/`varchar(64)` 不符，菜单 `Icon` 无长度，Remark 无长度
- `TestSplitIDsTrimsDropsEmptyAndDedupes` 失败：`SplitIDs` 未实现
- 批量删除传 `a, b` 时第二个 ID 带空格判为不存在

## 根因

- API 校验声明按经验写 128，未对照 `server/migrations/mysql/0001_baseline_schema.sql` 列定义
- 控制器直接 `strings.Split(req.Ids, ",")`，不 trim 不去空

## 修复内容

- `role.go`：Name 改 `max-length:32`，Remark 加 `p:"备注" v:"max-length:255"`
- `department.go`：Name 改 `max-length:64`，Remark 加 `p:"备注" v:"max-length:255"`
- `menu.go`：Icon 加 `p:"图标" v:"max-length:128"`
- `convert.go` 新增 `SplitIDs`（逗号拆分、TrimSpace、丢空、保序去重）；role/user/file 控制器改用 `convert.SplitIDs(req.Ids)`

## 验证方式

`go test -count=1 ./server/api/v1/ ./server/internal/library/convert/ -run 'TestPermOrgRequestsDeclareValidationRules|TestSplitIDsTrimsDropsEmptyAndDedupes'` 通过。

## 如何避免

- 新增 Req 字段先查库列 `varchar(n)` 长度，API 上限不得超过列宽
- 公共参数归一化统一走 `internal/library/convert`，不在控制器手写 split/trim

## 关联

- 用例：`fn-api-contract`
