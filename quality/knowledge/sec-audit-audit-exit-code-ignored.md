---
case: sec-audit
title: 依赖审计脚本解析到 JSON 后忽略 pnpm 非零退出码
date: 2026-12-26
severity: 中
tags: audit, pnpm, 退出码, quality, checks
files: scripts/quality/checks/audit.mjs, scripts/quality/checks-fs.test.mjs
---

## 适用场景

`pnpm audit --prod --json` 以非零退出码结束但 stdout 仍是合法 JSON（如网络错误、registry 异常或空 advisories）。

## 现象与错误特征

- `audit 检查对非零退出码且无漏洞条目判失败` 失败：返回 `passed`，reason 显示新增高危+严重 = 0

## 根因

`run` 只处理 `spawnError`/`timedOut`/无法解析，未检查 `result.exitCode !== 0`；解析到 JSON 且 `freshBlocking` 为空就直接通过。

## 修复内容

- `scripts/quality/checks/audit.mjs`：在 `freshBlocking.length === 0` 且 `result.exitCode !== 0` 且 `advisories.length === 0` 时返回 `status: "failed"`，reason 为 `pnpm audit 退出码 <N> 且未解析到漏洞条目`（有存量漏洞时仍按基线放行，不误伤 exitCode=1 的常规行为）

## 验证方式

`node --test scripts/quality/checks-fs.test.mjs` 通过（新增用例断言 failed 且 reason 匹配 `/退出码/`）。

## 如何避免

- 外部命令封装同时检查退出码与输出；只有明确知道非零是预期语义（如 audit 查到漏洞）时才放行

## 关联

- 用例：`sec-audit`
