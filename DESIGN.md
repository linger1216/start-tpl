# Design System —— 「公文 · 纸墨」+ #417 浮空外壳

> 冷灰纸面、墨色文字、低饱和黛蓝主强调,配 8 色低饱和点缀色。层级靠留白、描边与极轻阴影,不靠装饰线。
> 克制优先:主操作只用黛蓝;点缀色只落在图标、标签与小面积色块上,不做装饰。
> 外壳(侧栏 + 右侧内容区)采用 Lucian UX/UI Prompt #417 的浮空圆角卡片与弹簧滑块,视觉口径见 §5。

本文件是视觉口径的说明文档;token 的单一真源是 `web/src/styles.css` 与外壳作用域样式
`web/src/components/layout/sidebar-u417.css`。两者冲突时以代码为准,并回来修本文档。产品定位见 `PRODUCT.md`。

## 0. 四条纪律

1. **不用装饰竖条**:品牌区、表格行、通知、Alert 都不画左侧色条;层级靠缩进、间距和字重。
2. **不用彩色顶线与渐变分隔**:页头、卡片、顶栏不做渐变描边;分隔只用 1px 中性线或色差。唯一允许的渐变实心块是侧栏品牌牌(blue → sky → teal,28px 小面积,作系统标识),不扩散到分隔线、大面积铺底或业务组件。
3. **主强调只有一个**:黛蓝负责主按钮、链接、焦点环和选中态;墨色负责文字。印泥红只保留给驳回/批注等语义位。点缀色谱只用于图标底、模块图标、分类标签与数据编码,不做按钮主色、不做装饰线。
4. **状态不靠颜色单独表达**:状态用文字 + 软底 + 圆点/图标组合,颜色只是辅助。

## 1. 色板

### 1.1 原语

| token | 亮色 | 用途 |
| --- | --- | --- |
| `--paper` | `#f6f7f9` | 画布:中性冷灰 |
| `--paper-raised` | `#ffffff` | 卡面、弹窗 |
| `--paper-panel` | `#f1f3f6` | 次级区、表头、次级按钮面 |
| `--ink` | `#17191e` | 正文与主文字 |
| `--ink-soft` | `#5a606b` | 次要文字、说明 |
| `--line` | `#e4e7ec` | 1px 分隔与控件边 |
| `--seal` | `oklch(0.5 0.11 38)` | 仅驳回、批注等语义位 |
| `--seal-fg` | `oklch(0.42 0.11 38)` | 印泥红小字 |

语义层名不变:`--background / --foreground / --card / --popover / --primary / --secondary / --muted / --border / --input / --ring / --destructive`。其中 `--primary: var(--hue-blue)`。

外壳作用域(`.u417` 侧栏 / `.u417-main` 右侧内容区)的 `--ux-*` 全部映射到上述语义与点缀变量,不新增硬编码色值:
`--ux-surface: var(--card)`、`--ux-surface-2: var(--secondary)`、`--ux-surface-3` 由 `--secondary` 与 `--border` 混出、
`--ux-ink / -2 / -3` 取文字层级、`--ux-accent: var(--primary)`、`--ux-accent-ink: var(--primary-foreground)`、
`--ux-line / -2` 取 `--border / --line-strong`、`--ux-grad` 取 `--hue-blue / --hue-sky / --hue-teal`、
`--ux-shadow / --ux-shadow-strong` 亮暗各一套(见 §7)。

### 1.2 功能色

| 语义 | 亮色 | 软底 |
| --- | --- | --- |
| success | `oklch(0.44 0.09 155)` | 实体色 9% 混纸白 |
| warn | `#8a6100` | 实体色 10% 混纸白 |
| danger | `oklch(0.47 0.13 20)` | 实体色 8% 混纸白 |

告警只用这三组,不用点缀色替代。暗色下 `-fg` 往夜墨方向压、`-soft` 提到 22% 混夜墨。

### 1.3 点缀色

八个低饱和色相,每色五角色:`--hue-X`(实体)/ `-fg`(文字)/ `-soft`(10–13% 软底)/ `-line`(28–32% 描边)/ `-on`(实心块前景)。

`blue oklch(0.45 0.10 259)`、`violet 0.50 0.11 293`、`teal 0.52 0.09 197`、`amber 0.60 0.11 80`、`rose 0.54 0.11 14`、`emerald 0.50 0.10 162`、`sky 0.56 0.10 232`、`orange 0.60 0.12 55`。

模块建议色(一级导航、页头图标块、该模块页面图标共用):

| 模块 | 色相 |
| --- | --- |
| 工作台 | blue |
| 我的通知 | orange |
| 全球眼视频 | sky |
| 任务闭环 | violet |
| 数据系统 | teal |
| 系统设置 | emerald |

用途仅限:指标卡图标底、侧栏/页头/卡片标题图标、分类标签、有含义的数据编码、按值稳定哈希的随机点色标签与头像。一屏点缀色不超过 4 个色相(外壳品牌渐变与模块固定色不计);不做大面积铺底、不做装饰线、不做主按钮底色。告警语义永远走 success/warn/danger,不用 `emerald` 冒充成功。

### 1.4 点缀落点

| 位置 | 形态 |
| --- | --- |
| 侧栏品牌区 | 28px 圆角牌(9px 圆角,blue→sky→teal 渐变 + 标题首字/图标)+ 标题与副标题,无分隔线 |
| 页头标题 | 32px 圆角图标块(10px 圆角,模块 `soft` 底 + `fg` 图标),紧贴标题左侧 |
| 侧栏菜单 | 默认图标走 `--ux-ink-3`;激活项文字墨色、图标 `--ux-accent`;收起态同规则 |
| 指标卡 | 36px 圆角图标块,`bg-hue-X-soft text-hue-X-fg` |
| 卡片标题 | 24px 圆角图标块或 `hue-X-fg` 图标 |
| 标签 / 头像 | 8 色随机点色,按值稳定哈希,不随重渲染跳色 |
| 快捷入口 | 26–28px 图标块,按目标模块着色 |

## 2. 字体与字阶

- `--font-heading` 与 `--font-sans` 都是无衬线 Haas 栈,回退到系统字体;不假设商用字体已安装。
- 正文 14px/1.6;数字统一 `tabular-nums`。
- 页标题 22px/600,字距 `-0.01em`;区块/卡片标题 15px/600。
- 指标数字 26px/600,字距 `-0.01em`;单位为 12px muted。
- 表头 12px/500,字距 `0.03em`,不用全大写。
- 辅助文字最小 12px;正文不使用 10/11px,外壳副标题与计数徽标可到 10–11px。
- 外壳品牌标题 15px/800、字距 `-0.03em`;副标题 11px/500;菜单项 13px/600。

## 3. 圆角、边框与阴影

- 圆角按容器分层:
  - **20px**:外壳浮空面板(侧栏卡 + 右侧内容卡);
  - **12px**:业务卡片、统计卡、弹窗(`rounded-xl`);
  - **10px**:小面板、页头图标块、信息浮层、KPI 卡;
  - **11px**:侧栏菜单项、顶栏图标按钮与搜索入口(外壳专属,不推广到业务卡片);
  - **9px**:侧栏品牌牌;
  - **6px**:主按钮、输入框、选择器、菜单/下拉浮层等控件;`2px` 小方角;圆点与头像 50%。
- 不引入 16/24px 大圆角;`rounded-2xl`、`rounded-3xl` 不映射。
- 边框统一 1px `--line`;强调描边用 `--line-strong`(墨 16% 混线),不用品牌色描边。
- 阴影分两族:
  - 业务层三档 `shadow-raise-1|2|3`:静置 / 悬停 / 浮起,只做纸叠纸的层级,不发光;
  - 外壳浮空面板固定一档:`0 0 0 1px var(--ux-line), 0 1px 2px var(--ux-shadow), 0 20px 40px -24px var(--ux-shadow-strong)`,侧栏与右侧面板共用,侧栏不另画右边框。
- hover 只允许加深描边或换阴影档;禁止位移、变色相、`transition-all`。例外仅外壳两处:#417 折叠圆钮 hover `scale(1.12)`,菜单图标按压 `scale(0.85)`(见 §6)。

## 4. 组件

### 4.1 按钮

- Primary:黛蓝底 + 纸白字 + 6px 圆角;hover 压深,active `scale(0.985)`。
- Secondary:纸白底 + 墨字 + 1px `--line`;Ghost:无底,只换 hover 面。
- Destructive:描边款,`border-danger/25 + text-danger`,不做实心红。
- 尺寸:lg 40 / default 36 / sm 32 / xs 28 / icon 36 / icon-sm 32。
- 外壳顶栏的图标按钮、搜索入口与用户触发器走 11px 圆角,搜索入口用 `bg-secondary` 药丸面,与侧栏菜单项同形;通知铃铛同步 11px。
- 按钮/链接的焦点统一由全局 `outline: 2px solid var(--primary); outline-offset: 2px` 提供,组件不再自绘光环;文本输入见 4.3。

### 4.2 卡片与弹窗

- 卡片:纸白底、1px `--line`、12px 圆角,静置不带投影;只有整卡可点时才用 `interactive`,hover 到尾线加深 + `shadow-raise-1`,不变蓝。
- 卡片内部结构固定:标题 → 说明 → 内容 → 动作;创建/更新时间不进字段列表。
- 卡片落在右侧浮空内容面板(白底)上,靠 1px `--line` 与留白区分,不靠底色差;统计卡与卡片同形。
- 弹窗:12px 圆角、`shadow-raise-3`、`DIALOG_FIT` 控制最大高度;弹窗本身不滚,只让内部区域滚。
- 弹窗必须有可访问标题;关闭按钮保留 `sr-only` 文案。

### 4.3 输入

- 高度 36px,6px 圆角,纸白底,1px `--line`。
- focus 只把 1px 边框改成 `primary/45`,不加外环;错误态用 `aria-invalid` + `border-danger`。
- 标签在上方,12px/500;提示文字 12px muted。

### 4.4 批注

驳回理由、管理员代删留痕、征询回复的批注位:左侧 2px 印泥红竖线 + 「批注」小标 + 正文。
这是**唯一允许的装饰竖线**;普通评论不用批注皮。

### 4.5 表格与列表

- 表头:`bg-muted` + 12px/500 muted + 下边框;`sticky top-0`,背景不透明。
- 行高由 `11px 12px` 内距决定;行 hover 用 `--af-hover`,选中用 `--af-selected` 软蓝底。
- 行内不画左侧色条;选中与 hover 只换底色。
- 排序表头必须带 `aria-sort`,表头单元格 `scope="col"`。
- 空态区分「暂无数据」与「没有匹配的数据」,不只写「无数据」。

### 4.6 交互组件(Lucian UX/UI 移植)

参考 `ui参考.txt` 的 14 个组件与数据系统模块补充检索的 #083 / #075,全部保留其动效参数与可访问性,颜色映射到项目语义 token;演示数据替换为项目真实数据。组件根节点带 `ux uNNN` 作用域,样式集中在 `web/src/components/ui/lucian.css`,不新增硬编码色值。

| 组件 | 编号 | 页面现状落点 | 交互与落点 |
| --- | --- | --- | --- |
| 弹性标签页 | #416 | `ui/tabs.tsx` 的 `segmented` | 滑块用 `left/right` 双过渡,切换时先拉长再追上;激活项不再叠底色与阴影;面板淡入上浮 |
| 关键数据卡片 | #426 | `modules/shared/stat-cards.tsx` | 数字逐位列字往返滚动;进入视野播放一次,悬停重播(冷却 900ms);字符串值保持静态 |
| 搜索自动补全 | #429 | `ui/search-select.tsx` | 高亮底板 `translateY` 滑动;选项逐条入场;输入依旧过滤真实 `options` |
| 日期选择器 | #431 | `ui/date-picker.tsx` | 保留四箭头年月导航与本地 `YYYY-MM-DD` 口径;选中日弹跳缩放,今天保留内描边 |
| 复选框/单选/开关 | #433 | `ui/checkbox.tsx` / `radio-group.tsx` / `switch.tsx` | 勾号描边绘制 + 回弹;单选点弹簧放大;开关按压时滑块先拉长再滑动;真实 checked 均由 Base UI 或原状态驱动 |
| 删除确认对话框 | #436 | `modules/shared/confirm-dialog.tsx` | 删除语义才显示垃圾桶图标并有回弹入场;确认/取消保留原 props、pending 与焦点管理 |
| 发布进度按钮 | #438 | `ui/button.tsx` | `loading` 显示旋转圈并 `aria-busy`,禁用重复点击;`success` 绘制勾号并回弹;不改变原 `variant/size` |
| 骨架屏卡片 | #439 | `ui/skeleton.tsx` | 保持 1 张卡 / 4 卡网格与表格行;扫光 1.25s;`aria-hidden` 不变 |
| 结账步骤条 | #444 | `modules/task-close/task-flow-spine.tsx`、`data-system/sources-page.tsx` | 已到达节点出勾号并弹入,当前节点用静态描边环(去掉无限脉冲),保留时间、驳回章、锁与 `aria-current`;数据源详情的四段流程按「已完成 / 当前 / 未开始」复用同一节点样式 |
| 分页导航 | #449 | `modules/shared/pagination-control.tsx` | 页码区固定 7 个槽位、滑块弹簧位移、箭头按压缩放;每页条数胶囊改用同一弹簧曲线 |
| 队列条转进度条 | #083 | `data-system/sync-progress.tsx`、`data-system/sync-run-list.tsx` | 排队/未取到总数时用两段不定进度条;拿到总行数后同一轨道切为确定进度;状态胶囊按 pending/running/success/failed 着色,活动态带呼吸点 |
| 上传进度面板 | #075 | `data-system/raw-import-dialog.tsx` | 对话框内上传用 38px 圆环与 5px 文件进度条,百分比来自真实上传事件;上传完成出勾号,失败变红条并提供重试按钮 |
| 彩色标签输入 | #029 | `ui/tag-input.tsx` | 标签颜色按值哈希取 8 个点缀色相;输入框包住标签、`Enter / 逗号` 添加、空值退格两段删除、超限抖动;保留原 `onChange` 结构与多值解析 |
| 日期范围日历 | #030 | `ui/date-range-picker.tsx` | 保留左侧预设与双月 `Calendar`;起止与区间中段用软底连接,端点弹入;两次点击自动收起逻辑不变 |
| 周期分段控件 | #047 | `ui/tabs.tsx` 的 `segmented` | 与 #416 共用一套滑块;按钮按压 `scale(0.94)`;不新增折线图/演示数据 |

- 上述组件**不引入**参考源码里的装饰性无限脉冲/光晕;加载态的扫光、旋转圈与不定进度段除外(它们是加载信号)。
- 新增 token 均映射:`--ux-surface: var(--card)`、`--ux-surface-2: var(--secondary)`、`--ux-surface-3` 混色、`--ux-ink*` 取文字层级、`--ux-accent: var(--primary)`、`--ux-accent-2: var(--hue-sky)`、`--ux-accent-soft` 主色 12%、`--ux-line*` 取 `--border / --line-strong`、`--ux-mint: var(--success)`、`--ux-warn: var(--warn)`、`--ux-danger: var(--danger)`、`--ux-ease: cubic-bezier(.2,.8,.2,1)`、`--ux-spring: cubic-bezier(.34,1.45,.64,1)`。
- 组件尺寸服从项目密度(控件 28–40px),保留参考的圆角比例、位移幅度与曲线,不照搬 340×300 展示画布。

## 5. 布局

- 8px 基线,常用间距 4/8/12/16/24/32/48。
- **外壳(#417 浮空双卡)**:冷灰画布上并排两张 20px 圆角浮空卡 —— 左侧导航卡 + 右侧内容卡。
  - 外距 8px(侧栏 `p-2`,右侧 `.u417-main` `padding: 8px`),两卡间距 16px,上下边距对称。
  - 侧栏宽度:展开 240px / 迷你图标栏 80px / 完全隐藏 0;收起形态由系统参数
    `ui.sidebar.collapsed_mode` 决定(`lib/sidebar-mode.ts`)。卡内 `padding: 12px 10px`,品牌区高 36px、下留 8px。
  - 侧栏菜单项高 40px、圆角 11px;激活态由一块 `.u417-pl` 滑动底板表示(`--ux-surface-2` + 1px 内描边),
    底板用 `offsetTop` 定位、分组展开/收起过渡结束后重新量取;菜单项文字墨色、图标 `--ux-accent`。
  - 折叠按钮 `.u417-tg` 是跨在侧栏右缘的 24px 圆形按钮(外移 12px),不进菜单流;收起时箭头旋转 180°。
  - 右侧内容卡:与侧栏共用描边与阴影;顶栏高 56px、**无下边框/无灰底**,水平内距 20px;主体 `px-5 pt-2 pb-5`(左右 20 / 上 8 / 下 20),与顶栏左缘对齐。
  - 侧栏与画布不画右边框,用浮空卡阴影分出层次;路由加载进度条保留(视口顶部固定 2px 主色),只做加载信号。
- 列表页骨架固定:页头 → StatCards → 卡外工具条 → 卡内表格 + 分页。
- 页头左侧标题 + 说明入口,右侧动作组;标题下不再画分隔线;`.page-head` 背景透明,不盖住浮空面板。
- 折叠分组用 `grid-template-rows: 0fr → 1fr`,收起面板加 `inert`;同一 DOM 在展开/迷你栏两态间切换,
  迷你态靠 `.u417.is-rail` 控制文字淡出(`.u417-lb`),名称走原生 `title` / `aria-label`(侧栏裁切滚动,不用自绘浮层)。
- 窄视口(<1024px)默认收起侧栏、隐藏面包屑;统计卡允许换行,每张最小 10rem。

## 6. 动效

- **业务层**:曲线 `var(--ease-brand)` = `cubic-bezier(0.22, 1, 0.36, 1)`;三档 **100ms 反馈 / 160ms 默认 / 220ms 入场**。
- **外壳 #417 专属曲线**:
  - 侧栏宽度伸缩:`0.6s cubic-bezier(0.3, 1.3, 0.45, 1)`,右侧面板由 flex 自然跟随;
  - 菜单高亮底板滑动:`0.55s cubic-bezier(0.3, 1.45, 0.5, 1)`(首帧就位不滑,之后切换才播);
  - 图标 / 折叠钮弹簧:`var(--ux-spring)` = `cubic-bezier(0.34, 1.45, 0.64, 1)`,450–550ms;
  - 文字标签展开 300ms / 收起 150ms,配 0.12s/0.1s 延迟;徽标 pop 500ms(迷你栏另用 pop2 500ms);
  - 折叠钮箭头收起时 `rotate(180deg)` 550ms,悬停 `scale(1.12)` 500ms;菜单图标按压 `scale(0.85)` 450ms。
- **内容区配套**:面板内 `.page-enter` 用 `--ux-spring` 0.32s(opacity 0→1 + 6px 上浮 + `scale(.995)`),
  `.stagger` 子项用 `--ux-spring` 0.36s(4px 上浮),每档延迟仍为 18ms;业务层 KPI 每张 24ms。
- **组件微交互(Lucian 参考)**:标签滑块 0.5s `cubic-bezier(.3,1.25,.45,1)`;高亮/分页底板 0.45–0.55s 弹簧;勾号 0.32s、回弹 0.5s `cubic-bezier(.3,1.6,.5,1)`;单选点 0.55s `cubic-bezier(.3,1.9,.5,1)`;开关滑块 0.55s `cubic-bezier(.3,1.5,.5,1)`;数字列 1.3s `cubic-bezier(.25,1.12,.4,1)`、每位 70ms;对话框/日历端点弹入 0.4–0.55s 弹簧;骨架扫光 1.25s;不定进度段 1.6s 循环、确定进度 `scaleX` 0.5s `var(--ux-ease)`、上传圆环/勾号 0.3–0.45s 弹簧、上传失败重试钮 0.4s 弹簧。
- 按压反馈:业务按钮 `scale(0.985)`、分段/分页 `scale(0.94)`、菜单图标 `scale(0.85)`,不位移。
- 允许:淡入、轻微位移/缩放、`collapse-grid`、`icon-swap`、骨架屏扫光、加载旋转圈、路由顶部 2px 主色进度条。
- 禁止:旋转盖章、无限脉冲、彩色渐变进度、hover 位移、`transition-all`;**骨架扫光与加载旋转圈是仅有的无限动画**。
- `prefers-reduced-motion`:业务层压缩时长与迭代次数,保留焦点环与状态变化;
  外壳把宽度/底板/标签/折叠钮/图标过渡全部关掉,面板入场、stagger 与徽标 pop 动画设为 none,
  组件弹簧/逐位滚动/勾号/弹入直接落到终态,状态仍正确。

## 7. 暗色模式 —— 夜墨

| token | 值 |
| --- | --- |
| `--paper` | `#111317` |
| `--paper-raised` | `#191b20` |
| `--paper-panel` | `#15171b` |
| `--ink` | `#e7e9ee` |
| `--ink-soft` | `#9aa1ac` |
| `--line` | `#2a2e36` |
| `--hue-blue` | `oklch(0.62 0.10 259)` |

- 只覆盖原语;语义层公式写在 `:root`,引用原色自动翻转。
- 暗色下 `-fg` 往亮墨压、`-soft` 提高混色比例,8 个色相统一提亮一档;实心色块前景改用夜墨。
- 外壳作用域阴影同步加深:`.dark .u417, .dark .u417-main` 重写 `--ux-shadow: rgba(0,0,0,.45)` 与
  `--ux-shadow-strong: rgba(0,0,0,.72)`;表面、文字、描边、品牌渐变随语义 token 自动翻转,不另写暗色字面量。
- 切换主题时必须同步 `documentElement.style.colorScheme`,避免原生滚动条与表单控件配色错位。
- 首屏主题由 `web/index.html` 内联脚本按 localStorage / 系统偏好先置 class,防止闪烁。

## 8. 可访问性底线

- 所有交互元素必须有可见焦点:按钮/链接用 2px primary outline;文本输入与下拉触发器用 1px `primary/45` 边框。
- 外壳焦点:侧栏菜单项 `outline-offset: -2px`,其余 `.u417` 元素 `outline-offset: 3px`,折叠圆钮 `outline-offset: 2px`;收起态仅激活项/分组按钮可聚焦,折叠面板加 `inert` 挡住键盘。
- 侧栏支持 ArrowUp / ArrowDown 在可见项间移动焦点;侧栏与内容面板用 `aside` / `main` 语义地标。
- 首屏提供「跳到主要内容」,指向 `<main id="main-content" tabIndex={-1}>`。
- 表格排序、分页当前页、每页条数、弹窗展开态都要有对应 ARIA 状态。
- 正文对比度 ≥ 4.5:1;大字号 ≥ 3:1;不靠透明度压到不可读。
- 触摸目标不小于 24×24 CSS px;图标可以小,命中区不能小。
- 图片必须有 alt;非首屏图片懒加载;纯装饰图形 `aria-hidden`。
- 弹窗、抽屉、折叠菜单打开时,焦点不得跑出;关闭后回到触发元素。

## 9. 图像与语气

- 图像:结构化数据、产品截图、流程示意;装饰只到纸纹理级,不堆图。
- 文案:公文级克制,动词开头,不写「点击按钮」这类废话;不用感叹号堆情绪。
- 空态给下一步,不只说「没有数据」。
