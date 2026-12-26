---
case: perm-cross-role
title: 数据范围祖先 Mine 标记依赖顺序、内置插件更新误报 404、街镇子树含停用部门
date: 2026-12-26
severity: 中
tags: datascope, 数据权限, Mine, 内置插件, 停用部门, 街镇子树
files: server/internal/service/datascope/context.go, server/internal/service/datascope/plugins.go, server/internal/service/datascope/context_test.go, server/internal/service/datascope/plugins_guard_test.go, server/internal/service/datascope/street_subtree_test.go
---

## 适用场景

用户同时直属父部门和子部门时构建数据范围上下文；更新内置值域插件；`my_street_tree` 输出街镇子树。

## 现象与错误特征

- `TestCollectDeptAncestorsMarksDirectDeptsRegardlessOfOrder` 失败：顺序 `[child parent]` 时祖先父部门 `Mine:false`，`my_dept_only` 误排除直属部门
- `TestUpdatePluginRejectsBuiltinBeforeLookup` 得到 `插件不存在`（404）而非 403
- `TestStreetSubtreeExcludesDisabledDepartments` 停用部门出现在子树中

## 根因

- `collectDeptAncestors` 边遍历边填充 `mineSet`，先处理子部门时父部门已标记为祖先且 `Mine=false`
- `UpdatePlugin` 先查库判存在再判 `isBuiltin`，内置插件没有数据库行，直接落到 404
- `streetSubtree` 只过滤 `deleted_at`，未过滤 `status=1`

## 修复内容

- `context.go`：抽出 `collectDeptAncestors`，先填充全部直属部门 `mineSet` 再沿父链收集
- `plugins.go`：`UpdatePlugin` 在查库前判断 `isBuiltin` 返回 403；`streetSubtree` 查询增加 `.Where(cols.Status, 1)`

## 验证方式

`go test -p 1 -count=1 ./server/internal/service/datascope/ -run 'TestCollectDeptAncestorsMarksDirectDeptsRegardlessOfOrder|TestUpdatePluginRejectsBuiltinBeforeLookup|TestStreetSubtreeExcludesDisabledDepartments'` 通过。

## 如何避免

- 集合判定先全量标记再遍历，避免处理顺序影响结果
- 守卫判断（内置/权限）放在查库之前，错误码才准确
- 部门/组织类查询统一过滤 `deleted_at IS NULL AND status = 1`

## 关联

- 用例：`perm-cross-role`
