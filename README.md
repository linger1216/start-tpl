# start-tpl

企业内部管理后台模板：**React 19 SPA + Go(GoFrame v2)**，生产为单个 Go 二进制（前端静态资源内嵌）。

## 功能模块

- 系统设置：用户 / 角色 / 部门 / 菜单 / 字典 / 参数 / 标签 / 文件 / 审计日志（服务端筛选 + diff）/ 数据范围 / 数据插件 / 调度 / 通知模板 / 导入导出中心
- 任务闭环：任务列表、流程模板、填报模板、任务详情（动作流转、评论、附件、提醒、Excel 填报）
- 报表报告（BI）：数据源、分组映射、筛选条件、指标库、报表、报告、分享协作
- 数据系统：数据源、原始数据、数据治理、数据映射、主体档案、数据流程、数据日志
- GIS 管理：网格 / 小区（含楼栋）/ POI / 村的树形筛选、多选上图、重新采集与地图编辑
- 全球眼视频 / 数据局视频预览、通知中心（SSE）、工作台、全局搜索历史与最近访问
- Demo：导入解析（Excel 合并 / 表头识别）、图表示例（Lieflat Charts Lupi Basics 模板）

## 环境要求

- Node ≥ 20.19 + pnpm
- Go ≥ 1.26
- MySQL 8+
- 对象存储（MinIO / RustFS；文件、头像、导入解析图片需要）

## 快速开始

```bash
pnpm install
cp .env.example .env.local          # 填 DATABASE_URL、INITIAL_ADMIN_PASSWORD、MINIO_*
mysql -uroot -p -e "CREATE DATABASE stack_tpl_go CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"
pnpm server:init                    # 执行迁移 + 种子（管理员/菜单/字典/参数/默认流程/桶初始化）
pnpm dev                            # 前端 Vite（默认 3000）
pnpm server                         # 另开终端：Go API（默认 8090，Vite 代理 /api）
```

- 初始管理员：`admin@example.com`，密码为 `INITIAL_ADMIN_PASSWORD`。
- 迁移脚本在 `server/migrations/mysql/*.sql`，由 `server --migrate` / `--init` 幂等执行并记录在 `schema_migrations`。
- 生产构建：`pnpm build` 生成前端并同步到 `server/internal/webui/assets`，随后 `go build ./server` 得到内嵌前端的单个二进制；直接运行后同时提供页面与 `/api/v1`。
- Docker：`docker compose up -d`（MySQL + 对象存储 + 应用，首次启动自动迁移/种子）。

## 常用命令

```bash
pnpm dev                 # 前端开发服务器
pnpm server              # Go API 服务
pnpm server:init         # 迁移 + 种子 + 对象存储桶初始化
pnpm server:migrate      # 仅执行迁移
pnpm server:seed         # 仅执行种子
pnpm build               # 前端构建并同步到 Go 内嵌目录
pnpm typecheck           # TypeScript 类型检查
pnpm check               # Biome 检查/格式化
pnpm go:test             # Go 测试
pnpm test:web            # 前端纯函数单测
```

## 目录

```
web/                      React SPA（Vite + TanStack Router / Query / Table）
server/                   Go 后端
  api/v1/                 HTTP 请求响应结构与路由元数据
  internal/controller/    薄控制器
  internal/service/       业务逻辑
  internal/library/       基础设施（xlsx/导入解析引擎、会话、权限、存储、SSE…）
  internal/webui/         内嵌前端产物与 SPA 回退
  migrations/mysql/       建表基线 + 种子 SQL（单一真源）
  manifest/config/        GoFrame 配置
```

## 约定

- 接口：REST `/api/v1`，响应 `{ code, message, data }`；写接口按权限码 `guard.Require` 保护。
- 数据库：`id varchar(36)` 主键、`created_at/updated_at/deleted_at/created_by/updated_by/status`；无外键；schema 变更只走 `server/migrations/mysql/*.sql`。
- 文件：字节入对象存储，元数据入 `sys_file`；无引用图片超过 30 天由定时任务清理。
- 业务 Excel 导入（数据系统 / 任务闭环）统一复用导入解析引擎的解析与安全预检，业务接口形态不变。
- 视觉规范见 `DESIGN.md`，协作约定见 `AGENTS.md`。
- 运维文档见 `docs/production-checklist.md`、`docs/operations/backup-restore.md`；`gis_*` 表结构见 `docs/gis-schema.sql`（外部同步表，不随迁移创建）。
- 测试：`pnpm test:web`（纯函数）、`pnpm test:e2e`（Playwright 冒烟，需先 `pnpm exec playwright install chromium`）。
