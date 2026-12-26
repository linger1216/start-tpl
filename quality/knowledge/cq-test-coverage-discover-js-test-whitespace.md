---
case: cq-test-coverage
title: 前端用例发现正则漏匹配 test 与括号间带空白的写法
date: 2026-12-26
severity: 低
tags: quality, discover, JS_TEST_PATTERN, 前端单测
files: scripts/quality/discover.mjs, scripts/quality/discover.test.mjs
---

## 适用场景

在 `web/src/**/*.test.ts` 中用 `test ("标题", ...)`、`it  ('标题', ...)`、`test\t(\`标题\`, ...)` 等带空白写法；运行 `node scripts/quality/discover.mjs` 统计用例。

## 现象与错误特征

- `前端测试标题支持 test/it 与括号之间的空白` 失败：发现结果为 `[]`，用例未登记进质量清单

## 根因

`JS_TEST_PATTERN` 写成 `(?:test|it)\(`，要求 `test`/`it` 后紧贴左括号，不容许空白。

## 修复内容

- `scripts/quality/discover.mjs`：正则改为 `(?:test|it)\s*\(\s*...`，允许调用与括号之间任意空白

## 验证方式

`node --test scripts/quality/discover.test.mjs` 通过，断言三种带空白写法均被发现。

## 如何避免

- 发现器正则覆盖常见格式化差异（空白、换行），并用临时 fixture 测正反场景
- 改发现正则后跑 `discover.mjs --summary` 核对总量

## 关联

- 用例：`cq-test-coverage`
