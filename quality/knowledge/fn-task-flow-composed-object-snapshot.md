---
case: fn-task-flow
title: 对象填报组合快照不能直接当作单行对象校验
date: 2026-12-26
severity: 高
tags: task, reportspec, 对象填报, 组合快照, __records, 校验
files: server/internal/service/task/report.go, server/internal/service/task/report_composed_validation_test.go
---

## 适用场景

对象型（KindObject）填报在带子任务汇总提交（`SubmitTaskReportToParent`）时，会把本级或子任务行拼成 `{__records, __sources}` 组合壳传给校验函数。

## 现象与错误特征

- 测试 `TestValidateSubmittedReportValueAcceptsComposedObjectSnapshot` 失败：合法组合快照报 `此项必填`（或未知字段错误）
- 子任务已正常填报，父任务提交仍提示必填字段缺失

## 根因

`validateSubmittedReportValue` 对 `KindObject` 直接调用 `reportspec.ValidateValue(schema, value)`，传进去的是整个组合壳 map，而不是壳里的每一条数据行；`__records`/`__sources` 因此被当成字段名参与校验。

## 修复内容

- `server/internal/service/task/report.go`：`validateSubmittedReportValue` 在 `KindObject` 分支先判断 `value` 为 map 且含 `__records` 键，是组合快照时用 `reportspec.RowsOf(schema, value)` 拆行逐条 `ValidateValue`；普通单行对象仍走原逻辑。

## 验证方式

`go test -count=1 ./server/internal/service/task/ -run TestValidateSubmittedReportValueAcceptsComposedObjectSnapshot` 通过。

## 如何避免

- 凡是对 `KindObject` 做校验/读取的入口，先区分「单行对象」与「组合壳」；统一经 `reportspec.RowsOf` 取行再校验
- 带子任务提交路径补组合快照的正反用例，避免只测普通单行

## 关联

- 用例：`fn-task-flow`
