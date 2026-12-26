# 六类质量标准

用例与阈值以 `quality/cases/*.json` 为准，本文件是给人看的分类总览。参考了 NocoBase 质量维度、OWASP Top 10、Core Web Vitals、WCAG 2.2、SonarQube 认知复杂度与 Lighthouse 等业界标准。

| 类别 | 检查什么 | 核心标准 | 主要手段 |
|---|---|---|---|
| 功能 | 核心业务场景、单元/集成/端到端测试、路由树同步、接口契约 | 场景失败数 = 0；测试 0 失败；路由树未登记路由 = 0；接口契约不一致 = 0 | `go-tests`、`web-tests`、`e2e-tests`、`routes-sync`、人工走查 |
| 权限 | 未登录、读写越权、权限码声明、登录防护、页面/按钮守卫 | 越权数 = 0；未声明权限码（新增）= 0；登录失败限流/锁定生效 | Go 权限测试、控制器集成测试、`perm-codes`、人工抽查 |
| 安全 | 依赖漏洞、密钥、HTTP 安全头/错误脱敏、认证基础库、上传、环境文件、审计 | 新增生产依赖高危+严重 = 0（存量见基线）；密钥/环境文件入库 = 0；安全头齐全；上传白名单生效；`go vet` 0 问题 | `audit`、`secret-scan`、`env-files`、中间件测试、安全库测试、`go vet` |
| 性能 | 首屏 JS/CSS、Core Web Vitals、Lighthouse、接口响应与响应体、数据库查询 | 首屏 JS ≤ 2 MB、CSS ≤ 250 KB；LCP ≤ 2.5s、INP ≤ 200ms、CLS ≤ 0.1、TTFB ≤ 800ms；Lighthouse Performance ≥ 80；P95 ≤ 300 ms；接口体 ≤ 500 KB；单请求 SQL ≤ 5 条、最慢 ≤ 50 ms | 构建产物统计、Lighthouse/Core Web Vitals 人工实测、压测/EXPLAIN（待接入） |
| 代码质量 | 类型、规范、构建、gofmt、TS 严格模式、代码卫生、复杂度、重复/未用/循环、覆盖率 | 类型 0 错误；biome 0 error 且 warning ≤ 1（存量）；构建成功；未格式化 Go 文件 = 0；严格选项全开；`@ts-ignore/@ts-nocheck` = 0；`console.log/debugger` = 0；新增认知复杂度 > 15 的函数 = 0；覆盖率 ≥ 60%；无新增重复/未用/循环 | `tsc`、biome、构建、`gofmt`、`tsconfig-strict`、`ts-suppress`、`hygiene`、jscpd/knip/dependency-cruiser（待接入） |
| 用户体验 | HTML 元信息、无障碍、响应式、对比度、键盘、触控目标、减少动效、弹窗/列表版式、反馈 | lang/charset/viewport/title 齐全；375/1440 无横向滚动；axe 严重问题 = 0；对比度正文 ≥ 4.5:1、大文本 ≥ 3:1；可键盘完成、焦点可见；触控 ≥ 24×24px；尊重 reduced-motion；错误不只靠颜色；弹窗本身不滚动；列表页四段式同形 | Playwright 基线（已接入）+ axe/Lighthouse/人工确认（待接入） |

## 测试用例覆盖

`quality/cases/*.json` 的检查项负责定义标准与判定；仓库内已有的全部自动化测试（Go 单测/集成、前端 node 单测、Playwright e2e，由 `scripts/quality/discover.mjs` 自动发现，当前 1132 条）按上述六类归入质量目录，最近一次运行会产出每个测试的通过/失败/未验证结果（`report.json` 的 `tests` 字段），系统页面可逐条查看与筛选。

## 存量基线

只冻结已评估的存量问题，只卡新增：

- `quality/baseline/audit.json`：`pnpm audit --prod` 存量高危/严重漏洞
- `quality/baseline/perm-codes.json`：代码使用但菜单种子未声明的权限码（当前仅旧的 `page:demo_grid:view`）

## 参考标准

- **NocoBase 质量标准**（六维指标：功能 / 权限 / 安全 / 性能 / 代码质量 / 用户体验）：<https://docs.nocobase.com/zh-CN/studio/quality/standards/>
- **OWASP Top 10 (2025)** 与 OWASP ASVS：安全风险与验证要求 <https://owasp.org/www-project-top-ten/>
- **Core Web Vitals**（web.dev）：LCP ≤ 2.5s、INP ≤ 200ms、CLS ≤ 0.1、TTFB ≤ 800ms
- **WCAG 2.2**（W3C WAI）：对比度 1.4.3/1.4.11、键盘 2.1.1/2.4.7、触控目标 2.5.8、减少动效 2.3.3、错误识别 3.3.1
- **SonarQube 规则 S3776**：函数认知复杂度阈值 15（> 50 为严重）
- **Google Lighthouse**：Performance / Accessibility / Best Practices / SEO 评分基线

## 判定原则

1. **以实测为准**：每条结论都要有命令输出或证据，不凭感觉。
2. **未验证如实标注**：缺环境（无数据库、未构建、离线）或人工项一律 `unverified`，不算通过。
3. **存量不阻塞**：工具类告警先冻结基线，只卡新增。
4. **反复出现的问题升级为守卫**：经验 → 用例 → 测试/标准；测试失败后修复代码时必须同步写修复经验。
