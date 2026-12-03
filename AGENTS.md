<!-- intent-skills:start -->
## Skill Loading

Before editing files for a substantial task:
- Run `pnpm dlx @tanstack/intent@latest list` from the workspace root to see available local skills.
- If a listed skill matches the task, run `pnpm dlx @tanstack/intent@latest load <package>#<skill>` before changing files.
- Use the loaded `SKILL.md` guidance while making the change.
<!-- intent-skills:end -->

# start-tpl 项目约定

面向 AI 编码代理。**React SPA(`web/`)+ Go(GoFrame,`server/`)** 后台模板。
只放「从代码里看不出来、且会改变行为」的规矩。

> **早期开发阶段**:以代码和本文件为准,**不主动更新 `doc/`、README**;只有用户明确要求时才写文档。

## 目录

```
web/     React SPA(TanStack Router / Query)
server/  Go(api/v1 → controller → service → dao/do/entity)
hack/    GF CLI 配置在 server/hack/config.yaml
```

旧 TanStack Start 全栈版本封存在 tag `archive/tanstack-start-v1`;`doc/` 里描述旧栈的文档只作历史参考。

## 常用命令(根目录)

```bash
pnpm dev              # 同时起 Go(8090) + Vite(3000)
pnpm dev:web          # 只起前端
pnpm server           # 只起后端
pnpm typecheck        # tsc --noEmit
pnpm check            # biome check --write
pnpm build            # 前端生产构建
pnpm generate-routes  # 改 web/src/routes/ 后必跑
pnpm go:test          # go test ./server/...
```

DAO 生成:`cd server && gf gen dao`(先填 `server/hack/config.yaml`)。

## 硬规矩

**接口**
- 只用 REST,路径按社区规范:集合复数、分页走 query、批量删除 `DELETE ?ids=`、关系用子资源。
- Req/Res 命名 `<动作><资源>Req/Res`;响应 `{code,message,data}`,**data 直接给对象,不套 item**。
- 业务对象嵌 `v1.CommonDto`;时间 `createdAt/updatedAt`;`status` 为 `0/1` 数字;操作人只从会话取。
- 写接口必须 `guard.Require("sys:*")`;读接口按页面码或仅要求登录。管理员旁路、权限未启用放行见 `service/permission`。
- 公共值转换统一 `internal/library/convert`,不要各 controller/service 重复写 `optional/timeString`。
- 函数命名必须体现「对象 + 动作」,不用宽泛名:`get`/`validate`/`clearFailures`/`rowsOf` 这类要写明对象
  (如 `getShareLink`、`encodeAllowedPaths`、`resetLoginLockout`、`rowsFromRecords`)。
- 所有 `api/v1` Req 的必填/格式/长度用 GoFrame `v:"required|email|max-length:..."` 声明,中文别名用 `p:"..."`;
  校验失败由 `middleware.Response` 统一转 `40000/400`。controller 不再手写参数存在性/格式判断;
  service 只保留业务不变量(唯一性、锁定、权限等)。中文文案在 `server/resource/i18n/zh-CN/validation.toml`。

**文档**
- 开发早期不维护 `doc/`、README;不为了让文档同步而改它们。用户明确要求时才更新。

**数据库**
- `dao/internal`、`model/do`、`model/entity` 只能 `gf gen dao` 生成,禁止手写/手改;外层 `dao/*.go` 可加自定义方法。
- schema 变更走 `server/migrations/mysql/*.sql`;生成物提交。
- 所有表:`id varchar(36)` 主键、`created_at/updated_at/deleted_at/created_by/updated_by/status`;无外键,业务层约束。
- 业务含义的状态列必须改名(如 `file_status`),不能占用通用 `status`。
- 软删写 `deleted_at`;账号/会话/授权/关联/令牌等硬删必须 `.Unscoped().Delete()`,否则 GoFrame 自动软删会占住唯一键。
- 守卫测试 `internal/library/schema` 会校验上述规则。

**前端**
- 数据只走 `src/lib/api`(`useQuery(api.x.queryOptions())` 形状);组件里禁止直接 `fetch`/axios。
- 未登录/无权限由 `(main)/route.tsx` 客户端守卫处理;401 统一跳登录。
- 同类页面必须同形;禁止薄封装(删掉后调用点能直接写出来 = 删)。
- 主操作用 `Button`;行内小动作用 `ActionButton`;页面刷新用 `RefreshButton`。
- 表单/详情用 `DetailRow` 单列内联;**创建/更新时间不进字段列表**。
- 列表页 = 页头 → StatCards → 卡外工具条 → 卡内表格 + 分页;弹窗用 `DIALOG_FIT`。
- **弹窗本身不出滚动条**,只让内部区域滚。
- 视觉 token 在 `web/src/styles.css`;版式与组件行为以现有代码为准。
- `web/src/components/ui/` 是 vendored;不要顺手修它的 lint,改配置不改组件。
- 版本:React 19、TanStack Router/Query/Table、Tailwind v4(无 config 文件)、Base UI(**不是 Radix**)。

## 自检

```bash
pnpm typecheck && pnpm check && pnpm build
pnpm go:test
```

改了 `web/src/routes/` → `pnpm generate-routes`。
基线:`pnpm check` = 0 error / 1 warning(`shared/icons-list.ts`),新代码不要新增 warning。
