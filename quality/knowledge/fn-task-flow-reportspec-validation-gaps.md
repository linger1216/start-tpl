---
case: fn-task-flow
title: 报表规格默认值未按字段类型/选项校验，过滤字段 trim 不一致
date: 2026-12-26
severity: 中
tags: reportspec, 默认值, 过滤, trim, ValidateSchema
files: server/internal/library/reportspec/report_spec.go, server/internal/library/reportspec/report_spec_default_filter_test.go
---

## 适用场景

保存报表模板 schema 时校验字段默认值；配置数据范围过滤条件按字段名匹配行数据。

## 现象与错误特征

- `TestValidateSchemaChecksDefaultValueAgainstFieldType` 失败：文本字段默认给数字 `5`、选择字段默认给不存在选项都能保存
- `TestFilterRowsTrimsConditionField` 失败：条件 `Field: " region "` 通过校验但 `FilterRows` 匹配 0 行

## 根因

- `validateField` 的默认值只做 `validDefaultValue`（类型白名单）判断，没有按字段类型/选项调用 `invalidValueReason`
- `ValidateFilters` 用 `TrimSpace` 后的字段名校验，`rowMatchesFilter` 却用原始 `condition.Field` 取行值

## 修复内容

- `server/internal/library/reportspec/report_spec.go`：
  - 非 `TypeArray` 字段在默认值 JSON 合法后再调用 `invalidValueReason(field, value)`，失败返回 `默认值无效: <原因>`
  - `rowMatchesFilter` 用 `strings.TrimSpace(condition.Field)` 取行值

## 验证方式

`go test -count=1 ./server/internal/library/reportspec/ -run 'TestValidateSchemaChecksDefaultValueAgainstFieldType|TestFilterRowsTrimsConditionField'` 通过。

## 如何避免

- 同一份输入在两个阶段使用时，归一化规则必须一致（要么都 trim，要么都不 trim）
- 默认值校验与运行时值校验复用同一个 `invalidValueReason`

## 关联

- 用例：`fn-task-flow`
