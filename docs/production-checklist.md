# 生产环境上线检查清单

## 构建与运行
- [ ] `pnpm build` 已把最新前端同步到 `server/internal/webui/assets`
- [ ] `go test ./server/...`、`pnpm typecheck`、`pnpm check` 全部通过
- [ ] Docker 容器以非 root 用户运行，`/app` 只读或最小权限
- [ ] 运行时区与数据库时区统一（建议 UTC 存、前端本地展示）

## 安全配置
- [ ] 生产关闭 `openapiPath` / `swaggerPath`，或置于内网/管理员鉴权之后
- [ ] `PUBLIC_ORIGIN` / `SITE_URL` 配置为正式域名（HTTPS）
- [ ] 反向代理开启 HTTPS，Cookie 才带 `Secure`；转发时保留 `X-Forwarded-Proto`
- [ ] 修改初始管理员密码，删除/停用演示账号与外链 token
- [ ] `INITIAL_ADMIN_PASSWORD` 不保存在生产环境变量中（首次初始化后再配置）
- [ ] 对象存储使用独立 Access Key，不沿用默认 `minioadmin`
- [ ] 生产环境开启 SMTP，验证忘记密码 / 邮箱验证邮件
- [ ] 数据库备份计划与恢复演练已执行
- [ ] 建议在网关或中间件层开启 HSTS、CSP、`X-Content-Type-Options`、`X-Frame-Options`

## 监控
- [ ] `/healthz`、`/readyz` 接入探针
- [ ] `/healthz/detail` 纳入内部监控（数据库 / 对象存储 / 调度任务计数）
- [ ] 调度管理页可查看任务执行记录
- [ ] 审计日志按保留策略清理（建议每日清理 90 天前记录）

## 模块开关
- `Demo`（导入解析 / 图表）、任务闭环、报表报告、数据系统、全球眼视频、GIS 管理属于示例/业务模块；
  派生新项目可在菜单管理与迁移中按需保留或移除对应菜单与路由。
- `gis_*` 表由外部同步脚本维护，全新环境需先导入 `docs/gis-schema.sql` 及对应数据。
