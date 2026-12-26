---
case: cq-biome
title: biome 允许 1 条存量 warning，不要顺手改 vendored/遗留文件
date: 2026-12-25
severity: 低
tags: biome, lint, 基线, 代码质量
files: quality/cases/code-quality.json, scripts/quality/checks/biome.mjs
---

## 适用场景

修改前端或脚本后运行 biome 检查，看到 `Found 1 warning`，或想顺手清理旧告警时。

## 现象与错误特征

- `pnpm exec biome ci .` 输出：`Found 1 warning.`
- 告警文件：`web/src/components/shared/icons-list.ts`
- 退出码为 0（biome 只有 error 才非 0）

## 根因

这是项目既有基线：`AGENTS.md` 明确约定 `pnpm check` 基线为 0 error / 1 warning，新代码不新增 warning 即可。

## 修复内容

无需修代码。`scripts/quality/checks/biome.mjs` 判定阈值为 `error = 0 && warning <= 1`，`quality/cases/code-quality.json` 的 `cq-biome` 标准写明该存量基线。

## 验证方式

运行 `pnpm quality --case cq-biome`，应通过且原因显示 `error = 0，warning = 1（基线 ≤ 1）`。

## 如何避免

- 改代码后先跑 `pnpm check`（`biome check --write .`），确保不新增 warning。
- 确认要清掉这条存量告警时，同步更新 `checks/biome.mjs` 阈值与 `cq-biome` 用例标准，再一起提交。

## 关联

- 用例：`cq-biome`
- 约定：`AGENTS.md` 自检基线
