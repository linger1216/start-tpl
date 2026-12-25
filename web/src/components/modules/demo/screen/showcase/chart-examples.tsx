// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import { type CSSProperties, useMemo, useState } from "react";

import { CapsuleChart, Charts } from "#/components/ui/datav";
import { Ridgeline, type RidgelineSeries } from "#/components/ui/ridgeline";
import { type ThemePalette, withAlpha } from "#/lib/theme-palette";
import { ShowcaseButton, ShowcaseCard, type ShowcaseGroup, ShowcaseScene } from "./card";
import { ConfigColorPicker, ConfigSlider, ConfigSwitch, ConfigText, ShowcaseConfigPanel } from "./config";
import "./chart-examples.css";

type ChartVariant = "basic" | "area" | "multi";

const CHART_VARIANTS: Record<ChartVariant, { title: string; legend: string }> = {
	basic: { title: "折线图 · 单线趋势", legend: "事件上报" },
	area: { title: "折线图 · 面积渐变", legend: "办结量" },
	multi: { title: "折线图 · 多线对比", legend: "上报 / 办结" },
};

function buildChartAxes(palette: ThemePalette, axisColor: string, options: { xName: string; labels: string[] }) {
	return {
		xAxis: {
			name: options.xName,
			nameGap: 6,
			nameTextStyle: { fill: palette.text, fontSize: 9 },
			data: options.labels,
			axisLine: { style: { stroke: axisColor } },
			axisLabel: { style: { fill: palette.text, fontSize: 10 } },
			axisTick: { show: false },
			splitLine: { show: false },
		},
		yAxis: {
			name: "单位：件",
			nameGap: 10,
			nameTextStyle: { fill: palette.text, fontSize: 9 },
			data: "value",
			axisLine: { show: false },
			axisTick: { show: false },
			axisLabel: { formatter: "{value}", style: { fill: palette.text, fontSize: 10 } },
			splitLine: { show: true, style: { stroke: withAlpha(axisColor, 0.18) } },
		},
	};
}

function ChartExample({ variant, tick, palette }: { variant: ChartVariant; tick: number; palette: ThemePalette }) {
	const meta = CHART_VARIANTS[variant];
	const [period, setPeriod] = useState<"24h" | "7d">("24h");
	const [smooth, setSmooth] = useState(true);
	const [lineWidth, setLineWidth] = useState(2);
	const [lineColor, setLineColor] = useState(variant === "area" ? palette.teal : palette.sky);
	const option = useMemo(() => {
		const labels =
			period === "24h"
				? ["08:00", "10:00", "12:00", "14:00", "16:00", "18:00", "20:00"]
				: ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];
		const primaryBase = period === "24h" ? [86, 128, 156, 142, 178, 154, 118] : [120, 180, 150, 220, 260, 210, 300];
		const primary = primaryBase.map((value, index) => value + ((tick + index) % 5) * 3);
		const secondaryBase = period === "24h" ? [76, 112, 144, 136, 160, 140, 108] : [104, 156, 132, 198, 232, 186, 264];
		const secondary = secondaryBase.map((value, index) => value + ((tick + index + 2) % 4) * 2);
		const axisColor = variant === "multi" ? palette.sky : lineColor;
		const commonAxis = buildChartAxes(palette, axisColor, {
			xName: period === "24h" ? "时段" : "星期",
			labels,
		});
		if (variant === "multi") {
			return {
				...commonAxis,
				color: [palette.sky, palette.teal],
				legend: {
					show: true,
					data: ["事件上报（件）", "事件办结（件）"],
					textStyle: { fill: palette.text, fontSize: 10 },
				},
				series: [
					{
						name: "事件上报（件）",
						type: "line",
						data: primary,
						smooth,
						lineStyle: { lineWidth },
						linePoint: { show: false },
					},
					{
						name: "事件办结（件）",
						type: "line",
						data: secondary,
						smooth,
						lineStyle: { lineWidth },
						linePoint: { show: false },
					},
				],
			};
		}
		const series = {
			name: variant === "area" ? "办结量" : "事件上报",
			type: "line",
			data: primary,
			smooth,
			lineStyle: { lineWidth },
			linePoint: variant === "area" ? { show: false } : { show: true, radius: 2, style: { fill: lineColor } },
			lineArea:
				variant === "area"
					? {
							show: true,
							gradient: [withAlpha(lineColor, 0.36), withAlpha(lineColor, 0.02)],
							style: { opacity: 0.75 },
						}
					: { show: false },
		};
		return {
			...commonAxis,
			color: [lineColor],
			legend: { show: false },
			series: [series],
		};
	}, [period, tick, palette, smooth, lineWidth, lineColor, variant]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					周期：{period === "24h" ? "24 小时" : "近 7 天"} · 指标：{meta.legend} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setPeriod((value) => (value === "24h" ? "7d" : "24h"))}>切换周期</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="折线图参数"
					description="调整曲线、线宽与主色"
					onReset={() => {
						setSmooth(true);
						setLineWidth(2);
						setLineColor(variant === "area" ? palette.teal : palette.sky);
					}}
				>
					<ConfigColorPicker label="主线颜色" value={lineColor} onChange={setLineColor} />
					<ConfigSlider label="线宽" value={lineWidth} min={1} max={5} step={1} onChange={setLineWidth} />
					<ConfigSwitch label="平滑曲线" checked={smooth} onChange={setSmooth} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title={`${period === "24h" ? "24 小时" : "近 7 天"} · ${
					variant === "basic" ? "单线" : variant === "area" ? "面积渐变" : "多线对比"
				}`}
				eyebrow="LINE TREND"
			>
				<Charts option={option} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

type BarChartVariant = "single" | "grouped" | "stacked";

const BAR_CHART_META: Record<BarChartVariant, { sceneTitle: string; defaultBarWidth: number }> = {
	single: { sceneTitle: "街镇事件处置量 · 单柱", defaultBarWidth: 18 },
	grouped: { sceneTitle: "街镇处置量 · 分组对比", defaultBarWidth: 8 },
	stacked: { sceneTitle: "事件类型构成 · 堆叠柱", defaultBarWidth: 12 },
};

function BarChartExample({
	variant,
	tick,
	palette,
}: {
	variant: BarChartVariant;
	tick: number;
	palette: ThemePalette;
}) {
	const meta = BAR_CHART_META[variant];
	const [period, setPeriod] = useState(0);
	const [primary, setPrimary] = useState(palette.sky);
	const [barWidth, setBarWidth] = useState(meta.defaultBarWidth);
	const option = useMemo(() => {
		const labels = ["浦锦", "七宝", "莘庄", "梅陇", "浦江", "虹桥"];
		const adjust = (values: number[]) => values.map((value, index) => value + ((tick + index) % 4) * 4);
		const current = adjust(period === 0 ? [860, 720, 680, 610, 540, 480] : [910, 760, 700, 650, 580, 510]);
		const previous = adjust([790, 680, 630, 590, 500, 450]);
		const common = {
			color: [primary, palette.teal, palette.amber],
			...buildChartAxes(palette, primary, { xName: "街镇", labels }),
		};
		if (variant === "grouped") {
			return {
				...common,
				legend: {
					show: true,
					data: ["本期", "上期"],
					textStyle: { fill: palette.text, fontSize: 10 },
				},
				series: [
					{ name: "本期", type: "bar", data: current, barWidth, barGap: 4 },
					{ name: "上期", type: "bar", data: previous, barWidth, barGap: 4 },
				],
			};
		}
		if (variant === "stacked") {
			const env = adjust([300, 260, 250, 230, 210, 190]);
			const order = adjust([260, 220, 210, 190, 170, 160]);
			const facility = adjust([200, 180, 160, 150, 130, 120]);
			return {
				...common,
				legend: {
					show: true,
					data: ["环境卫生", "市容秩序", "设施养护"],
					textStyle: { fill: palette.text, fontSize: 10 },
				},
				series: [
					{ name: "环境卫生", type: "bar", data: env, stack: "total", barWidth, barGap: 4 },
					{ name: "市容秩序", type: "bar", data: order, stack: "total", barWidth, barGap: 4 },
					{ name: "设施养护", type: "bar", data: facility, stack: "total", barWidth, barGap: 4 },
				],
			};
		}
		return {
			...common,
			legend: { show: false },
			series: [{ name: "事件处置量", type: "bar", data: current, barWidth, barGap: 4 }],
		};
	}, [variant, period, tick, palette, primary, barWidth]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					周期：{period === 0 ? "本期" : "上期"} · 柱宽 {barWidth}px · T+{tick}
				</>
			}
			actions={<ShowcaseButton onClick={() => setPeriod((value) => (value === 0 ? 1 : 0))}>切换周期</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="柱状图参数"
					description="调整主色与柱体宽度"
					onReset={() => {
						setPrimary(palette.sky);
						setBarWidth(meta.defaultBarWidth);
					}}
				>
					<ConfigColorPicker label="主色" value={primary} onChange={setPrimary} />
					<ConfigSlider label="柱体宽度" value={barWidth} min={6} max={22} step={2} unit="px" onChange={setBarWidth} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title={meta.sceneTitle} eyebrow="BAR CHART">
				<Charts option={option} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const CAPSULE_SETS = [
	[
		{ name: "浦锦", value: 86 },
		{ name: "七宝", value: 72 },
		{ name: "莘庄", value: 64 },
		{ name: "梅陇", value: 58 },
	],
	[
		{ name: "城管", value: 94 },
		{ name: "环卫", value: 78 },
		{ name: "房管", value: 66 },
		{ name: "水务", value: 52 },
	],
];

function CapsuleExample({ palette }: { palette: ThemePalette }) {
	const [setIndex, setSetIndex] = useState(0);
	const [showValue, setShowValue] = useState(true);
	const [unit, setUnit] = useState("件");
	const [primaryColor, setPrimaryColor] = useState(palette.sky);
	const config = useMemo(
		() => ({
			data: CAPSULE_SETS[setIndex],
			colors: [primaryColor, palette.teal, palette.amber, palette.violet],
			unit,
			showValue,
		}),
		[setIndex, showValue, palette, unit, primaryColor],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok" />
					当前口径：{setIndex === 0 ? "街镇" : "部门"} · 数值{showValue ? "显示" : "隐藏"}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setSetIndex((value) => (value + 1) % CAPSULE_SETS.length)}>
					切换数据
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="胶囊柱图参数"
					description="调整主色、单位与数值显示"
					onReset={() => {
						setPrimaryColor(palette.sky);
						setUnit("件");
						setShowValue(true);
					}}
				>
					<ConfigColorPicker label="主色" value={primaryColor} onChange={setPrimaryColor} />
					<ConfigText label="单位文字" value={unit} onChange={setUnit} placeholder="件" />
					<ConfigSwitch label="显示数值" checked={showValue} onChange={setShowValue} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇事件处置排行" eyebrow="CAPSULE RANKING">
				<CapsuleChart config={config} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

export function ChartExampleGroups({ tick, palette }: { tick: number; palette: ThemePalette }): ShowcaseGroup[] {
	return [
		{
			key: "charts",
			component: "Charts",
			note: "折线图 / 柱状图 / 双峰高亮 · 同一 DataV 组件的 7 个渲染风格",
			cards: [
				<ChartExample key="line-basic" variant="basic" tick={tick} palette={palette} />,
				<ChartExample key="line-area" variant="area" tick={tick} palette={palette} />,
				<ChartExample key="line-multi" variant="multi" tick={tick} palette={palette} />,
				<BarChartExample key="bar-single" variant="single" tick={tick} palette={palette} />,
				<BarChartExample key="bar-grouped" variant="grouped" tick={tick} palette={palette} />,
				<BarChartExample key="bar-stacked" variant="stacked" tick={tick} palette={palette} />,
				<PeakHoursExample key="peak-hours" tick={tick} palette={palette} />,
			],
		},
		{
			key: "capsule",
			component: "CapsuleChart",
			note: "胶囊排行 · 部门街镇排行 / 街镇事件量 TOP1 强调",
			cards: [
				<CapsuleExample key="capsule-ranking" palette={palette} />,
				<StreetRankExample key="street-rank" tick={tick} palette={palette} />,
			],
		},
		{
			key: "ridgeline",
			component: "Ridgeline",
			note: "暗色山脊分布图 · 8 个街镇处置/响应时长分布",
			cards: [<RidgelineExample key="ridgeline" palette={palette} />],
		},
		{
			key: "scatter",
			component: "Scatter",
			note: "散点图 · 办结率 × 群众满意度",
			cards: [<SatisfactionScatterExample key="satisfaction-scatter" tick={tick} palette={palette} />],
		},
	];
}

const STREET_EVENTS = [
	{ code: "pujin", name: "浦锦街道", short: "浦锦", value: 1268 },
	{ code: "qibao", name: "七宝镇", short: "七宝", value: 1094 },
	{ code: "xinzhuang", name: "莘庄镇", short: "莘庄", value: 986 },
	{ code: "meilong", name: "梅陇镇", short: "梅陇", value: 921 },
	{ code: "pujiang", name: "浦江镇", short: "浦江", value: 864 },
	{ code: "hongqiao", name: "虹桥镇", short: "虹桥", value: 742 },
];

function StreetRankExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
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
	const config = useMemo(
		() => ({
			data: rows.map((item) => ({ name: item.short, value: item.value })),
			colors: [accent, palette.sky, palette.teal, palette.violet, palette.blue, palette.amber],
			unit: "件",
			showValue,
		}),
		[rows, accent, palette, showValue],
	);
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
					description="复用 CapsuleChart，增加 TOP1 强调渲染风格"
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
			<ShowcaseScene title="浦锦街道事件量在各街镇中排第一" eyebrow="STREET RANKING · TOP 1" className="chart-scene">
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
						<CapsuleChart config={config} />
					</div>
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
const PEAK_INDEXES = new Set([2, 5]);

function PeakHoursExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [round, setRound] = useState(0);
	const [accent, setAccent] = useState(palette.amber);
	const [barWidth, setBarWidth] = useState(14);
	const values = useMemo(
		() => PEAK_HOURS.map((hour, index) => hour.value + ((round + tick + index) % 3) * 2),
		[round, tick],
	);
	const option = useMemo(
		() => ({
			legend: { show: false },
			xAxis: {
				name: "时段",
				nameGap: 6,
				nameTextStyle: { fill: palette.text, fontSize: 9 },
				data: PEAK_HOURS.map((hour) => hour.label),
				axisLine: { style: { stroke: accent } },
				axisLabel: { style: { fill: palette.text, fontSize: 10 } },
				axisTick: { show: false },
				splitLine: { show: false },
			},
			yAxis: {
				name: "单位：件",
				nameGap: 10,
				nameTextStyle: { fill: palette.text, fontSize: 9 },
				data: "value",
				axisLine: { show: false },
				axisTick: { show: false },
				axisLabel: { formatter: "{value}", style: { fill: palette.text, fontSize: 10 } },
				splitLine: { show: true, style: { stroke: withAlpha(accent, 0.18) } },
			},
			series: [
				{
					name: "事件量",
					type: "bar",
					data: values,
					barWidth,
					barGap: 5,
					independentColor: true,
					independentColors: values.map((_, index) =>
						PEAK_INDEXES.has(index) ? accent : withAlpha(palette.sky, 0.36),
					),
				},
			],
		}),
		[values, accent, barWidth, palette],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					11:00 高峰 {values[2]} 件 · 16:00 高峰 {values[5]} 件 · 刷新 {round} 次
				</>
			}
			actions={<ShowcaseButton onClick={() => setRound((value) => value + 1)}>刷新数据</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="双峰时段参数"
					description="复用 Charts 柱状图，增加双峰高亮渲染风格"
					onReset={() => {
						setAccent(palette.amber);
						setBarWidth(14);
					}}
				>
					<ConfigColorPicker label="高峰强调色" value={accent} onChange={setAccent} />
					<ConfigSlider label="柱体宽度" value={barWidth} min={8} max={20} step={2} unit="px" onChange={setBarWidth} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title="工作日上午 11 点与下午 4 点是事件高峰"
				eyebrow="PEAK HOURS · DOUBLE PEAK"
				className="chart-scene"
			>
				<div className="chart-peak-scene" style={{ "--chart-accent": accent } as CSSProperties}>
					<div className="chart-peak-summary">
						<span>
							<i />
							11:00 高峰 <b>{values[2]}</b>
						</span>
						<span>
							<i />
							16:00 高峰 <b>{values[5]}</b>
						</span>
						<em>工作日 · 双峰分布</em>
					</div>
					<div className="chart-peak-chart">
						<Charts option={option} />
					</div>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const SCATTER_POINTS = [
	{ code: "pujin", name: "浦锦街道", rate: 96.4, satisfaction: 97.1, total: 1268 },
	{ code: "qibao", name: "七宝镇", rate: 94.8, satisfaction: 95.6, total: 1094 },
	{ code: "xinzhuang", name: "莘庄镇", rate: 93.6, satisfaction: 94.2, total: 986 },
	{ code: "meilong", name: "梅陇镇", rate: 92.4, satisfaction: 92.8, total: 921 },
	{ code: "pujiang", name: "浦江镇", rate: 91.2, satisfaction: 90.6, total: 864 },
	{ code: "hongqiao", name: "虹桥镇", rate: 95.6, satisfaction: 96.1, total: 742 },
];

function SatisfactionScatterExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [accent, setAccent] = useState(palette.sky);
	const [showTrend, setShowTrend] = useState(true);
	const [selectedCode, setSelectedCode] = useState("pujin");
	const points = useMemo(
		() =>
			SCATTER_POINTS.map((point, index) => ({
				...point,
				rate: point.rate + ((tick + index) % 3) * 0.05,
				satisfaction: point.satisfaction + ((tick + index + 1) % 3) * 0.04,
			})),
		[tick],
	);
	const selected = points.find((point) => point.code === selectedCode) ?? points[0];
	const left = 38;
	const right = 306;
	const top = 14;
	const bottom = 154;
	const xMin = 90;
	const xMax = 98;
	const yMin = 88;
	const yMax = 99;
	const xOf = (value: number) => left + ((value - xMin) / (xMax - xMin)) * (right - left);
	const yOf = (value: number) => bottom - ((value - yMin) / (yMax - yMin)) * (bottom - top);
	const trend = useMemo(() => {
		const meanX = points.reduce((sum, point) => sum + point.rate, 0) / points.length;
		const meanY = points.reduce((sum, point) => sum + point.satisfaction, 0) / points.length;
		const numerator = points.reduce((sum, point) => sum + (point.rate - meanX) * (point.satisfaction - meanY), 0);
		const denominator = points.reduce((sum, point) => sum + (point.rate - meanX) ** 2, 0) || 1;
		const slope = numerator / denominator;
		const intercept = meanY - slope * meanX;
		return {
			x1: xMin,
			y1: slope * xMin + intercept,
			x2: xMax,
			y2: slope * xMax + intercept,
		};
	}, [points]);
	function selectByOffset(offset: number) {
		const currentIndex = points.findIndex((point) => point.code === selectedCode);
		const nextIndex = (Math.max(0, currentIndex) + offset + points.length) % points.length;
		setSelectedCode(points[nextIndex].code);
	}
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					已选：{selected.name} · 办结率 {selected.rate.toFixed(1)}% · 满意度 {selected.satisfaction.toFixed(1)}%
				</>
			}
			actions={<ShowcaseButton onClick={() => selectByOffset(1)}>切换街镇</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="满意度散点参数"
					description="复用街镇绩效数据，新增 Datav 暗色散点渲染风格"
					onReset={() => {
						setAccent(palette.sky);
						setShowTrend(true);
					}}
				>
					<ConfigColorPicker label="强调色" value={accent} onChange={setAccent} />
					<ConfigSwitch label="显示趋势线" checked={showTrend} onChange={setShowTrend} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene
				title="办结率越高，群众满意度整体也越高"
				eyebrow="COMPLETION × SATISFACTION"
				className="chart-scene"
			>
				<div className="chart-scatter-scene" style={{ "--chart-accent": accent } as CSSProperties}>
					<svg
						viewBox="0 0 320 190"
						className="chart-scatter-svg"
						role="img"
						aria-label="街镇按期办结率与群众满意度散点图"
					>
						{[88, 90, 92, 94, 96, 98].map((value) => (
							<g key={`y-${value}`}>
								<line x1={left} y1={yOf(value)} x2={right} y2={yOf(value)} className="chart-scatter-grid" />
								<text x={left - 7} y={yOf(value) + 3} textAnchor="end" className="chart-scatter-tick">
									{value}
								</text>
							</g>
						))}
						{[90, 92, 94, 96, 98].map((value) => (
							<g key={`x-${value}`}>
								<line x1={xOf(value)} y1={top} x2={xOf(value)} y2={bottom} className="chart-scatter-grid" />
								<text x={xOf(value)} y={bottom + 16} textAnchor="middle" className="chart-scatter-tick">
									{value}
								</text>
							</g>
						))}
						<text x={left} y={10} className="chart-scatter-axis-name">
							满意度 %
						</text>
						<text x={right} y={184} textAnchor="end" className="chart-scatter-axis-name">
							办结率 %
						</text>
						{showTrend ? (
							<line
								x1={xOf(trend.x1)}
								y1={yOf(trend.y1)}
								x2={xOf(trend.x2)}
								y2={yOf(trend.y2)}
								className="chart-scatter-trend"
							/>
						) : null}
						{points.map((point) => {
							const x = xOf(point.rate);
							const y = yOf(point.satisfaction);
							const active = point.code === selectedCode;
							const radius = 3.4 + (point.total - 700) / 320;
							return (
								<g key={point.code}>
									<line x1={x} y1={y} x2={x} y2={bottom} className="chart-scatter-stem" />
									<circle
										cx={x}
										cy={y}
										r={active ? radius + 1.2 : radius}
										className={active ? "chart-scatter-point is-active" : "chart-scatter-point"}
										role="button"
										tabIndex={0}
										aria-label={`${point.name} 办结率 ${point.rate.toFixed(1)}% 满意度 ${point.satisfaction.toFixed(1)}%`}
										onMouseEnter={() => setSelectedCode(point.code)}
										onFocus={() => setSelectedCode(point.code)}
										onClick={() => setSelectedCode(point.code)}
										onKeyDown={(event) => {
											if (event.key === "Enter" || event.key === " ") {
												event.preventDefault();
												setSelectedCode(point.code);
											}
										}}
									/>
								</g>
							);
						})}
					</svg>
					<div className="chart-scatter-detail">
						<span>
							<i />
							{selected.name}
						</span>
						<span>
							办结率 <b>{selected.rate.toFixed(1)}%</b>
						</span>
						<span>
							满意度 <b>{selected.satisfaction.toFixed(1)}%</b>
						</span>
						<span>
							事件量 <b>{selected.total.toLocaleString("zh-CN")} 件</b>
						</span>
					</div>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const RIDGE_LABELS = ["浦锦", "七宝", "莘庄", "梅陇", "浦江", "虹桥", "华漕", "江川"];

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
