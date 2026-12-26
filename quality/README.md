# 质量管理

仓库内的质量基座：按 6 大维度登记测试用例与标准，一条命令实测并生成报告，修复经验沉淀在仓库里供人和 AI 共读。

- 质量检查项与标准：`quality/cases/*.json`（唯一事实来源，当前 58 项，覆盖功能/权限/安全/性能/代码质量/用户体验六类）
- 全部自动化测试用例：由 `scripts/quality/discover.mjs` 自动扫描 `server/**/*_test.go`、`web/src/**/*.test.ts`、`web/e2e/**/*.spec.ts` 得到（当前 1132 条），按六大类归类，运行结果明细随报告写入 `report.json` 的 `tests` 字段；Go 测试的中文目的说明由 `quality/go-test-descriptions.json` 提供（文件用途 + 方法名词表 + 精确覆盖），页面展示目的说明而不是类名
- 修复经验：`quality/knowledge/*.md`
- 存量基线：`quality/baseline/*.json`（依赖漏洞 audit、权限码 perm-codes）
- 运行报告：`quality/reports/`（本地生成，不入库）

## 命令

```bash
pnpm quality                 # 运行全部用例并生成报告
pnpm quality --category security,code-quality
pnpm quality --list          # 只列出用例与标准
pnpm quality --case cq-biome # 只跑指定用例
pnpm test:quality            # 质量工具自身单测
```

## 系统页面（/quality）

后台菜单「质量管理」提供三个页签：用例目录、运行记录、修复经验。用例目录包含六类标准卡片，以及「全部测试用例」（自动发现的 1132 条 Go/前端/E2E 测试，可按类别/来源/关键字筛选并显示最近结果）与「质量检查项」（58 项带检查内容与达标标准的检查项）两个视图。

- 接口：`GET /api/v1/quality/catalog`、`GET /api/v1/quality/runs`、`GET /api/v1/quality/runs/{id}`、`POST /api/v1/quality/runs`、`GET /api/v1/quality/knowledge`。
- 读接口需要 `page:quality:view`（菜单页面码），手动运行需要 `sys:quality:run`。
- 一键运行由服务端调起 `node scripts/quality/run.mjs --out ...`，因此**运行服务端的环境需要有 node 且能访问仓库根目录**；结果写入 `qc_run` 表与 `quality/reports/runs/<运行ID>/`。
- 运行历史保存在数据库（`qc_run`）；每条测试用例的累计运行次数/失败次数保存在 `qc_test_stat`，服务启动时会自动从历史报告补记（`stats_recorded` 标记避免重复累计）。修复经验仍以 `quality/knowledge/*.md` 为唯一事实来源（UI 只读展示）。

报告输出：

- `quality/reports/<时间戳>/summary.md`（人读）
- `quality/reports/<时间戳>/report.json`（机读，含完整证据）
- `quality/reports/latest/`（最近一次副本）

## 用例状态

| 状态 | 含义 |
|---|---|
| passed | 实测满足标准 |
| failed | 实测不满足标准 |
| unverified | 未验证：人工用例，或环境不具备（如未配置数据库、未构建、离线） |

未验证不阻塞退出码；存在 failed 时 `pnpm quality` 退出码为 1。

## 用例字段

| 字段 | 说明 |
|---|---|
| `id` | 全局唯一，形如 `<类别前缀>-<短名>` |
| `title` | 用例名 |
| `checks` | 检查什么 |
| `standard` | 达标标准（可判定） |
| `verify` | 验证方式：`command`（跑命令）、`check`（`scripts/quality/checks/` 下脚本）、`manual`（人工确认） |

`command` 可选 `skipMarker`：输出包含该标记（如 Go 测试的 `--- SKIP:`）时判为未验证而不是通过。

## 如何新增用例

1. 在对应 `quality/cases/<类别>.json` 的 `cases` 里追加一条，写清「检查什么」和「标准」。
2. 能自动化的用 `command` 或新增 `scripts/quality/checks/<脚本>.mjs`（导出 `run({ root, runCommand })`，返回 `{ status, summary, evidence, metrics }`）。
3. 只做人工确认的用 `manual`，首次运行会如实标为未验证。
4. 跑 `pnpm quality --case <新 id>` 验证。

## 如何沉淀修复经验

**流程要求：测试运行失败后，修复代码时必须同时写入修复经验；没写经验不算修复完成。** 同一问题重复出现时更新已有文件，不要新建重复条目。

在 `quality/knowledge/` 新建或更新 `<case-id>-<短名>.md`，可复制 `_template.md`，字段要求与完整模板见 `quality/knowledge/README.md`：

```markdown
---
case: cq-biome
title: 一句话概括
---

## 现象
## 根因
## 修复
## 如何避免
```

报告会自动把对应 case 的经验列出来；同一问题反复出现时，把它升级成一条标准或用例。
