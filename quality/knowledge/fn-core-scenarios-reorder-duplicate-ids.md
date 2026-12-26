---
case: fn-core-scenarios
title: 菜单/部门/标签重排未拒重复 ID，会导致部分写入
date: 2026-12-26
severity: 中
tags: 重排, reorder, 重复ID, 菜单, 部门, 标签
files: server/internal/service/menu/menu.go, server/internal/service/department/department.go, server/internal/service/tag/tag.go, server/internal/service/menu/reorder_duplicates_test.go, server/internal/service/department/reorder_duplicates_test.go, server/internal/service/tag/reorder_duplicates_test.go
---

## 适用场景

调用 `Reorder`（菜单、部门）或 `Move`（标签）提交同父节点排序列表。

## 现象与错误特征

- `TestReorderMenusRejectsDuplicateIDs` / `TestReorderDepartmentsRejectsDuplicateIDs` / `TestMoveTagRejectsDuplicateOrderedIDs` 均返回 `<nil>`，重复 ID 列表被接受并部分更新 sort
- 标签 `Move` 中 `sameSet` 只比集合与长度，`[a,a]` 能通过全部子节点检查

## 根因

- 菜单/部门只检查 `len(siblings) != len(orderedIDs)` 与每个 ID 属于 siblings，重复 ID 可凑足长度
- `sameSet` 用 map 去重比较，忽略重复元素

## 修复内容

- `menu.Reorder` / `department.Reorder` 在遍历时用 `seenOrdered` 判断重复并返回 400 `排序列表不能包含重复节点`
- `tag.Move` 在 `sameSet` 校验前先检查 `orderedIDs` 重复

## 验证方式

`go test -p 1 -count=1 ./server/internal/service/menu/ ./server/internal/service/department/ ./server/internal/service/tag/ -run 'TestReorderMenusRejectsDuplicateIDs|TestReorderDepartmentsRejectsDuplicateIDs|TestMoveTagRejectsDuplicateOrderedIDs'` 通过。

## 如何避免

- 集合相等校验必须同时检查长度、成员与唯一性；或先校验无重复再比较
- 重排类接口在写库前完成全部结构校验，避免部分更新

## 关联

- 用例：`fn-core-scenarios`
