// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import { type CSSProperties, useMemo, useState } from "react";
import { type BarCategory, BarChart } from "#/components/ui/bar-chart";
import { Boxplot, type BoxplotGroup } from "#/components/ui/boxplot";
import type { HeatDatum } from "#/components/ui/chart-math";
import { FunnelChart, type FunnelStage } from "#/components/ui/funnel-chart";
import { HeatGrid } from "#/components/ui/heat-grid";
import { Ridgeline, type RidgelineSeries } from "#/components/ui/ridgeline";
import { ScatterChart, type ScatterPoint, type ScatterShape } from "#/components/ui/scatter-chart";
import { type ThemePalette, withAlpha } from "#/lib/theme-palette";
import { buildChartsData, HOURS, WEEKDAYS } from "../../charts/data";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup, ShowcaseScene } from "./card";
import { ConfigColorPicker, ConfigSelect, ConfigSlider, ConfigSwitch, ConfigText, ShowcaseConfigPanel } from "./config";
import "./chart-examples.css";

function gaussian(seed: number) {
	let state = seed;
	return () => {
		state = (state * 1103515245 + 12345) % 2147483648;
		const u = state / 2147483648;
		state = (state * 1103515245 + 12345) % 2147483648;
		const v = state / 2147483648;
		return Math.sqrt(-2 * Math.log(u || 1e-9)) * Math.cos(2 * Math.PI * v);
	};
}

function seeded(seed: number) {
	let state = seed;
	return () => {
		state = (state * 1103515245 + 12345) % 2147483648;
		return state / 2147483648;
	};
}

/* ------------------------------------------------------------------ Boxplot */

const STREETS = ["浦锦", "七宝", "莘庄", "梅陇", "浦江", "虹桥"];

function buildBoxplotGroups(mode: "duration" | "response", palette: ThemePalette, primary: string): BoxplotGroup[] {
	const means = mode === "duration" ? [6.2, 5.4, 7.8, 8.4, 9.6, 4.9] : [12.5, 10.8, 15.2, 17.4, 20.1, 9.4];
	const spread = mode === "duration" ? 1.5 : 3.2;
	const colors = [primary, palette.teal, palette.amber, palette.violet, palette.blue, palette.rose];
	return STREETS.map((label, index) => {
		const next = gaussian(index * 91 + (mode === "duration" ? 17 : 43));
		const values = Array.from({ length: 48 }, () => Math.max(0.4, means[index] + next() * spread));
		if (index === 1) values.push(means[index] + spread * 4.2);
		return { id: `${mode}-${label}`, label, values, color: colors[index % colors.length] };
	});
}

function BoxplotExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [mode, setMode] = useState<"duration" | "response">("duration");
	const [primary, setPrimary] = useState(palette.sky);
	const [whisker, setWhisker] = useState(1.5);
	const [boxWidth, setBoxWidth] = useState(10);
	const [showOutliers, setShowOutliers] = useState(true);
	const [locked, setLocked] = useState<string | null>(null);
	const groups = useMemo(() => buildBoxplotGroups(mode, palette, primary), [mode, palette, primary]);
	const unit = mode === "duration" ? "小时" : "天";
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					分布口径：{mode === "duration" ? "处置时长" : "响应时长"} · 已选：
					{locked ? locked.split("-").slice(1).join("-") : "未锁定"} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setMode((value) => (value === "duration" ? "response" : "duration"))}>
					切换分布
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="Boxplot 参数"
					description="调整须系数、箱体宽度、离群点与首组颜色"
					onReset={() => {
						setPrimary(palette.sky);
						setWhisker(1.5);
						setBoxWidth(10);
						setShowOutliers(true);
					}}
				>
					<ConfigColorPicker label="首组颜色" value={primary} onChange={setPrimary} />
					<ConfigSlider label="须系数" value={whisker} min={1} max={2.5} step={0.5} onChange={setWhisker} />
					<ConfigSlider label="箱体宽度" value={boxWidth} min={5} max={18} step={1} unit="px" onChange={setBoxWidth} />
					<ConfigSwitch label="显示离群点" checked={showOutliers} onChange={setShowOutliers} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title={`街镇${mode === "duration" ? "处置时长" : "响应时长"}分布 · 箱线图`}
				eyebrow="BOXPLOT"
				className="chart-scene"
			>
				<div className="chart-datav-scene">
					<Boxplot
						groups={groups}
						label={`6 个街镇${mode === "duration" ? "处置时长" : "响应时长"}箱线分布`}
						unit={unit}
						whisker={whisker}
						boxWidth={boxWidth}
						showOutliers={showOutliers}
						tone="dark"
						onActiveChange={(id) => setLocked(id)}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

/* ----------------------------------------------------------------- HeatGrid */

function buildActivityData(): HeatDatum[] {
	const next = seeded(20260101);
	const data: HeatDatum[] = [];
	const start = Date.UTC(2024, 0, 1);
	const end = Date.UTC(2026, 11, 31);
	for (let time = start; time <= end; time += 86_400_000) {
		const date = new Date(time).toISOString().slice(0, 10);
		const weekday = new Date(time).getUTCDay();
		const roll = next();
		const weekendFactor = weekday === 0 || weekday === 6 ? 0.45 : 1;
		const value = roll < 0.18 ? 0 : Math.round((6 + roll * 34) * weekendFactor);
		data.push({ date, value });
	}
	for (const tail of ["2026-12-27", "2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31"]) {
		const entry = data.find((item) => item.date === tail);
		if (entry) entry.value = Math.max(8, entry.value);
	}
	return data;
}

function ActivityCalendarExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.teal);
	const [levels, setLevels] = useState(4);
	const [weekStart, setWeekStart] = useState("1");
	const [year, setYear] = useState(2026);
	const data = useMemo(() => buildActivityData(), []);
	const years = [2024, 2025, 2026];
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前年份：{year} · 3 年活动日历 · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton
					onClick={() => {
						const index = years.indexOf(year);
						setYear(years[(index + 1) % years.length]);
					}}
				>
					切换年份
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="HeatGrid 日历参数"
					description="调整强调色、分档数与周起始"
					onReset={() => {
						setAccent(palette.teal);
						setLevels(4);
						setWeekStart("1");
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSlider label="热力档数" value={levels} min={3} max={6} step={1} onChange={setLevels} />
					<ConfigSelect
						label="周起始"
						value={weekStart}
						options={[
							{ label: "周一", value: "1" },
							{ label: "周日", value: "0" },
						]}
						onChange={setWeekStart}
					/>
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="三年事件上报活跃日历" eyebrow="HEAT GRID · CALENDAR" className="chart-scene">
				<div className="chart-datav-scene">
					<HeatGrid
						layout="calendar"
						data={data}
						label="2024 至 2026 年每日事件上报活跃热力图"
						years={years}
						year={year}
						onYearChange={setYear}
						levels={levels}
						weekStart={weekStart === "0" ? 0 : 1}
						accent={accent}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function buildPanelData(months: string[]): HeatDatum[] {
	const next = seeded(778899);
	const data: HeatDatum[] = [];
	for (const month of months) {
		const [year, mon] = month.split("-").map(Number);
		const days = new Date(Date.UTC(year, mon, 0)).getUTCDate();
		for (let day = 1; day <= days; day += 1) {
			const date = `${month}-${String(day).padStart(2, "0")}`;
			const weekday = new Date(Date.UTC(year, mon - 1, day)).getUTCDay();
			const roll = next();
			const value = Math.round((weekday === 0 || weekday === 6 ? 4 : 12) + roll * 28);
			data.push({ date, value });
		}
	}
	return data;
}

const PANEL_MONTHS = ["2026-01", "2026-02", "2026-03"];

function MonthPanelExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const months = PANEL_MONTHS;
	const [month, setMonth] = useState(months[0]);
	const [accent, setAccent] = useState(palette.sky);
	const [levels, setLevels] = useState(4);
	const [showValues, setShowValues] = useState(true);
	const [showDayNumbers, setShowDayNumbers] = useState(true);
	const data = useMemo(() => buildPanelData(PANEL_MONTHS), []);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前月份：{month} · 3 个月面板日历 · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton
					onClick={() => {
						const index = months.indexOf(month);
						setMonth(months[(index + 1) % months.length]);
					}}
				>
					切换月份
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="HeatGrid 月度参数"
					description="调整强调色、热力档数、值显示与日期号"
					onReset={() => {
						setAccent(palette.sky);
						setLevels(4);
						setShowValues(true);
						setShowDayNumbers(true);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSlider label="热力档数" value={levels} min={3} max={6} step={1} onChange={setLevels} />
					<ConfigSwitch label="显示数值" checked={showValues} onChange={setShowValues} />
					<ConfigSwitch label="显示日期号" checked={showDayNumbers} onChange={setShowDayNumbers} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="月度上报分布 · 面板日历热力图" eyebrow="HEAT GRID · MONTH" className="chart-scene">
				<div className="chart-datav-scene">
					<HeatGrid
						layout="month"
						data={data}
						label="2026 年 1 至 3 月每日事件上报热力面板"
						month={month}
						months={months}
						onMonthChange={setMonth}
						levels={levels}
						showValues={showValues}
						showDayNumbers={showDayNumbers}
						accent={accent}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const HEATMAP_ROWS = [
	"浦锦街道",
	"七宝镇",
	"莘庄镇",
	"梅陇镇",
	"浦江镇",
	"虹桥镇",
	"华漕镇",
	"江川路街道",
	"古美路街道",
	"新虹街道",
	"颛桥镇",
	"吴泾镇",
];

function buildHeatMatrix(): Array<Array<number | null>> {
	const next = seeded(99123);
	return HEATMAP_ROWS.map((_, row) =>
		Array.from({ length: 16 }, (_, col) => {
			const roll = next();
			if (roll < 0.04) return null;
			return Math.round(8 + roll * 86 + ((row + col) % 5) * 4);
		}),
	);
}

function MatrixHeatExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.violet);
	const [levels, setLevels] = useState(5);
	const [showValues, setShowValues] = useState(false);
	const [locked, setLocked] = useState<string | null>(null);
	const columns = useMemo(() => Array.from({ length: 16 }, (_, index) => String(index + 1).padStart(2, "0")), []);
	const values = useMemo(() => buildHeatMatrix(), []);
	const [lockedRow, lockedCol] = locked ? locked.split(":") : ["", ""];
	const lockedText = locked
		? `${HEATMAP_ROWS[Number(lockedRow)] ?? ""} · ${columns[Number(lockedCol)] ?? ""}`
		: "未锁定";
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					矩阵 12 × 16 · 已选：{lockedText} · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setLocked(null)}>清除锁定</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="HeatGrid 矩阵参数"
					description="调整强调色、热力档数与格内数值"
					onReset={() => {
						setAccent(palette.violet);
						setLevels(5);
						setShowValues(false);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSlider label="热力档数" value={levels} min={3} max={6} step={1} onChange={setLevels} />
					<ConfigSwitch label="显示格内数值" checked={showValues} onChange={setShowValues} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇 × 时段事件热力矩阵" eyebrow="HEAT GRID · MATRIX" className="chart-scene">
				<div className="chart-datav-scene">
					<HeatGrid
						layout="matrix"
						rows={HEATMAP_ROWS}
						columns={columns}
						values={values}
						label="12 个街镇 × 16 个时段事件热力矩阵"
						levels={levels}
						showValues={showValues}
						accent={accent}
						tone="dark"
						active={locked}
						onActiveChange={setLocked}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

/* ------------------------------------------------------------------- Bar */

const CHANNELS: BarCategory[] = [
	{ id: "direct", label: "直营网店", value: 68 },
	{ id: "dealer", label: "经销门店", value: 52 },
	{ id: "group", label: "社区团购", value: 41 },
	{ id: "gov", label: "政企渠道", value: 39 },
	{ id: "live", label: "电商直播", value: 34 },
	{ id: "partner", label: "合作网点", value: 27 },
];

const STREET_SHORT = ["浦锦", "七宝", "莘庄", "梅陇", "浦江", "虹桥"];

function BarBasicExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [orientation, setOrientation] = useState<"vertical" | "horizontal">("vertical");
	const [sort, setSort] = useState<"none" | "asc" | "desc">("none");
	const [showValues, setShowValues] = useState(true);
	const [highlightMax, setHighlightMax] = useState(true);
	const [primary, setPrimary] = useState(palette.emerald);
	const [locked, setLocked] = useState<string | null>(null);
	const sortLabel = sort === "none" ? "原序" : sort === "desc" ? "降序" : "升序";
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					方向：{orientation === "vertical" ? "纵向" : "横向"} · 排序：{sortLabel} · 已选：
					{locked ?? "未锁定"} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setOrientation((value) => (value === "vertical" ? "horizontal" : "vertical"))}>
					切换方向
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="BarChart 单序列参数"
					description="调整方向、排序、数值显示与强调色"
					onReset={() => {
						setOrientation("vertical");
						setSort("none");
						setShowValues(true);
						setHighlightMax(true);
						setPrimary(palette.emerald);
					}}
				>
					<ConfigColorPicker label="柱体颜色" value={primary} onChange={setPrimary} />
					<ConfigSelect
						label="排序方式"
						value={sort}
						options={[
							{ label: "原序", value: "none" },
							{ label: "降序", value: "desc" },
							{ label: "升序", value: "asc" },
						]}
						onChange={(value) => setSort(value === "asc" ? "asc" : value === "desc" ? "desc" : "none")}
					/>
					<ConfigSwitch label="显示数值" checked={showValues} onChange={setShowValues} />
					<ConfigSwitch label="高亮最大值" checked={highlightMax} onChange={setHighlightMax} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="渠道销量分布 · 分类柱状图" eyebrow="BAR CHART" className="chart-scene">
				<div className="chart-datav-scene">
					<BarChart
						categories={CHANNELS}
						label="六个渠道本期销量分类柱状图"
						orientation={orientation}
						sort={sort}
						showValues={showValues}
						highlightMax={highlightMax}
						accent={primary}
						tone="dark"
						onActiveChange={(id) => {
							const found = CHANNELS.find((item) => item.id === id);
							setLocked(found ? found.label : null);
						}}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function BarGroupedExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [period, setPeriod] = useState(0);
	const [primary, setPrimary] = useState(palette.sky);
	const [barRatio, setBarRatio] = useState(0.62);
	const [showValues, setShowValues] = useState(true);
	const [locked, setLocked] = useState<string | null>(null);
	const data = useMemo(() => {
		const adjust = (values: number[]) => values.map((value, index) => value + ((tick + index) % 4) * 4);
		const current = adjust(period === 0 ? [860, 720, 680, 610, 540, 480] : [910, 760, 700, 650, 580, 510]);
		const previous = adjust([790, 680, 630, 590, 500, 450]);
		return {
			categories: STREET_SHORT.map((label, index) => ({ id: label, label, value: current[index] })),
			series: [{ name: "上期", values: previous, color: palette.teal }],
		};
	}, [period, tick, palette]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					周期：{period === 0 ? "本期" : "上期"} · 分组对比 · 已选：{locked ?? "未锁定"} · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setPeriod((value) => (value === 0 ? 1 : 0))}>切换周期</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="BarChart 分组参数"
					description="调整主色、柱体占槽比例与数值显示"
					onReset={() => {
						setPrimary(palette.sky);
						setBarRatio(0.62);
						setShowValues(true);
					}}
				>
					<ConfigColorPicker label="主色" value={primary} onChange={setPrimary} />
					<ConfigSlider label="柱体占槽" value={barRatio} min={0.4} max={0.9} step={0.06} onChange={setBarRatio} />
					<ConfigSwitch label="显示数值" checked={showValues} onChange={setShowValues} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇处置量 · 本期与上期分组对比" eyebrow="BAR CHART · GROUPED" className="chart-scene">
				<div className="chart-datav-scene">
					<BarChart
						categories={data.categories}
						series={data.series}
						seriesName="本期"
						label="六个街镇本期与上期事件处置量分组柱状图"
						colors={[primary]}
						barRatio={barRatio}
						showValues={showValues}
						showLegend
						unit="件"
						tone="dark"
						onActiveChange={setLocked}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function BarStackedExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [primary, setPrimary] = useState(palette.amber);
	const [showValues, setShowValues] = useState(true);
	const [locked, setLocked] = useState<string | null>(null);
	const data = useMemo(() => {
		const adjust = (values: number[]) => values.map((value, index) => value + ((tick + index) % 4) * 4);
		const env = adjust([300, 260, 250, 230, 210, 190]);
		const order = adjust([260, 220, 210, 190, 170, 160]);
		const facility = adjust([200, 180, 160, 150, 130, 120]);
		return {
			categories: STREET_SHORT.map((label, index) => ({ id: label, label, value: env[index] })),
			series: [
				{ name: "市容秩序", values: order, color: palette.sky },
				{ name: "设施养护", values: facility, color: palette.violet },
			],
		};
	}, [tick, palette]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					堆叠构成 · 已选：{locked ?? "未锁定"} · 6 组街镇 · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setShowValues((value) => !value)}>切换数值</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="BarChart 堆叠参数"
					description="调整首序列颜色与数值显示"
					onReset={() => {
						setPrimary(palette.amber);
						setShowValues(true);
					}}
				>
					<ConfigColorPicker label="首序列颜色" value={primary} onChange={setPrimary} />
					<ConfigSwitch label="显示合计数值" checked={showValues} onChange={setShowValues} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="事件类型构成 · 堆叠柱" eyebrow="BAR CHART · STACKED" className="chart-scene">
				<div className="chart-datav-scene">
					<BarChart
						categories={data.categories}
						series={data.series}
						seriesName="环境卫生"
						stack
						label="六个街镇事件类型构成堆叠柱状图"
						colors={[primary]}
						showValues={showValues}
						showLegend
						unit="件"
						tone="dark"
						onActiveChange={setLocked}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const PEAK_HOURS = [
	{ label: "08:00", value: 96 },
	{ label: "10:00", value: 148 },
	{ label: "11:00", value: 192 },
	{ label: "13:00", value: 126 },
	{ label: "15:00", value: 142 },
	{ label: "16:00", value: 188 },
	{ label: "18:00", value: 108 },
];
const PEAK_IDS = ["11:00", "16:00"];

function BarPeakExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [round, setRound] = useState(0);
	const [accent, setAccent] = useState(palette.amber);
	const [barRatio, setBarRatio] = useState(0.46);
	const categories = useMemo(
		() =>
			PEAK_HOURS.map((hour, index) => ({
				id: hour.label,
				label: hour.label,
				value: hour.value + ((round + tick + index) % 3) * 2,
			})),
		[round, tick],
	);
	const peakValues = categories.filter((item) => PEAK_IDS.includes(item.label)).map((item) => item.value);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					11:00 高峰 {peakValues[0] ?? 0} 件 · 16:00 高峰 {peakValues[1] ?? 0} 件 · 刷新 {round} 次
				</>
			}
			actions={<ShowcaseButton onClick={() => setRound((value) => value + 1)}>刷新数据</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="BarChart 高亮参数"
					description="同一柱状图组件，用 highlight + mutedColor 强调双峰"
					onReset={() => {
						setAccent(palette.amber);
						setBarRatio(0.46);
					}}
				>
					<ConfigColorPicker label="高峰强调色" value={accent} onChange={setAccent} />
					<ConfigSlider label="柱体占槽" value={barRatio} min={0.3} max={0.7} step={0.04} onChange={setBarRatio} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title="工作日上午 11 点与下午 4 点是事件高峰"
				eyebrow="BAR CHART · DOUBLE PEAK"
				className="chart-scene"
			>
				<div className="chart-peak-scene" style={{ "--chart-accent": accent } as CSSProperties}>
					<div className="chart-peak-summary">
						<span>
							<i />
							11:00 高峰 <b>{peakValues[0] ?? 0}</b>
						</span>
						<span>
							<i />
							16:00 高峰 <b>{peakValues[1] ?? 0}</b>
						</span>
						<em>工作日 · 双峰分布</em>
					</div>
					<div className="chart-peak-chart">
						<BarChart
							categories={categories}
							label="工作日各时段事件量柱状图，11 点与 16 点为高峰"
							accent={accent}
							mutedColor={withAlpha(palette.sky, 0.36)}
							highlight={PEAK_IDS}
							barRatio={barRatio}
							showLegend={false}
							unit="件"
							tone="dark"
						/>
					</div>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const CAPSULE_SETS: Array<Array<{ id: string; label: string; value: number }>> = [
	[
		{ id: "pujin", label: "浦锦", value: 86 },
		{ id: "qibao", label: "七宝", value: 72 },
		{ id: "xinzhuang", label: "莘庄", value: 64 },
		{ id: "meilong", label: "梅陇", value: 58 },
	],
	[
		{ id: "chengguan", label: "城管", value: 94 },
		{ id: "huanwei", label: "环卫", value: 78 },
		{ id: "fangguan", label: "房管", value: 66 },
		{ id: "shuiwu", label: "水务", value: 52 },
	],
];

function CapsuleRankExample({ palette }: { palette: ThemePalette }) {
	const [setIndex, setSetIndex] = useState(0);
	const [showValue, setShowValue] = useState(true);
	const [showRank, setShowRank] = useState(true);
	const [unit, setUnit] = useState("件");
	const [primaryColor, setPrimaryColor] = useState(palette.sky);
	const categories = CAPSULE_SETS[setIndex] ?? CAPSULE_SETS[0] ?? [];
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前口径：{setIndex === 0 ? "街镇" : "部门"} · 数值{showValue ? "显示" : "隐藏"} · 名次
					{showRank ? "显示" : "隐藏"}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setSetIndex((value) => (value + 1) % CAPSULE_SETS.length)}>
					切换数据
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="BarChart 胶囊排行参数"
					description="横向胶囊条 + 排序 + 名次，替代独立的胶囊图组件"
					onReset={() => {
						setPrimaryColor(palette.sky);
						setUnit("件");
						setShowValue(true);
						setShowRank(true);
					}}
				>
					<ConfigColorPicker label="主色" value={primaryColor} onChange={setPrimaryColor} />
					<ConfigText label="单位文字" value={unit} onChange={setUnit} placeholder="件" />
					<ConfigSwitch label="显示数值" checked={showValue} onChange={setShowValue} />
					<ConfigSwitch label="显示名次" checked={showRank} onChange={setShowRank} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇事件处置排行" eyebrow="BAR CHART · CAPSULE RANKING" className="chart-scene">
				<div className="chart-datav-scene">
					<BarChart
						categories={categories}
						label={`${setIndex === 0 ? "街镇" : "部门"}事件处置排行`}
						orientation="horizontal"
						shape="capsule"
						sort="desc"
						showRank={showRank}
						showValues={showValue}
						showLegend={false}
						highlightMax
						accent={primaryColor}
						unit={unit}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const STREET_EVENTS = [
	{ code: "pujin", name: "浦锦街道", short: "浦锦", value: 1268 },
	{ code: "qibao", name: "七宝镇", short: "七宝", value: 1094 },
	{ code: "xinzhuang", name: "莘庄镇", short: "莘庄", value: 986 },
	{ code: "meilong", name: "梅陇镇", short: "梅陇", value: 921 },
	{ code: "pujiang", name: "浦江镇", short: "浦江", value: 864 },
	{ code: "hongqiao", name: "虹桥镇", short: "虹桥", value: 742 },
];

function StreetRankTopExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [round, setRound] = useState(0);
	const [accent, setAccent] = useState(palette.amber);
	const [showValue, setShowValue] = useState(true);
	const rows = useMemo(
		() =>
			STREET_EVENTS.map((street, index) => ({
				...street,
				value: street.value + ((round + tick + index) % 4) * 4,
			})),
		[round, tick],
	);
	const top = rows[0];
	const total = rows.reduce((sum, item) => sum + item.value, 0);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前榜首：{top.name} {top.value.toLocaleString("zh-CN")} 件 · 刷新 {round} 次
				</>
			}
			actions={<ShowcaseButton onClick={() => setRound((value) => value + 1)}>刷新数据</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="街镇排名参数"
					description="同一 BarChart 胶囊排行 + 榜首强调，名次与数值可调"
					onReset={() => {
						setAccent(palette.amber);
						setShowValue(true);
					}}
				>
					<ConfigColorPicker label="榜首强调色" value={accent} onChange={setAccent} />
					<ConfigSwitch label="显示数值" checked={showValue} onChange={setShowValue} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="浦锦街道事件量在各街镇中排第一" eyebrow="BAR CHART · TOP 1" className="chart-scene">
				<div className="chart-rank-scene" style={{ "--chart-accent": accent } as CSSProperties}>
					<div className="chart-rank-hero">
						<span className="chart-rank-badge">TOP 1</span>
						<div className="chart-rank-main">
							<strong>{top.name}</strong>
							<span>
								事件量 {top.value.toLocaleString("zh-CN")} 件 · 占街镇总量 {((top.value / total) * 100).toFixed(1)}%
							</span>
						</div>
						<em>+4.8%</em>
					</div>
					<div className="chart-rank-chart">
						<BarChart
							categories={rows.map((item) => ({ id: item.code, label: item.short, value: item.value }))}
							label="六个街镇事件量排行，浦锦街道居首"
							orientation="horizontal"
							shape="capsule"
							sort="desc"
							showRank
							showValues={showValue}
							showLegend={false}
							highlight={[top.code]}
							accent={accent}
							unit="件"
							tone="dark"
						/>
					</div>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

/* ----------------------------------------------------------------- Scatter */

const SCATTER_POINTS = [
	{ code: "pujin", name: "浦锦街道", rate: 96.4, satisfaction: 97.1, total: 1268 },
	{ code: "qibao", name: "七宝镇", rate: 94.8, satisfaction: 95.6, total: 1094 },
	{ code: "xinzhuang", name: "莘庄镇", rate: 93.6, satisfaction: 94.2, total: 986 },
	{ code: "meilong", name: "梅陇镇", rate: 92.4, satisfaction: 92.8, total: 921 },
	{ code: "pujiang", name: "浦江镇", rate: 91.2, satisfaction: 90.6, total: 864 },
	{ code: "hongqiao", name: "虹桥镇", rate: 95.6, satisfaction: 96.1, total: 742 },
];

function ScatterTrendExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.sky);
	const [showTrend, setShowTrend] = useState(true);
	const [showStems, setShowStems] = useState(true);
	const [selectedCode, setSelectedCode] = useState("pujin");
	const points: ScatterPoint[] = useMemo(
		() =>
			SCATTER_POINTS.map((point, index) => ({
				id: point.code,
				label: point.name,
				x: point.rate + ((tick + index) % 3) * 0.05,
				y: point.satisfaction + ((tick + index + 1) % 3) * 0.04,
				size: point.total,
			})),
		[tick],
	);
	const selected = points.find((point) => point.id === selectedCode) ?? points[0];
	function selectByOffset(offset: number) {
		const currentIndex = points.findIndex((point) => point.id === selectedCode);
		const nextIndex = (Math.max(0, currentIndex) + offset + points.length) % points.length;
		const next = points[nextIndex];
		if (next) setSelectedCode(next.id);
	}
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					已选：{selected.label} · 办结率 {selected.x.toFixed(1)}% · 满意度 {selected.y.toFixed(1)}%
				</>
			}
			actions={<ShowcaseButton onClick={() => selectByOffset(1)}>切换街镇</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="ScatterChart 趋势参数"
					description="气泡大小按事件量，叠加趋势线与垂线"
					onReset={() => {
						setAccent(palette.sky);
						setShowTrend(true);
						setShowStems(true);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSwitch label="显示趋势线" checked={showTrend} onChange={setShowTrend} />
					<ConfigSwitch label="显示垂线" checked={showStems} onChange={setShowStems} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="办结率越高，群众满意度整体也越高" eyebrow="SCATTER · TREND" className="chart-scene">
				<div className="chart-scatter-scene" style={{ "--chart-accent": accent } as CSSProperties}>
					<div className="chart-scatter-chart">
						<ScatterChart
							points={points}
							label="街镇按期办结率与群众满意度散点图"
							xName="办结率 %"
							yName="满意度 %"
							domainX={[90, 98]}
							shape="circle"
							sizeName="事件量"
							sizeRange={[3.2, 7]}
							formatX={(value) => `${value.toFixed(1)}`}
							formatY={(value) => `${value.toFixed(1)}`}
							formatSize={(value) => `${value.toLocaleString("zh-CN")} 件`}
							showTrend={showTrend}
							showStems={showStems}
							accent={accent}
							tone="dark"
							active={selectedCode}
							onActiveChange={(id) => {
								if (id) setSelectedCode(id);
							}}
						/>
					</div>
					<div className="chart-scatter-detail">
						<span>
							<i />
							{selected.label}
						</span>
						<span>
							办结率 <b>{selected.x.toFixed(1)}%</b>
						</span>
						<span>
							满意度 <b>{selected.y.toFixed(1)}%</b>
						</span>
						<span>
							事件量 <b>{(selected.size ?? 0).toLocaleString("zh-CN")} 件</b>
						</span>
					</div>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const BUBBLE_POINTS: ScatterPoint[] = [
	{ id: "c01", label: "锦北", x: 1268, y: 97.2, size: 86 },
	{ id: "c02", label: "锦中", x: 1134, y: 95.8, size: 74 },
	{ id: "c03", label: "锦南", x: 1042, y: 96.4, size: 68 },
	{ id: "c04", label: "浦江北", x: 986, y: 93.1, size: 61 },
	{ id: "c05", label: "浦江南", x: 892, y: 92.4, size: 55 },
	{ id: "c06", label: "七宝西", x: 764, y: 91.6, size: 47 },
	{ id: "c07", label: "莘庄东", x: 682, y: 90.2, size: 39 },
	{ id: "c08", label: "虹桥南", x: 548, y: 89.4, size: 31 },
];

function ScatterBubbleExample({ palette }: { palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.violet);
	const [shape, setShape] = useState<ScatterShape>("ring");
	const [showLabels, setShowLabels] = useState(true);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					气泡样式：{shape} · 标签{showLabels ? "显示" : "隐藏"}
				</>
			}
			actions={<ShowcaseButton onClick={() => setShowLabels((value) => !value)}>切换标签</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="ScatterChart 气泡参数"
					description="选择点形状与标签显示"
					onReset={() => {
						setAccent(palette.violet);
						setShape("ring");
						setShowLabels(true);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSelect
						label="点样式"
						value={shape}
						options={[
							{ label: "圆点", value: "circle" },
							{ label: "圆环", value: "ring" },
							{ label: "菱形", value: "diamond" },
							{ label: "方块", value: "square" },
							{ label: "三角", value: "triangle" },
							{ label: "十字", value: "cross" },
						]}
						onChange={(value) => setShape(value as ScatterShape)}
					/>
					<ConfigSwitch label="显示标签" checked={showLabels} onChange={setShowLabels} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="社区工单量 × 满意率 · 气泡散点" eyebrow="SCATTER · BUBBLE" className="chart-scene">
				<div className="chart-datav-scene">
					<ScatterChart
						points={BUBBLE_POINTS}
						label="八个社区工单量与满意率气泡散点图"
						xName="工单量"
						yName="满意率 %"
						shape={shape}
						sizeName="办结量"
						sizeRange={[4, 9.5]}
						formatX={(value) => value.toLocaleString("zh-CN")}
						formatY={(value) => `${value.toFixed(1)}`}
						showLabels={showLabels}
						accent={accent}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const GROUPED_POINTS: ScatterPoint[] = [
	{ id: "u1", label: "锦北", x: 5.8, y: 96.2, size: 1268, group: "城区" },
	{ id: "u2", label: "锦中", x: 6.4, y: 94.8, size: 1134, group: "城区" },
	{ id: "u3", label: "锦南", x: 7.1, y: 95.6, size: 1042, group: "城区" },
	{ id: "u4", label: "古美", x: 7.6, y: 93.4, size: 918, group: "城区" },
	{ id: "u5", label: "新虹", x: 8.2, y: 92.1, size: 842, group: "城区" },
	{ id: "s1", label: "浦江北", x: 9.4, y: 88.6, size: 986, group: "郊区" },
	{ id: "s2", label: "浦江南", x: 10.8, y: 86.4, size: 892, group: "郊区" },
	{ id: "s3", label: "七宝西", x: 11.6, y: 85.2, size: 764, group: "郊区" },
	{ id: "s4", label: "莘庄东", x: 12.4, y: 83.8, size: 682, group: "郊区" },
	{ id: "s5", label: "虹桥南", x: 13.2, y: 82.4, size: 548, group: "郊区" },
];

const GROUP_SHAPES: Record<string, ScatterShape> = { 城区: "diamond", 郊区: "square" };

function ScatterGroupExample({ palette }: { palette: ThemePalette }) {
	const [showQuadrant, setShowQuadrant] = useState(true);
	const [showTrend, setShowTrend] = useState(false);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					分组形状：菱形 / 方块 · 象限{showQuadrant ? "显示" : "隐藏"}
				</>
			}
			actions={<ShowcaseButton onClick={() => setShowQuadrant((value) => !value)}>切换象限</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="ScatterChart 分组参数"
					description="按分组着色与切换点形状，叠加均值象限线"
					onReset={() => {
						setShowQuadrant(true);
						setShowTrend(false);
					}}
				>
					<ConfigSwitch label="显示均值象限" checked={showQuadrant} onChange={setShowQuadrant} />
					<ConfigSwitch label="显示趋势线" checked={showTrend} onChange={setShowTrend} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="处置时长 × 办结率 · 城区与郊区分组" eyebrow="SCATTER · GROUPED" className="chart-scene">
				<div className="chart-datav-scene">
					<ScatterChart
						points={GROUPED_POINTS}
						label="城区与郊区处置时长与办结率分组散点图"
						xName="处置时长 h"
						yName="办结率 %"
						shape={(point) => GROUP_SHAPES[point.group ?? ""] ?? "circle"}
						sizeName="事件量"
						sizeRange={[3.4, 7.4]}
						colors={[palette.sky, palette.amber]}
						formatX={(value) => `${value.toFixed(1)}`}
						formatY={(value) => `${value.toFixed(1)}`}
						showQuadrant={showQuadrant}
						showTrend={showTrend}
						showLegend
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const SCATTER_EFFECT_HEAT = buildChartsData("30d", null).heat;
const SCATTER_EFFECT_POINTS: ScatterPoint[] = SCATTER_EFFECT_HEAT.flatMap((row, dayIndex) =>
	row.map((value, hourIndex) => ({
		id: `effect-${dayIndex}-${hourIndex}`,
		label: `${WEEKDAYS[dayIndex]} ${HOURS[hourIndex]}`,
		x: hourIndex,
		y: dayIndex,
		size: value,
	})),
)
	.sort((a, b) => (b.size ?? 0) - (a.size ?? 0))
	.slice(0, 14);

function ScatterEffectExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.sky);
	const [showLabels, setShowLabels] = useState(false);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					高频事件点位 · 涟漪散点 · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setShowLabels((value) => !value)}>切换标签</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="ScatterChart 涟漪参数"
					description="同一 ScatterChart 组件切到 ECharts 涟漪模式，调整强调色与标签"
					onReset={() => {
						setAccent(palette.sky);
						setShowLabels(false);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSwitch label="显示标签" checked={showLabels} onChange={setShowLabels} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="高频事件点位" eyebrow="SCATTER · EFFECT / ECHARTS" className="chart-scene">
				<div className="chart-datav-scene">
					<ScatterChart
						effect
						points={SCATTER_EFFECT_POINTS}
						label="高频事件时段涟漪散点图"
						xName="时段"
						yName="星期"
						domainX={[0, HOURS.length - 1]}
						domainY={[0, WEEKDAYS.length - 1]}
						xInterval={2}
						yInterval={1}
						formatX={(value) => HOURS[Math.round(value)] ?? ""}
						formatY={(value) => WEEKDAYS[Math.round(value)] ?? ""}
						sizeName="事件量"
						showLabels={showLabels}
						accent={accent}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

/* ------------------------------------------------------------------ Funnel */

const FUNNEL_STAGES: FunnelStage[] = [
	{ id: "report", label: "事件上报", value: 1280 },
	{ id: "assign", label: "受理分派", value: 1040 },
	{ id: "handle", label: "现场处置", value: 760 },
	{ id: "review", label: "复核办结", value: 520 },
	{ id: "archive", label: "归档回访", value: 410 },
];

function FunnelExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [orientation, setOrientation] = useState<"vertical" | "horizontal">("vertical");
	const [showConversion, setShowConversion] = useState(true);
	const [showPercent, setShowPercent] = useState(true);
	const [primary, setPrimary] = useState(palette.sky);
	const colors = [primary, palette.teal, palette.amber, palette.violet, palette.blue];
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					方向：{orientation === "vertical" ? "纵向" : "横向"} · 5 环节 · 转化显示：{showConversion ? "开" : "关"} · T+
					{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setOrientation((value) => (value === "vertical" ? "horizontal" : "vertical"))}>
					切换方向
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="FunnelChart 参数"
					description="调整方向、转化信息与主色"
					onReset={() => {
						setOrientation("vertical");
						setShowConversion(true);
						setShowPercent(true);
						setPrimary(palette.sky);
					}}
				>
					<ConfigColorPicker label="首环节颜色" value={primary} onChange={setPrimary} />
					<ConfigSelect
						label="漏斗方向"
						value={orientation}
						options={[
							{ label: "纵向", value: "vertical" },
							{ label: "横向", value: "horizontal" },
						]}
						onChange={(value) => setOrientation(value === "horizontal" ? "horizontal" : "vertical")}
					/>
					<ConfigSwitch label="显示环节转化" checked={showConversion} onChange={setShowConversion} />
					<ConfigSwitch label="显示占首环节比例" checked={showPercent} onChange={setShowPercent} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="事件流转漏斗 · 五环节转化" eyebrow="FUNNEL" className="chart-scene">
				<div className="chart-datav-scene">
					<FunnelChart
						stages={FUNNEL_STAGES}
						label="事件流转五环节转化漏斗"
						orientation={orientation}
						showConversion={showConversion}
						showPercent={showPercent}
						colors={colors}
						tone="dark"
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

/* --------------------------------------------------------------- Ridgeline */

const RIDGE_LABELS = ["浦锦", "七宝", "莘庄", "梅陇", "浦江", "虹桥", "华漕", "江川"];

function buildRidgeSeries(mode: "duration" | "response"): RidgelineSeries[] {
	const means = mode === "duration" ? [6.4, 5.2, 7.1, 8.6, 9.8, 4.8, 10.4, 7.8] : [13, 11, 15, 18, 21, 10, 23, 16];
	const spread = mode === "duration" ? 1.6 : 3.4;
	return RIDGE_LABELS.map((label, index) => {
		const next = gaussian(index * 89 + (mode === "duration" ? 11 : 31));
		const values = Array.from({ length: 56 }, () => Math.max(0.2, means[index] + next() * spread));
		return { id: `${mode}-${label}`, label, values };
	});
}

function RidgelineExample({ palette }: { palette: ThemePalette }) {
	const [mode, setMode] = useState<"duration" | "response">("duration");
	const [tint, setTint] = useState(true);
	const [overlap, setOverlap] = useState(2.2);
	const series = useMemo(() => buildRidgeSeries(mode), [mode]);
	const unit = mode === "duration" ? "h" : "分钟";
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前分布：{mode === "duration" ? "处置时长" : "响应时长"} · 8 个街镇
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setMode((value) => (value === "duration" ? "response" : "duration"))}>
					切换分布
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="Ridgeline 参数"
					description="复用暗色 Ridgeline 组件，调整重叠度与着色"
					onReset={() => {
						setTint(true);
						setOverlap(2.2);
					}}
				>
					<ConfigSlider label="山脊重叠度" value={overlap} min={1.6} max={2.6} step={0.2} onChange={setOverlap} />
					<ConfigSwitch label="按中位数着色" checked={tint} onChange={setTint} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="Ridgeline 分布图 · 暗色组件" eyebrow="DARK RIDGELINE" className="chart-scene">
				<div className="chart-ridgeline-scene" style={{ "--chart-accent": palette.sky } as CSSProperties}>
					<Ridgeline
						series={series}
						label={`8 个街镇${mode === "duration" ? "处置时长" : "响应时长"}分布`}
						unit={unit}
						tone="dark"
						rowHeight={20}
						overlap={overlap}
						tint={tint}
					/>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

export function DatavChartExampleGroups({ tick, palette }: { tick: number; palette: ThemePalette }): ShowcaseGroup[] {
	return [
		{
			key: "bar-chart",
			component: "BarChart",
			note: "柱/条/胶囊排行合一 · 单序列、分组、堆叠、双峰高亮、名次与 TOP1 强调 6 个场景",
			cards: [
				<BarBasicExample key="bar-basic" tick={tick} palette={palette} />,
				<BarGroupedExample key="bar-grouped" tick={tick} palette={palette} />,
				<BarStackedExample key="bar-stacked" tick={tick} palette={palette} />,
				<BarPeakExample key="bar-peak" tick={tick} palette={palette} />,
				<CapsuleRankExample key="bar-capsule-rank" palette={palette} />,
				<StreetRankTopExample key="bar-top-rank" tick={tick} palette={palette} />,
			],
		},
		{
			key: "heat-grid",
			component: "HeatGrid",
			note: "热力格合一 · 年度日历 / 月度面板 / 行列矩阵三种布局，共用色阶、提示与键盘导航",
			cards: [
				<ActivityCalendarExample key="heat-calendar" tick={tick} palette={palette} />,
				<MonthPanelExample key="heat-month" tick={tick} palette={palette} />,
				<MatrixHeatExample key="heat-matrix" tick={tick} palette={palette} />,
			],
		},
		{
			key: "scatter-chart",
			component: "ScatterChart",
			note: "散点图 · 趋势 / 气泡 / 分组 / ECharts 涟漪四种场景，共用同一份 points 口径",
			cards: [
				<ScatterTrendExample key="scatter-trend" tick={tick} palette={palette} />,
				<ScatterBubbleExample key="scatter-bubble" palette={palette} />,
				<ScatterGroupExample key="scatter-group" palette={palette} />,
				<ScatterEffectExample key="scatter-effect" tick={tick} palette={palette} />,
			],
		},
		{
			key: "boxplot",
			component: "Boxplot",
			note: "DataV 暗色箱线图 · 细蜡烛箱体、四分位、须与离群点",
			cards: [<BoxplotExample key="boxplot-distribution" tick={tick} palette={palette} />],
		},
		{
			key: "funnel",
			component: "FunnelChart",
			note: "转化漏斗图 · 纵横方向、占比与环节转化率",
			cards: [<FunnelExample key="funnel-conversion" tick={tick} palette={palette} />],
		},
		{
			key: "ridgeline",
			component: "Ridgeline",
			note: "暗色山脊分布图 · 8 个街镇处置/响应时长分布",
			cards: [<RidgelineExample key="ridgeline" palette={palette} />],
		},
	];
}
