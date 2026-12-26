---
case: cq-ts-strict
title: 解析 tsconfig.json 时去注释不能误伤字符串里的 /* 通配路径
date: 2026-12-25
severity: 低
tags: TypeScript, tsconfig, JSONC, 质量工具
files: scripts/quality/checks/tsconfig-strict.mjs
---

## 适用场景

解析带注释的 JSON 配置（tsconfig.json 等），或编写静态检查脚本读取配置时。

## 现象与错误特征

`cq-ts-strict` 首版报错：

```
解析 tsconfig.json 失败: Bad control character in string literal in JSON at position 315 (line 17 column 9)
```

## 根因

初版用正则删除 `/* ... */` 块注释；但 `tsconfig.json` 的 `paths` 里有 `"#/*": ["./web/src/*"]`，其中的 `/*` 被当成注释起点，一直吞到后面真正的 `/* Bundler mode */` 结束符，字符串被破坏导致 JSON 非法。

## 修复内容

`scripts/quality/checks/tsconfig-strict.mjs` 改为逐字符状态机剥离 JSONC 注释：跟踪字符串与转义，字符串内部不识别注释；注释支持 `//` 与 `/* ... */`。

## 验证方式

运行 `pnpm quality --case cq-ts-strict`，应通过并输出四个严格选项均为 `true`。

## 如何避免

- 解析 JSONC/带注释 JSON 时使用能感知字符串的状态机（或成熟 JSONC 解析器），不要用朴素正则删注释
- 配置里出现 `/*`、`//` 这类路径通配时，检查脚本要加测试用例覆盖

## 关联

- 检查项：`cq-ts-strict`
