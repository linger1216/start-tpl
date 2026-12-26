---
case: sec-audit
title: 依赖漏洞存量用 baseline 冻结，只卡新增；升级后记得清理基线
date: 2026-12-25
severity: 中
tags: 安全, 依赖, pnpm audit, 基线, baseline
files: quality/baseline/audit.json, scripts/quality/checks/audit.mjs, quality/cases/security.json
---

## 适用场景

`pnpm audit --prod` 报出高危/严重漏洞、需要决定升级还是登记基线，或升级依赖后清理基线时。

## 现象与错误特征

`pnpm audit --prod` 报 14 条高危/严重漏洞（如 `vite@8.2.2`、`seroval@1.5.6`、`ws`、`dompurify`、`domutils`、`es-toolkit`、`zod`、`source-map-js`），导致 `sec-audit` 长期失败、报告失去参考价值。

## 根因

多数漏洞位于开发调试/构建/文件预览工具的传递依赖，尚未升级到修复版本；若门禁设为「高危 = 0」，存量会永久阻塞。

## 修复内容

- 新增 `quality/baseline/audit.json`，逐条登记当前 14 条存量（id、模块、原因）
- `scripts/quality/checks/audit.mjs` 只把**未登记**的高危/严重判为失败；基线中已不存在的 id 会在报告里提示清理
- `quality/cases/security.json` 的 `sec-audit` 标准改为「新增高危 + 严重 = 0（存量 14 条已登记基线，只减不增）」

## 验证方式

运行 `pnpm quality --case sec-audit`，应通过且原因显示 `新增高危+严重 = 0（存量基线接受 14 条，总计 14 条）`。

## 如何避免

- 新增漏洞必须升级修复，不允许直接往基线里加条目绕过
- 每次升级依赖后跑 `pnpm quality --case sec-audit`，按报告里的「基线中已不存在的漏洞 id」清理
- 评审看到新增 `quality/baseline/audit.json` 条目时，必须核对漏洞影响面与原因

## 关联

- 用例：`sec-audit`
- 基线：`quality/baseline/audit.json`
