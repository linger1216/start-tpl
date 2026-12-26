---
case: fn-web-unit
title: 图表轴标签与刻度边距按字宽估算，标签截断统一走 fitText
date: 2026-12-26
severity: 中
tags: 前端, 图表, SVG, 标签截断, 单测, fitText, estimateTextWidth
files: web/src/components/ui/chart-math.ts, web/src/components/ui/chart-math.test.ts, web/src/components/ui/bar-chart.tsx, web/src/components/ui/line-chart.tsx, web/src/components/ui/scatter-chart.tsx
---

## 适用场景

合并/新增 SVG 图表组件（BarChart、LineChart、ScatterChart、HeatGrid）时，轴刻度、分类标签与格内数值需要塞进固定的 viewBox 槽位；
或测试期望与 `fitText` 的截断规则对不上。

## 现象与错误特征

- 截图里 y 轴刻度被裁：`1,000件` 渲染成 `000件`（固定 `left: 34`，装不下格式化后的刻度）。
- 分类/时间标签被裁成无意义字符：`08:00` → `08:0` / `08:…`，`20:00` 右端出界。
- 散点 x 轴末刻度 `1,400`、`100.0` 被裁；`满意度 %` / `办结率 %` 轴名放反。
- 分组柱里数值标签互相压叠；单测断言失败：`fitText("08:00", 22, 9)` 实际返回 `08:…`，期望写成 `08…`。

## 根因

- 各图表各自写 `clipLabel(text, maxChars)` 或直接用固定字符数（`floor(slot/9)`），没有按 CJK/数字真实字宽估算。
- 轴左边距写死 34，没有按 `format(tick)` 的最宽刻度计算；x 轴首末刻度用 `middle` 锚点，居中的文本超出 viewBox。
- `fitText` 截断时把最后一个字符换成省略号，测试预期漏掉了省略号占位。

## 修复内容

- `chart-math.ts` 新增 `estimateTextWidth(text, fontSize)`、`fitText(text, maxWidth, fontSize)`，保留 `clipText`；`niceTicks` 步长阈值改为 `1.5 / 3 / 7` 让 2 倍步长可用（如 90–98 得 90/92/94/96/98）。
- `bar-chart.tsx`：纵向左边距按最宽刻度动态计算；横向左边距按分类标签宽度 + `showRank` 预留；分组数值标签用 `estimateTextWidth` 判定是否放得下；分类标签改用 `fitText`。
- `line-chart.tsx`：左边距动态、右留 12；x 轴首刻度 `start`、末刻度 `end`；x 标签用 `fitText` 并按 `bandWidth` 计算抽稀步长。
- `scatter-chart.tsx`：左边距按 y 刻度宽度动态计算；x 轴首末刻度锚点修正；轴名位置改为 y 轴名在左上、x 轴名在右下。
- `chart-math.test.ts` 补 `estimateTextWidth` / `fitText` / `stackOffsets` / `linearRegression` / `linePath` / 三种热力布局的用例。

## 验证方式

```bash
pnpm test:web            # 140 项通过（含 chart-math.test.ts）
pnpm typecheck
pnpm exec playwright test web/e2e/datav-showcase.spec.ts   # 1 passed
```

## 如何避免

- SVG 图表里凡是放文字的槽位：轴边距用「格式化后的刻度最大宽度 + padding」算；分类/时间标签统一用 `fitText`，不要再用固定字符数。
- x 轴首末刻度用 `start/end` 锚点，避免居中文本越出 viewBox。
- 写 `fitText` 相关单测时，记住省略号占一个字符位（最后一个可容纳字符会被替换）。
- 新图表组件先查 `chart-math.ts` 是否已有字宽/刻度/截断函数，不要在组件里再写一份 `clipLabel`。

## 关联

- 审查文档：`docs/datav-component-audit.md`
- 组件：`web/src/components/ui/bar-chart.tsx`、`line-chart.tsx`、`scatter-chart.tsx`、`heat-grid.tsx`
- 用例：`fn-web-unit`（前端纯逻辑单测）
