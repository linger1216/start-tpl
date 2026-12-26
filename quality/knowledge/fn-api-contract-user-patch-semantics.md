---
case: fn-api-contract
title: PATCH 用户省略字段会被清空，回显未归一化
date: 2026-12-26
severity: 中
tags: PATCH, users, 部分更新, 指针字段, emailVerified, image
files: server/api/v1/user.go, server/internal/service/user/user.go, server/internal/controller/user/user.go, server/internal/service/user/patch_semantics_test.go
---

## 适用场景

`PATCH /users/{id}` 只提交部分字段（如只改姓名），或调用 `usersvc.Update` 时不传可选字段。

## 现象与错误特征

- `TestUpdateUserPreservesOmittedPatchFields` 失败：只改姓名后 `EmailVerified:0`、`Image` 被清空、角色与部门被清空
- 响应回显的 name/email/roleIds 是未 trim、未归一化的请求值

## 根因

- `UpdateUserReq.EmailVerified` 为非指针 bool，服务端无条件写 `boolToInt(emailVerified)`，省略时写入 0
- `image` 非 nil 时写 `NullableString(image)`，但 nil 也被当作清空；`RoleIds`/`DepartmentIds` 无条件替换（nil 视为清空）
- 控制器直接用 `req.Name/req.Email/req.RoleIds` 构造响应

## 修复内容

- `api/v1/user.go`：`EmailVerified *bool`
- `service/user/user.go`：`emailVerified *bool`；仅在非 nil 时更新 `EmailVerified`、`Image`、`RoleIds`、`DepartmentIds`；nil 切片跳过校验/替换与角色权限检查；显式空切片仍清空
- `controller/user/user.go`：响应改用更新后 `after` 数据（`NonNilStrings`），仅在读取失败时回退请求值

## 验证方式

`go test -p 1 -count=1 ./server/internal/service/user/ -run TestUpdateUserPreservesOmittedPatchFields` 通过。

## 如何避免

- PATCH 语义的可选字段在 API 与 service 都用指针/切片 nil 区分「未提供」与「显式置空」
- 写接口响应回显服务端归一化后的数据，不直接回传请求值

## 关联

- 用例：`fn-api-contract`
