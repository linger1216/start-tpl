---
case: perm-codes-declared
title: 新增按钮权限码必须同步 sys_menu 种子，否则非管理员无法授权
date: 2026-12-25
severity: 高
tags: 权限, 权限码, sys_menu, 迁移, 授权
files: server/migrations/mysql/0019_quality_rules_perm.sql, scripts/quality/checks/perm-codes.mjs, quality/baseline/perm-codes.json
---

## 适用场景

新增/修改 `guard.Require` 或 `useHasPerm` 使用的权限码，或排查“管理员能用但普通角色看不到按钮”时。

## 现象与错误特征

新增的「权限码声明完整」检查发现：

- `sys:plugin:test` 在 `web/src/components/modules/settings/data-plugins/page.tsx` 与 `server/internal/controller/datascope/datascope.go` 中使用
- 但 `server/migrations/mysql/*.sql` 的 `sys_menu` 种子中没有声明该权限码，角色授权界面无法勾选，非管理员无法被授予

## 根因

按钮权限码需要作为 `type=3` 的菜单行写入 `sys_menu`（`perm` 列），权限快照才会生成对应的 Casbin 策略；只写代码不写种子，权限码处于“代码用了但系统不认识”的状态。

## 修复内容

- 新增迁移 `server/migrations/mysql/0019_quality_rules_perm.sql`，在「值域插件」菜单下补充「测试插件」按钮（`sys:plugin:test`）
- 新增检查脚本 `scripts/quality/checks/perm-codes.mjs` 与检查项 `perm-codes-declared`，对比代码使用与菜单种子（含页面路径推导）的权限码
- 历史遗留的 `page:demo_grid:view`（旧「网格履职」菜单已清理）登记到 `quality/baseline/perm-codes.json`

## 验证方式

- 执行 `pnpm server:migrate`
- 运行 `pnpm quality --case perm-codes-declared`，应通过且仅提示基线 1 条

## 如何避免

- 新增权限码时同时添加 `sys_menu` 迁移（按钮 `type=3` + `perm` 列），再更新前端按钮/后端 `guard.Require`
- 新增/清理权限码后跑 `pnpm quality --case perm-codes-declared`
- 清理旧权限码时同步清理代码引用或基线条目

## 关联

- 检查项：`perm-codes-declared`
- 基线：`quality/baseline/perm-codes.json`
