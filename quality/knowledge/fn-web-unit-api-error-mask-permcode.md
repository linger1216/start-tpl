---
case: fn-web-unit
title: 前端错误归一丢 REST 业务码、7 位打码不打码、尾斜杠权限码多下划线
date: 2026-12-26
severity: 中
tags: 前端, toApiError, maskValue, pagePermOf, 单元测试
files: web/src/lib/api/error.ts, web/src/lib/mask.ts, web/src/lib/perm-code.ts, web/src/lib/api/error.test.ts, web/src/lib/mask.test.ts, web/src/lib/perm-code.test.ts
---

## 适用场景

前端调用 REST 客户端抛出的 `ApiError`（顶层 `code/status/message`）、展示打码值、根据菜单路径合成权限码。

## 现象与错误特征

- `REST 业务错误对象保留顶层 code 与 message` 失败：`toApiError({ code: 123, status: 409, message: "冲突" })` 得到 `code 5000`
- 空白 `msg` 归一化为空字符串而非「未知错误」
- `maskValue("1234567")` 输出原文（`Math.min(7-7,6)=0` 个星号）
- `pagePermOf("/settings/logs/")` 得到 `page:settings_logs_:view`

## 根因

- `toApiError` 只认 `data.code` 形状与本地 `ApiError` 实例，不认 REST 顶层业务码；`typeof d.msg === "string"` 未排除空白
- 打码星号数未设下限
- `pagePermOf` 只去前导斜杠，尾斜杠被折算成 `_`

## 修复内容

- `error.ts`：优先识别顶层数值 `code` 对象并保留 `message`，空白文案回落 `FALLBACK_MSG`；tRPC 分支 `msg` 空白同样回落
- `mask.ts`：星号数改为 `Math.max(1, Math.min(text.length - 7, 6))`
- `perm-code.ts`：路径首尾斜杠统一去除（`/^\/+|\/+$/g`）

## 验证方式

`node --experimental-strip-types --test web/src/lib/api/error.test.ts web/src/lib/mask.test.ts web/src/lib/perm-code.test.ts` 全部通过。

## 如何避免

- 错误归一函数新增分支时同时覆盖 REST 与 tRPC 两种形状并测边界（空白文案、缺字段）
- 字符串映射类函数对边界长度、首尾分隔符补表驱动用例

## 关联

- 用例：`fn-web-unit`
