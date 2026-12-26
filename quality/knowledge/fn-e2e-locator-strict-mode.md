---
case: fn-e2e
title: 新增 Playwright 用例未实跑：严格模式定位与隐藏勾选框是主要失败源
date: 2026-12-26
severity: 中
tags: playwright, e2e, strict mode, mock, checkbox, 测试编写
files: web/e2e/*.spec.ts
---

## 适用场景

批量新增或修改 `web/e2e/*.spec.ts`，尤其是用 `page.route` mock 后端、只做过语法检查没实跑的用例。

## 现象与错误特征

首次全量 `pnpm test:e2e` 56 条中 10 条失败，错误集中在四类：

- `strict mode violation: getByText('数据接入', { exact: true }) resolved to 2 elements`（侧栏按钮与页面标题同名；`getByRole('textbox', { name: '报告名称' })` 同时命中顶栏与右侧面板两个输入框；`page.size` 同时出现在行内与弹窗模板）
- `expect(locator).toHaveAttribute('aria-checked', 'true') failed / Received ""`（Base UI `Checkbox` 渲染的是原生 `<input checked aria-hidden tabindex=-1>`，没有 `aria-checked`）
- `element intercepts pointer events`（点击 `#quality-run-functional` 时被 `dialog-overlay` 拦截，因为 input 被隐藏）
- `getByText('127.0.0.1', { exact: true })`、`待我处理` 找不到（文案与子节点拼接成 `127.0.0.1当前设备`、`2 个 待我处理 · ...`，`exact: true` 不匹配）
- `getByText('李四') toHaveCount(0)` 失败（用户搜索为服务端查询，mock 返回固定列表不随 `keyword` 变化）

## 根因

- 页面布局含侧栏/顶栏/弹窗多层同名文案，`getByText`/`getByRole` 不限定容器即触发严格模式
- 测试只做转译/语法检查，断言未对照组件真实 DOM 结构（Base UI 的隐藏 input、拼接文本、服务端查询）
- mock 只返回固定数据，未实现页面依赖的查询参数过滤

## 修复内容

- 限定容器：`page.getByRole("main")` / `#main-content` / `getByRole("dialog")`；标题用 `getByRole("heading", { name })`，入口用 `getByRole("link", { name })`
- 重复文本用 `.first()` 或稳定属性（如 `getByPlaceholder("输入报告名称")`）
- 勾选框用 `toBeChecked()/not.toBeChecked()`，点击走可见的 `<label for="quality-run-*">`
- 拼接文案改正则（`getByText(/127\.0\.0\.1/)`、`getByText(/待我处理/)`）
- mock 按请求 query（如 `keyword`）过滤返回数据，使客户端断言可验证

## 验证方式

- 只重跑失败文件：`pnpm exec playwright test web/e2e/<file>.spec.ts`
- 全量：`pnpm test:e2e`（56 条全部通过）

## 如何避免

- 写 Playwright 用例前先读组件 DOM 结构；默认用 `getByRole("main")` 或 dialog 作用域，不裸用 `getByText`
- 涉及服务端查询参数的搜索/筛选，mock 必须根据 query 动态返回
- 新 e2e 必须实跑通过后再算完成，不能只做语法转译检查

## 关联

- 用例：`fn-e2e`
