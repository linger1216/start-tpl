# DataV 组件深层审查（本质分类与合并）

审查范围：`web/src/components/ui/` 下自制图表组件、`web/src/components/ui/datav/`（vendored DataV 上游产物），
以及大屏/成品示例里手写的内联图表（`demo/screen/screen-panels.tsx`、`demo/screen/showcase/*`）。

原则：先看「这个组件在画什么本质对象」，本质相同的合成一个组件 + 参数，而不是按上游组件名各写一份。

## 本质分类

| 本质 | 组件 / 实现 | 合并结论 |
|---|---|---|
| **格子**（值 → 颜色方格） | ActivityHeatmap（年度周历）、PanelHeatmap（月度面板）、HeatMapXL（行列矩阵） | 已合并为 `HeatGrid`，`layout: "calendar" \| "month" \| "matrix"`。共用色阶 `heatScale/heatFill`、tooltip、键盘网格导航、图例与分页头。 |
| **长度条**（分类 × 序列 → 条长） | CategoryBarChart、CapsuleChart（vendored）、Charts 柱状（单/分组/堆叠）、双峰时段高亮、街镇处置量排行（TOP1 强调）、大屏 3 个胶囊面板 | 已合并为 `BarChart`：`orientation`、`shape: "bar" \| "capsule"`、`series + stack`、`sort`、`showRank`、`highlight/highlightMax/mutedColor`、`showTrack`。`CategoryBarChart` 与 `CapsuleChart` 不再使用。 |
| **折线**（分类 → 连续趋势） | vendored `Charts` 折线（单线/面积/多线）、大屏 `TrendChart` 手写 SVG | 已合并为 `LineChart`：多序列、`smooth`、`area: "none" \| "first" \| "all"`、`highlight`。大屏趋势面板与成品示例都已切到该组件，`Charts` 不再使用。 |
| **点云**（X × Y → 点） | 成品示例内联 SVG 散点 | 已抽成 `ScatterChart`：6 种点形状（circle/ring/diamond/square/triangle/cross）、`sizeRange` 气泡、趋势线、垂线、均值象限、分组配色与标签。 |
| **分布形态** | Boxplot、Ridgeline | 保留两个：一个是五数概括箱体，一个是密度山脊，本质不同。Boxplot 箱体改细（默认 ≤ 槽位 26%，可传 `boxWidth`）。 |
| **流程转化** | FunnelChart | 保留（`orientation` 已覆盖纵横）。 |
| **进度/水位** | PercentPond、WaterLevelPond、ActiveRingChart（均 vendored） | 待合并候选：本质都是「比例 → 弧/液面」，可做一个 `Gauge`（`variant: "ring" \| "liquid" \| "arc"`）。 |
| **滚动列表** | ScrollBoard（表格）、ScrollRankingBoard（排行） | ScrollRankingBoard 与 BarChart 胶囊排行的差别只在「自动轮播行」；可作为 `BarChart` 的 `rowNum/autoScroll` 能力合并。ScrollBoard 是表格滚动，保留。 |
| **锥形柱** | ConicalColumnChart（vendored） | 待合并候选：`BarChart` 增加 `shape: "cone"`（含 `smooth` 顶部收窄）。 |
| **边框** | BorderBox1–13（vendored） | 待合并候选：统一为 `<BorderBox variant={1..13}>`，避免调用方按编号引 13 个导出。 |
| **装饰** | Decoration1–12（vendored） | 同上，`<Decoration variant={1..12}>`。 |
| **飞线** | FlylineChart / FlylineChartEnhanced（vendored） | 待合并候选：`<Flyline mode="single" \| "network">`。 |
| **数字翻牌** | DigitalFlop（vendored）+ 大屏 `FlopNumber` 包一层 | `FlopNumber` 已是薄封装且大屏多处复用，可提升为 `ui/flip-number.tsx`。 |
| **数值卡片** | 成品示例「指标概览」、`StatCards` | 属于业务版式，不是图表本质，保留。 |
| **Demo 图表套件** | `demo/charts/*`（Lieflat chart-kit 自绘 SVG：Ranking/Trend/Heat/Scatter/Waterfall/Composition） | 与大屏 DataV 图表两套并行；若后续只需一种风格，`Ranking/Trend/Heat/Scatter` 可逐步收敛到 `BarChart/LineChart/HeatGrid/ScatterChart`。 |

## 本次已落地的合并

- `ui/bar-chart.tsx` ← 原 `category-bar-chart.tsx` + vendored `CapsuleChart` + `Charts` 柱状 + 双峰高亮 + 街镇排行
- `ui/heat-grid.tsx` ← 原 `activity-heatmap.tsx` + `panel-heatmap.tsx` + `heat-map-xl.tsx`
- `ui/line-chart.tsx` ← vendored `Charts` 折线 + 大屏手写 `TrendChart`
- `ui/scatter-chart.tsx` ← 成品示例内联手写散点
- `ui/boxplot.tsx` 箱体改细，新增 `boxWidth`
- 共享纯函数：`chart-math.ts` 增补 `stackOffsets`、`linearRegression`、`linePath`、`clipText/fitText/estimateTextWidth`、`calendarHeatLayout/monthHeatLayout/matrixHeatLayout`（三种热力布局共用同一套格子模型）
- 大屏 `screen-panels.tsx`：`CapsuleChart` → `BarChart`，`TrendChart` → `LineChart`
- vendored `Charts` 与 `CapsuleChart` 已无业务调用，仅保留在 vendored 目录

## 复用约定

- 需要「分类 → 值」的条/柱/排行/胶囊，一律用 `BarChart`，不要再新写条形组件。
- 需要「值 → 方格」的日历/矩阵热力，一律用 `HeatGrid` 并选 `layout`。
- 需要折线（含面积、多线）用 `LineChart`；需要点云用 `ScatterChart`。
- 所有图表统一：受控/非受控 `active`、`tone="auto|light|dark"`、`formatValue`、`emptyLabel`、`ref`、`className`、键盘导航与 ARIA 标签；纯计算放 `chart-math.ts` 并配 node 单测。
