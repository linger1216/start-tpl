import { type CSSProperties, useEffect, useMemo, useState } from "react";

import {
	ActiveRingChart,
	CapsuleChart,
	Charts,
	ConicalColumnChart,
	DigitalFlop,
	FlylineChart,
	FlylineChartEnhanced,
	FullScreenContainer,
	Loading,
	PercentPond,
	ScrollBoard,
	ScrollRankingBoard,
	WaterLevelPond,
} from "#/components/ui/datav";
import { type ThemePalette, withAlpha } from "#/lib/theme-palette";
import { ShowcaseButton, ShowcaseCard, ShowcaseScene } from "./card";
import { ConfigColorPicker, ConfigSelect, ConfigSlider, ConfigSwitch, ConfigText, ShowcaseConfigPanel } from "./config";
import { ScreenDialog, type ScreenDialogEvent, type ScreenDialogVariant } from "./screen-dialog";

export function WidgetExampleList({ tick, palette }: { tick: number; palette: ThemePalette }) {
	return (
		<div className="showcase-grid">
			<ChartExample variant="basic" tick={tick} palette={palette} />
			<ChartExample variant="area" tick={tick} palette={palette} />
			<ChartExample variant="multi" tick={tick} palette={palette} />
			<BarChartExample variant="single" tick={tick} palette={palette} />
			<BarChartExample variant="grouped" tick={tick} palette={palette} />
			<BarChartExample variant="stacked" tick={tick} palette={palette} />
			<DigitalFlopExample tick={tick} palette={palette} />
			<DigitalFlopKpiExample tick={tick} palette={palette} />
			<ActiveRingExample tick={tick} palette={palette} />
			<CapsuleExample palette={palette} />
			<WaterLevelExample mode="rect" palette={palette} />
			<WaterLevelExample mode="round" palette={palette} />
			<PercentPondExample palette={palette} />
			<FlylineExample palette={palette} />
			<FlylineEnhancedExample palette={palette} />
			<ConicalColumnExample palette={palette} />
			<ScrollBoardExample variant="events" tick={tick} palette={palette} />
			<ScrollBoardExample variant="alerts" tick={tick} palette={palette} />
			<ScrollRankingExample tick={tick} />
			<LoadingExample tick={tick} palette={palette} />
			<FullScreenExample palette={palette} />
		</div>
	);
}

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

function DigitalFlopExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [clicks, setClicks] = useState(0);
	const [resetAt, setResetAt] = useState(0);
	const [fontSize, setFontSize] = useState(38);
	const [color, setColor] = useState(palette.sky);
	const [prefix, setPrefix] = useState("");
	const [unit, setUnit] = useState("件");
	const [decimals, setDecimals] = useState(0);
	const value = 12846 + Math.max(0, tick - resetAt) * 3 + clicks * 5;
	const config = useMemo(
		() => ({
			number: [value],
			content: `${prefix}{nt}${unit}`,
			toFixed: decimals,
			style: { fontSize, fill: color },
			animationFrame: 36,
		}),
		[value, fontSize, color, prefix, unit, decimals],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前累计 {value.toLocaleString("zh-CN")}
					{unit}（自动 +3 / 轮）
				</>
			}
			actions={<ShowcaseButton onClick={() => setClicks((v) => v + 1)}>模拟上报</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="数字翻牌器参数"
					description="调整字号、颜色、前后缀与小数位"
					onReset={() => {
						setFontSize(38);
						setColor(palette.sky);
						setPrefix("");
						setUnit("件");
						setDecimals(0);
						setResetAt(tick);
					}}
				>
					<ConfigSlider label="字号" value={fontSize} min={20} max={52} step={2} unit="px" onChange={setFontSize} />
					<ConfigColorPicker label="数字颜色" value={color} onChange={setColor} />
					<ConfigText label="前缀文字" value={prefix} onChange={setPrefix} placeholder="例如：累计" />
					<ConfigText label="后缀文字" value={unit} onChange={setUnit} placeholder="件" />
					<ConfigSlider label="小数位" value={decimals} min={0} max={2} step={1} onChange={setDecimals} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="今日累计上报" eyebrow="TOTAL REPORTED">
				<div className="widget-flop-rich" style={{ "--flop-accent": color } as CSSProperties}>
					<span className="widget-flop-watermark">TOTAL</span>
					<span className="widget-flop-kicker">实时监测数据 · 街镇上报累计</span>
					<div className="widget-flop-number is-glow">
						<DigitalFlop config={config} />
					</div>
					<div className="widget-flop-meta-grid">
						<div>
							<span>较昨日</span>
							<b>+4.8%</b>
						</div>
						<div>
							<span>目标值</span>
							<b>15,000 件</b>
						</div>
						<div>
							<span>完成度</span>
							<b>{((value / 15000) * 100).toFixed(1)}%</b>
						</div>
					</div>
					<div className="scenario-bar widget-flop-progress">
						<i style={{ width: `${Math.min(100, (value / 15000) * 100)}%`, background: color }} />
					</div>
					<p className="widget-flop-note">覆盖 13 个街镇 · 142 名值班人员在线 · 数据每 5 分钟同步</p>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function DigitalFlopKpiExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [clicks, setClicks] = useState(0);
	const [fontSize, setFontSize] = useState(44);
	const [color, setColor] = useState(palette.emerald);
	const [unit, setUnit] = useState("%");
	const rate = 93.8 + (clicks % 5) * 0.2 + (tick % 3) * 0.1;
	const config = useMemo(
		() => ({
			number: [rate],
			content: `{nt}${unit}`,
			toFixed: 1,
			style: { fontSize, fill: color },
			animationFrame: 36,
		}),
		[rate, fontSize, color, unit],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					按期办结率 {rate.toFixed(1)}% · 目标 ≥ 92%
				</>
			}
			actions={<ShowcaseButton onClick={() => setClicks((value) => value + 1)}>模拟刷新</ShowcaseButton>}
			config={
				<ShowcaseConfigPanel
					title="KPI 翻牌参数"
					description="调整数字字号、颜色与单位"
					onReset={() => {
						setFontSize(44);
						setColor(palette.emerald);
						setUnit("%");
					}}
				>
					<ConfigSlider label="字号" value={fontSize} min={28} max={56} step={2} unit="px" onChange={setFontSize} />
					<ConfigColorPicker label="数字颜色" value={color} onChange={setColor} />
					<ConfigText label="单位文字" value={unit} onChange={setUnit} placeholder="%" />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="按期办结率" eyebrow="KPI · RESOLUTION">
				<div className="widget-kpi-rich" style={{ "--flop-accent": color } as CSSProperties}>
					<span className="widget-kpi-watermark">%</span>
					<span className="widget-flop-kicker">目标 ≥ 92% · 连续 3 个月达标</span>
					<div className="widget-flop-number is-glow">
						<DigitalFlop config={config} />
					</div>
					<span className="widget-kpi-badge">较昨日 +1.2%</span>
					<div className="widget-kpi-progress-row">
						<div className="scenario-bar">
							<i style={{ width: `${Math.min(100, rate)}%`, background: color }} />
						</div>
						<span>已办结 12,198 / 13,004 件</span>
					</div>
					<p className="widget-kpi-note">已办结 12,198 件 · 待办结 806 件 · 剩余时限内预计全部办结</p>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const RING_SETS = [
	[
		{ name: "环境卫生", value: 3260 },
		{ name: "市容秩序", value: 2846 },
		{ name: "设施养护", value: 2418 },
		{ name: "居民诉求", value: 1997 },
	],
	[
		{ name: "安全隐患", value: 1680 },
		{ name: "消防通道", value: 1240 },
		{ name: "电梯困人", value: 860 },
		{ name: "高空坠物", value: 620 },
	],
];

function ActiveRingExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [setIndex, setSetIndex] = useState(0);
	const [lineWidth, setLineWidth] = useState(10);
	const [activeTimeGap, setActiveTimeGap] = useState(1600);
	const [showOriginValue, setShowOriginValue] = useState(false);
	const ringColors = useMemo(() => [palette.sky, palette.teal, palette.amber, palette.violet], [palette]);
	const dataset = useMemo(
		() =>
			RING_SETS[setIndex].map((item, index) => ({
				...item,
				value: item.value + ((tick + index) % 4) * 12,
			})),
		[setIndex, tick],
	);
	const config = useMemo(
		() => ({
			data: dataset,
			radius: "60%",
			activeRadius: "70%",
			lineWidth,
			activeTimeGap,
			showOriginValue,
			color: ringColors,
			digitalFlopStyle: { fontSize: 15, fill: palette.text },
			digitalFlopUnit: "件",
		}),
		[dataset, lineWidth, activeTimeGap, showOriginValue, ringColors, palette.text],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					数据集：{setIndex === 0 ? "常规事件" : "安全隐患"} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setSetIndex((value) => (value + 1) % RING_SETS.length)}>
					切换数据集
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="环形图参数"
					description="调整环线宽度、轮播间隔与中心数值"
					onReset={() => {
						setLineWidth(10);
						setActiveTimeGap(1600);
						setShowOriginValue(false);
					}}
				>
					<ConfigSlider label="环线宽度" value={lineWidth} min={4} max={20} step={1} onChange={setLineWidth} />
					<ConfigSlider
						label="轮播间隔"
						value={activeTimeGap}
						min={800}
						max={4000}
						step={200}
						unit="ms"
						onChange={setActiveTimeGap}
					/>
					<ConfigSwitch label="显示原始值" checked={showOriginValue} onChange={setShowOriginValue} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="事件分类占比" eyebrow="EVENT CATEGORY">
				<div className="widget-ring-layout">
					<div className="widget-ring-chart">
						<ActiveRingChart config={config} />
					</div>
					<div className="widget-ring-legend">
						{dataset.map((item, index) => (
							<div key={item.name} className="widget-legend-row">
								<i style={{ background: ringColors[index] }} />
								<span>{item.name}</span>
								<b>{item.value.toLocaleString("zh-CN")}</b>
							</div>
						))}
					</div>
				</div>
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

function WaterLevelExample({ mode, palette }: { mode: "rect" | "round"; palette: ThemePalette }) {
	const isRound = mode === "round";
	const [level, setLevel] = useState(isRound ? 62 : 68);
	const [shape, setShape] = useState<"roundRect" | "rect" | "round">("roundRect");
	const [waveHeight, setWaveHeight] = useState(isRound ? 18 : 22);
	const [waveNum, setWaveNum] = useState(2);
	const [waveColor, setWaveColor] = useState(isRound ? palette.teal : palette.sky);
	const config = useMemo(
		() => ({
			data: [level],
			shape: isRound ? "round" : shape,
			waveNum,
			waveHeight,
			waveOpacity: isRound ? 0.4 : 0.35,
			colors: isRound ? [waveColor, palette.sky] : [waveColor, palette.teal],
			formatter: "{value}%",
		}),
		[level, isRound, shape, waveNum, waveHeight, waveColor, palette],
	);
	const levelLabel = isRound ? "当前液位" : "当前水位";
	const defaultHeight = isRound ? 18 : 22;
	return (
		<ShowcaseCard
			status={
				<>
					<i className={!isRound && level > 85 ? "scenario-dot is-danger" : "scenario-dot is-ok"} />
					{levelLabel} {level}%{isRound ? " · 容器：圆形" : " · 警戒线 85%"}
				</>
			}
			actions={
				<>
					<ShowcaseButton onClick={() => setLevel((value) => Math.min(100, value + 5))}>加水 +5%</ShowcaseButton>
					<ShowcaseButton onClick={() => setLevel((value) => Math.max(0, value - 5))}>排水 -5%</ShowcaseButton>
				</>
			}
			config={
				<ShowcaseConfigPanel
					title={isRound ? "圆形水位参数" : "水位图参数"}
					description={isRound ? "调整水波颜色与波浪高度" : "调整形状、波浪与配色"}
					onReset={() => {
						if (!isRound) setShape("roundRect");
						setWaveHeight(defaultHeight);
						setWaveNum(2);
						setWaveColor(isRound ? palette.teal : palette.sky);
					}}
				>
					{isRound ? null : (
						<ConfigSelect
							label="容器形状"
							value={shape}
							options={[
								{ label: "圆角矩形", value: "roundRect" },
								{ label: "矩形", value: "rect" },
								{ label: "圆形", value: "round" },
							]}
							onChange={(value) => setShape(value as "roundRect" | "rect" | "round")}
						/>
					)}
					<ConfigSlider
						label="波浪高度"
						value={waveHeight}
						min={8}
						max={isRound ? 40 : 48}
						step={2}
						unit="px"
						onChange={setWaveHeight}
					/>
					{isRound ? null : (
						<ConfigSlider label="波浪层数" value={waveNum} min={1} max={4} step={1} onChange={setWaveNum} />
					)}
					<ConfigColorPicker label="水波颜色" value={waveColor} onChange={setWaveColor} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title={isRound ? "蓄水池液位" : "水库水位监测"} eyebrow={isRound ? "LIQUID GAUGE" : "WATER LEVEL"}>
				{isRound ? (
					<div className="widget-water-round-layout">
						<div className="widget-water-round-tank">
							<WaterLevelPond config={config} />
						</div>
						<div className="widget-water-round-meta">
							<div>
								<span>当前液位</span>
								<b>{level}%</b>
							</div>
							<div>
								<span>警戒液位</span>
								<b>85%</b>
							</div>
							<div>
								<span>补水状态</span>
								<b>{level < 60 ? "补水中" : "稳定"}</b>
							</div>
						</div>
					</div>
				) : (
					<div className="widget-water-layout">
						<WaterLevelPond config={config} />
					</div>
				)}
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function PercentPondExample({ palette }: { palette: ThemePalette }) {
	const [percent, setPercent] = useState(72);
	const [pondColor, setPondColor] = useState(palette.teal);
	const [borderWidth, setBorderWidth] = useState(3);
	const [borderGap, setBorderGap] = useState(3);
	const [borderRadius, setBorderRadius] = useState(5);
	const config = useMemo(
		() => ({
			value: percent,
			colors: percent >= 90 ? [palette.emerald, pondColor] : [pondColor, palette.sky],
			textColor: palette.text,
			formatter: "{value}%",
			borderWidth,
			borderGap,
			borderRadius,
		}),
		[percent, palette, pondColor, borderWidth, borderGap, borderRadius],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className={percent >= 90 ? "scenario-dot is-ok" : "scenario-dot is-warn"} />
					当前完成度 {percent}% · {percent >= 90 ? "已达标" : "需关注"}
				</>
			}
			actions={
				<>
					<ShowcaseButton onClick={() => setPercent((value) => Math.min(100, value + 10))}>+10%</ShowcaseButton>
					<ShowcaseButton onClick={() => setPercent((value) => Math.max(0, value - 10))}>-10%</ShowcaseButton>
				</>
			}
			config={
				<ShowcaseConfigPanel
					title="进度池参数"
					description="调整颜色、边宽与圆角"
					onReset={() => {
						setPondColor(palette.teal);
						setBorderWidth(3);
						setBorderGap(3);
						setBorderRadius(5);
						setPercent(72);
					}}
				>
					<ConfigColorPicker label="进度颜色" value={pondColor} onChange={setPondColor} />
					<ConfigSlider label="边框宽度" value={borderWidth} min={1} max={8} step={1} onChange={setBorderWidth} />
					<ConfigSlider label="边框间距" value={borderGap} min={1} max={8} step={1} onChange={setBorderGap} />
					<ConfigSlider label="圆角" value={borderRadius} min={0} max={12} step={1} onChange={setBorderRadius} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="年度目标完成度" eyebrow="TARGET PERCENT">
				<div className="widget-percent-layout">
					<div className="widget-percent-chart">
						<PercentPond config={config} />
					</div>
					<div className="widget-percent-meta">
						<div>
							<span>年度目标</span>
							<b>12,000 件</b>
						</div>
						<div>
							<span>已完成</span>
							<b>{Math.round(percent * 120).toLocaleString("zh-CN")} 件</b>
						</div>
						<div>
							<span>待完成</span>
							<b>{(12000 - Math.round(percent * 120)).toLocaleString("zh-CN")} 件</b>
						</div>
					</div>
					<div className="widget-percent-stages">
						<span>Q1 82%</span>
						<span>Q2 76%</span>
						<span>Q3 68%</span>
						<span className="is-current">Q4 {percent}%</span>
					</div>
					<p className="widget-percent-note">当前完成度 {percent}% · 较上月 +6% · 剩余 92 天，预计按期完成年度目标</p>
				</div>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const ROUTES = [
	{
		name: "华东干线",
		points: [
			{ position: [0.18, 0.28], text: "浦锦" },
			{ position: [0.82, 0.24], text: "七宝" },
			{ position: [0.24, 0.78], text: "莘庄" },
			{ position: [0.78, 0.8], text: "梅陇" },
		],
	},
	{
		name: "沪闵配送",
		points: [
			{ position: [0.2, 0.7], text: "江川" },
			{ position: [0.78, 0.26], text: "虹桥" },
			{ position: [0.42, 0.18], text: "华漕" },
			{ position: [0.86, 0.76], text: "浦江" },
		],
	},
];

function FlylineExample({ palette }: { palette: ThemePalette }) {
	const [routeIndex, setRouteIndex] = useState(0);
	const [replay, setReplay] = useState(0);
	const [lineWidth, setLineWidth] = useState(1);
	const [curvature, setCurvature] = useState(5);
	const [flyColor, setFlyColor] = useState(palette.amber);
	const config = useMemo(
		() => ({
			centerPoint: [0.5, 0.5],
			points: ROUTES[routeIndex].points,
			lineWidth,
			curvature,
			orbitColor: withAlpha(palette.sky, 0.28),
			flylineColor: flyColor,
			text: { color: palette.text, fontSize: 10 },
			halo: { color: palette.rose, radius: 46 },
		}),
		[routeIndex, palette, lineWidth, curvature, flyColor],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前线路：{ROUTES[routeIndex].name} · 重播 {replay} 次
				</>
			}
			actions={
				<>
					<ShowcaseButton onClick={() => setRouteIndex((value) => (value + 1) % ROUTES.length)}>
						切换线路
					</ShowcaseButton>
					<ShowcaseButton onClick={() => setReplay((value) => value + 1)}>重播</ShowcaseButton>
				</>
			}
			config={
				<ShowcaseConfigPanel
					title="飞线图参数"
					description="调整线宽、弧度与飞线颜色"
					onReset={() => {
						setLineWidth(1);
						setCurvature(5);
						setFlyColor(palette.amber);
					}}
				>
					<ConfigSlider label="线宽" value={lineWidth} min={1} max={4} step={1} onChange={setLineWidth} />
					<ConfigSlider label="弯曲度" value={curvature} min={2} max={10} step={1} onChange={setCurvature} />
					<ConfigColorPicker label="飞线颜色" value={flyColor} onChange={setFlyColor} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="跨区物流线路" eyebrow="FLYLINE ROUTE">
				<FlylineChart key={`${routeIndex}-${replay}`} config={config} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const FLYNET_MODES = [
	{
		name: "日常模式",
		points: [
			{ name: "中心", coordinate: [0.5, 0.5] },
			{ name: "浦锦", coordinate: [0.82, 0.22] },
			{ name: "七宝", coordinate: [0.18, 0.3] },
			{ name: "莘庄", coordinate: [0.55, 0.82] },
		],
		lines: [
			{ source: "浦锦", target: "中心" },
			{ source: "七宝", target: "中心" },
			{ source: "莘庄", target: "中心" },
		],
	},
	{
		name: "高峰模式",
		points: [
			{ name: "中心", coordinate: [0.5, 0.48] },
			{ name: "浦锦", coordinate: [0.78, 0.2] },
			{ name: "七宝", coordinate: [0.2, 0.24] },
			{ name: "莘庄", coordinate: [0.76, 0.76] },
			{ name: "梅陇", coordinate: [0.24, 0.8] },
		],
		lines: [
			{ source: "浦锦", target: "中心" },
			{ source: "七宝", target: "中心" },
			{ source: "莘庄", target: "中心" },
			{ source: "梅陇", target: "中心" },
		],
	},
];

function FlylineEnhancedExample({ palette }: { palette: ThemePalette }) {
	const [modeIndex, setModeIndex] = useState(0);
	const [replay, setReplay] = useState(0);
	const [lineWidth, setLineWidth] = useState(1.5);
	const [radius, setRadius] = useState(34);
	const [lineColor, setLineColor] = useState(palette.sky);
	const config = useMemo(
		() => ({
			points: FLYNET_MODES[modeIndex].points,
			lines: FLYNET_MODES[modeIndex].lines,
			text: { show: true, color: palette.text, fontSize: 10 },
			halo: { show: true, color: lineColor, radius },
			line: { color: lineColor, width: lineWidth, orbitColor: withAlpha(lineColor, 0.25) },
		}),
		[modeIndex, palette, lineWidth, radius, lineColor],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					路网：{FLYNET_MODES[modeIndex].name} · 重播 {replay} 次
				</>
			}
			actions={
				<>
					<ShowcaseButton onClick={() => setModeIndex((value) => (value + 1) % FLYNET_MODES.length)}>
						切换路网
					</ShowcaseButton>
					<ShowcaseButton onClick={() => setReplay((value) => value + 1)}>重播</ShowcaseButton>
				</>
			}
			config={
				<ShowcaseConfigPanel
					title="增强飞线参数"
					description="调整线宽、光晕半径与颜色"
					onReset={() => {
						setLineWidth(1.5);
						setRadius(34);
						setLineColor(palette.sky);
					}}
				>
					<ConfigSlider label="线宽" value={lineWidth} min={1} max={4} step={0.5} onChange={setLineWidth} />
					<ConfigSlider label="光晕半径" value={radius} min={20} max={80} step={2} onChange={setRadius} />
					<ConfigColorPicker label="飞线颜色" value={lineColor} onChange={setLineColor} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="城市配送网络" eyebrow="ENHANCED FLYLINE">
				<FlylineChartEnhanced key={`${modeIndex}-${replay}`} config={config} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const CONICAL_SETS = [
	[
		{ name: "浦锦", value: 86 },
		{ name: "七宝", value: 72 },
		{ name: "莘庄", value: 64 },
		{ name: "梅陇", value: 58 },
	],
	[
		{ name: "浦锦", value: 92 },
		{ name: "七宝", value: 68 },
		{ name: "莘庄", value: 74 },
		{ name: "梅陇", value: 52 },
	],
];

function ConicalColumnExample({ palette }: { palette: ThemePalette }) {
	const [period, setPeriod] = useState(0);
	const [fontSize, setFontSize] = useState(12);
	const [showValue, setShowValue] = useState(true);
	const [columnColor, setColumnColor] = useState(palette.sky);
	const [smooth, setSmooth] = useState(85);
	const config = useMemo(
		() => ({
			data: CONICAL_SETS[period],
			textColor: palette.text,
			columnColor,
			fontSize,
			showValue,
			smooth: smooth / 100,
		}),
		[period, palette.text, columnColor, fontSize, showValue, smooth],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok" />
					当前周期：{period === 0 ? "本周" : "上周"}
				</>
			}
			actions={
				<>
					<ShowcaseButton active={period === 0} onClick={() => setPeriod(0)}>
						本周
					</ShowcaseButton>
					<ShowcaseButton active={period === 1} onClick={() => setPeriod(1)}>
						上周
					</ShowcaseButton>
				</>
			}
			config={
				<ShowcaseConfigPanel
					title="锥形柱图参数"
					description="调整字号、数值显隐与柱体颜色"
					onReset={() => {
						setFontSize(12);
						setShowValue(true);
						setColumnColor(palette.sky);
						setSmooth(85);
					}}
				>
					<ConfigSlider label="字号" value={fontSize} min={10} max={18} step={1} onChange={setFontSize} />
					<ConfigSlider label="顶部平滑度" value={smooth} min={0} max={100} step={5} unit="%" onChange={setSmooth} />
					<ConfigSwitch label="显示数值" checked={showValue} onChange={setShowValue} />
					<ConfigColorPicker label="柱体颜色" value={columnColor} onChange={setColumnColor} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇事件处置量" eyebrow="CONICAL COLUMN">
				<ConicalColumnChart config={config} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

const BOARD_SETS = {
	events: [
		[
			["09:42", "浦锦街道", "垃圾满溢", "处置中"],
			["09:36", "七宝镇", "占道经营", "已派单"],
			["09:31", "莘庄镇", "井盖破损", "已办结"],
			["09:24", "梅陇镇", "消防通道占用", "处置中"],
			["09:18", "浦江镇", "路灯故障", "已派单"],
			["09:12", "虹桥镇", "积水点位", "已办结"],
		],
		[
			["10:02", "浦锦街道", "绿化倒伏", "已办结"],
			["09:56", "虹桥镇", "噪音扰民", "处置中"],
			["09:48", "莘庄镇", "护栏破损", "已派单"],
			["09:40", "七宝镇", "积水点位", "处置中"],
			["09:32", "梅陇镇", "电梯困人", "已办结"],
			["09:26", "浦江镇", "垃圾满溢", "已派单"],
		],
	],
	alerts: [
		[
			["09:42", "烟感", "浦锦北苑 3 号", "告警"],
			["09:37", "水浸", "锦中家园 2 号", "处置中"],
			["09:29", "电梯", "莘庄工业区", "已恢复"],
			["09:21", "井盖", "七宝老街", "处置中"],
			["09:12", "路灯", "浦江镇 7 号", "已恢复"],
			["09:06", "配电箱", "莘庄镇", "已恢复"],
		],
		[
			["10:05", "消防栓", "浦锦街道", "告警"],
			["09:58", "燃气", "梅陇镇", "处置中"],
			["09:51", "摄像头", "虹桥镇", "离线"],
			["09:44", "水位", "莘庄镇", "处置中"],
			["09:35", "门磁", "七宝镇", "已恢复"],
			["09:28", "水泵", "浦锦街道", "已恢复"],
		],
	],
};

function ScrollBoardExample({
	variant,
	tick,
	palette,
}: {
	variant: "events" | "alerts";
	tick: number;
	palette: ThemePalette;
}) {
	const [streamIndex, setStreamIndex] = useState(0);
	const [selected, setSelected] = useState<string | null>(null);
	const [waitTime, setWaitTime] = useState(2400);
	const [rowNum, setRowNum] = useState(4);
	const [hoverPause, setHoverPause] = useState(true);
	const [dialogEvent, setDialogEvent] = useState<ScreenDialogEvent | null>(null);
	const [dialogVariant, setDialogVariant] = useState<ScreenDialogVariant>("detail");
	const isAlerts = variant === "alerts";
	const header = isAlerts ? ["时间", "设备", "点位", "状态"] : ["时间", "街镇", "事件", "状态"];
	const data = BOARD_SETS[variant][streamIndex];
	const config = useMemo(
		() => ({
			header,
			data,
			rowNum,
			headerHeight: 26,
			columnWidth: isAlerts ? [64, 54, 102] : [64, 72, 98],
			align: ["center", "left", "left", "center"],
			headerBGC: withAlpha(isAlerts ? palette.amber : palette.sky, 0.32),
			oddRowBGC: withAlpha(palette.ink, 0.2),
			evenRowBGC: withAlpha(palette.ink, 0.42),
			waitTime,
			hoverPause,
		}),
		[header, data, rowNum, isAlerts, palette, waitTime, hoverPause],
	);
	function handleRowClick(event: unknown) {
		const payload = event as { row?: string[] };
		if (!payload.row) return;
		setSelected(payload.row.join(" · "));
		if (!isAlerts) {
			const [time, street, eventName, status] = payload.row;
			setDialogEvent({ time, street, event: eventName, status });
			setDialogVariant("detail");
		}
	}
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					{selected ? `已选：${selected}` : `${isAlerts ? "告警流" : "事件流"} ${streamIndex + 1} · T+${tick}`}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setStreamIndex((value) => (value + 1) % 2)}>
					{isAlerts ? "切换告警流" : "切换事件流"}
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="轮播表参数"
					description="调整轮播间隔、可见行数与悬停暂停"
					onReset={() => {
						setWaitTime(2400);
						setRowNum(4);
						setHoverPause(true);
					}}
				>
					<ConfigSlider
						label="轮播间隔"
						value={waitTime}
						min={1200}
						max={4000}
						step={200}
						unit="ms"
						onChange={setWaitTime}
					/>
					<ConfigSlider label="可见行数" value={rowNum} min={3} max={5} step={1} onChange={setRowNum} />
					<ConfigSwitch label="悬停暂停" checked={hoverPause} onChange={setHoverPause} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title={isAlerts ? "设备告警轮播" : "实时事件流转"} eyebrow="SCROLL BOARD">
				<ScrollBoard config={config} onClick={handleRowClick} />
			</ShowcaseScene>
			{!isAlerts ? (
				<ScreenDialog
					open={Boolean(dialogEvent)}
					event={dialogEvent}
					variant={dialogVariant}
					onVariantChange={setDialogVariant}
					onClose={() => setDialogEvent(null)}
				/>
			) : null}
		</ShowcaseCard>
	);
}

const RANKING_SETS = [
	[
		{ name: "浦锦街道", value: 1268 },
		{ name: "七宝镇", value: 1094 },
		{ name: "莘庄镇", value: 986 },
		{ name: "梅陇镇", value: 921 },
		{ name: "浦江镇", value: 864 },
	],
	[
		{ name: "城运中心", value: 268 },
		{ name: "城管中队", value: 236 },
		{ name: "环卫所", value: 198 },
		{ name: "房管办", value: 164 },
		{ name: "派出所", value: 132 },
	],
];

function ScrollRankingExample({ tick }: { tick: number }) {
	const [scope, setScope] = useState(0);
	const [waitTime, setWaitTime] = useState(2400);
	const [rowNum, setRowNum] = useState(5);
	const [sort, setSort] = useState(true);
	const config = useMemo(
		() => ({
			data: RANKING_SETS[scope].map((item, index) => ({
				...item,
				value: item.value + ((tick + index) % 4) * 3,
			})),
			rowNum,
			unit: "件",
			waitTime,
			sort,
		}),
		[scope, tick, rowNum, waitTime, sort],
	);
	return (
		<ShowcaseCard
			status={
				<>
					<i className="scenario-dot is-ok is-pulse" />
					当前口径：{scope === 0 ? "街镇排名" : "部门响应"} · T+{tick}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setScope((value) => (value + 1) % RANKING_SETS.length)}>切换口径</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="排行参数"
					description="调整轮播间隔、行数与排序"
					onReset={() => {
						setWaitTime(2400);
						setRowNum(5);
						setSort(true);
					}}
				>
					<ConfigSlider
						label="轮播间隔"
						value={waitTime}
						min={1200}
						max={4000}
						step={200}
						unit="ms"
						onChange={setWaitTime}
					/>
					<ConfigSlider label="可见行数" value={rowNum} min={3} max={5} step={1} onChange={setRowNum} />
					<ConfigSwitch label="自动排序" checked={sort} onChange={setSort} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="街镇处置量排名" eyebrow="SCROLL RANKING">
				<ScrollRankingBoard config={config} />
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function LoadingExample({ tick, palette }: { tick: number; palette: ThemePalette }) {
	const [loading, setLoading] = useState(true);
	const [text, setText] = useState("数据同步中...");
	const progress = Math.min(99, 24 + (tick % 5) * 14);
	return (
		<ShowcaseCard
			status={
				<>
					<i className={loading ? "scenario-dot is-warn is-pulse" : "scenario-dot is-ok"} />
					{loading ? `正在同步 ${progress}%` : "同步完成，共 12,846 条"}
				</>
			}
			actions={
				<ShowcaseButton onClick={() => setLoading((value) => !value)}>
					{loading ? "模拟完成" : "重新同步"}
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel title="加载文案" description="调整加载提示文字" onReset={() => setText("数据同步中...")}>
					<ConfigText label="提示文字" value={text} onChange={setText} placeholder="数据同步中..." />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="12345 工单同步" eyebrow="DATA SYNC">
				{loading ? (
					<div className="widget-loading-layout">
						<Loading style={{ color: palette.text }}>{text}</Loading>
						<div className="scenario-bar">
							<i style={{ width: `${progress}%` }} />
						</div>
						<span>正在校验字段与权限 · 已同步 {progress}%</span>
					</div>
				) : (
					<div className="showcase-done-state">
						<i className="scenario-dot is-ok" />
						<strong>同步完成</strong>
						<span>12,846 条数据已写入 · 耗时 1.8s</span>
					</div>
				)}
			</ShowcaseScene>
		</ShowcaseCard>
	);
}

function FullScreenExample({ palette }: { palette: ThemePalette }) {
	const [open, setOpen] = useState(false);
	const [eyebrow, setEyebrow] = useState("FULL SCREEN PREVIEW");
	const [title, setTitle] = useState("城市运行指挥中心");
	const [desc, setDesc] = useState("责任网格 6,654 · 小区 1,495 · 楼栋 71,655");
	useEffect(() => {
		if (!open) return;
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key === "Escape") setOpen(false);
		};
		window.addEventListener("keydown", onKeyDown);
		return () => window.removeEventListener("keydown", onKeyDown);
	}, [open]);
	return (
		<ShowcaseCard
			status={
				<>
					<i className={open ? "scenario-dot is-ok is-pulse" : "scenario-dot"} />
					{open ? "全屏投放中 · 按 Esc 退出" : "视口内预览 · 点击全屏投放"}
				</>
			}
			actions={
				<ShowcaseButton active={open} onClick={() => setOpen((value) => !value)}>
					{open ? "退出全屏" : "全屏投放"}
				</ShowcaseButton>
			}
			config={
				<ShowcaseConfigPanel
					title="全屏内容参数"
					description="调整投放页的标题与说明文字"
					onReset={() => {
						setEyebrow("FULL SCREEN PREVIEW");
						setTitle("城市运行指挥中心");
						setDesc("责任网格 6,654 · 小区 1,495 · 楼栋 71,655");
					}}
				>
					<ConfigText label="顶部英文" value={eyebrow} onChange={setEyebrow} />
					<ConfigText label="主标题" value={title} onChange={setTitle} />
					<ConfigText label="说明文字" value={desc} onChange={setDesc} />
				</ShowcaseConfigPanel>
			}
		>
			<ShowcaseScene title="全屏投放" eyebrow="FULLSCREEN CONTAINER">
				<FullScreenContainer className={open ? "showcase-fullscreen-open" : "showcase-fullscreen-inline"}>
					<div className="showcase-fullscreen-content" style={{ color: palette.text }}>
						{open ? (
							<button type="button" className="showcase-fullscreen-exit" onClick={() => setOpen(false)}>
								退出全屏
							</button>
						) : null}
						<span>{eyebrow}</span>
						<strong>{title}</strong>
						<p>{desc}</p>
					</div>
				</FullScreenContainer>
			</ShowcaseScene>
		</ShowcaseCard>
	);
}
