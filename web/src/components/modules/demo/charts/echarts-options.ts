import {
	alpha,
	baseOption,
	categoryAxis,
	chordOption,
	customGanttOption,
	effectScatterOption,
	grid,
	legend,
	mapFlowOption,
	parallelOption,
	polarBarOption,
	radarOption,
	sankeyOption,
	sunburstOption,
	themeRiverOption,
	tooltip,
	treemapOption,
	valueAxis,
} from "#/components/ui/echart-chart-options";

import type { EChartPalette } from "#/components/ui/echart-palette";
import type { EChartsCoreOption } from "#/components/ui/echarts-core";
import { buildChartsData, CATEGORIES, type ChartsData, HOURS, type RangeKey, rnd, STREETS, WEEKDAYS } from "./data";

export type ChartCategory = "trend" | "distribution" | "relation" | "timeline";

export type ChartSpec = {
	id: string;
	title: string;
	subtitle: string;
	typeLabel: string;
	category: ChartCategory;
	span: 4 | 6 | 8 | 12;
	ariaLabel: string;
	option: EChartsCoreOption;
};

const fmt = new Intl.NumberFormat("zh-CN");

const RANGE_SEED: Record<RangeKey, number> = { "7d": 3, "30d": 11, "60d": 29 };

function areaGradient(color: string) {
	return {
		type: "linear",
		x: 0,
		y: 0,
		x2: 0,
		y2: 1,
		colorStops: [
			{ offset: 0, color: alpha(color, 0.28) },
			{ offset: 1, color: alpha(color, 0.02) },
		],
	};
}

function topFunnelStages(data: ChartsData) {
	const stages = data.waterfall.stages;
	const total = stages[0]?.value ?? 0;
	const out = [{ label: stages[0]?.label ?? "上报总量", value: total }];
	for (const stage of stages.filter((item) => item.kind === "minus")) {
		out.push({ label: stage.label, value: Math.max(0, stage.to) });
	}
	const final = stages.at(-1);
	if (final) out.push({ label: final.label, value: Math.max(0, final.to) });
	return out;
}

function quantile(values: number[], q: number) {
	const sorted = [...values].sort((a, b) => a - b);
	const pos = (sorted.length - 1) * q;
	const base = Math.floor(pos);
	const rest = pos - base;
	return sorted[base + 1] !== undefined ? sorted[base] + rest * (sorted[base + 1] - sorted[base]) : sorted[base];
}

function boxStats(values: number[]): [number, number, number, number, number] {
	return [
		Math.min(...values),
		quantile(values, 0.25),
		quantile(values, 0.5),
		quantile(values, 0.75),
		Math.max(...values),
	];
}

function seededDates(count: number) {
	const end = Date.UTC(2026, 5, 30);
	return Array.from({ length: count }, (_, index) => {
		const date = new Date(end - (count - 1 - index) * 86_400_000);
		return `${date.getUTCMonth() + 1}/${date.getUTCDate()}`;
	});
}

/* ── 01 / 折线图 ─────────────────────────────────────────────────────── */
function lineOption(p: EChartPalette, data: ChartsData, range: RangeKey): EChartsCoreOption {
	const points = data.daily;
	const xData = points.map((point) => point.label);
	const compact = points.length > 30;
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		legend: legend(p, { top: 2, right: 4 }),
		grid: grid(p, { top: 48 }),
		xAxis: categoryAxis(p, xData, {
			boundaryGap: false,
			axisLabel: {
				color: p.inkSoft,
				fontSize: 10,
				hideOverlap: true,
				interval: compact ? Math.ceil(points.length / 7) : "auto",
			},
		}),
		yAxis: valueAxis(p),
		dataZoom: compact
			? [
					{
						type: "inside",
						start: range === "60d" ? 34 : 0,
						end: 100,
						zoomOnMouseWheel: false,
						moveOnMouseWheel: false,
					},
				]
			: undefined,
		series: [
			{
				name: "上报事件",
				type: "line",
				smooth: 0.32,
				showSymbol: false,
				symbol: "circle",
				symbolSize: 6,
				lineStyle: { width: 2.4, color: p.series[0] },
				itemStyle: { color: p.series[0] },
				areaStyle: { color: areaGradient(p.series[0]) },
				emphasis: { focus: "series", scale: 1.4 },
				data: points.map((point) => point.reported),
			},
			{
				name: "按期办结",
				type: "line",
				smooth: 0.32,
				showSymbol: false,
				symbol: "circle",
				symbolSize: 6,
				lineStyle: { width: 2.2, color: p.series[1] },
				itemStyle: { color: p.series[1] },
				areaStyle: { color: areaGradient(p.series[1]) },
				emphasis: { focus: "series", scale: 1.4 },
				data: points.map((point) => point.resolved),
			},
		],
	};
}

/* ── 02 / 分组柱状图 ─────────────────────────────────────────────────── */
function barGroupOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const rows = data.ranking;
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		legend: legend(p, { top: 2, right: 4 }),
		grid: grid(p, { top: 48 }),
		xAxis: categoryAxis(
			p,
			rows.map((row) => row.short),
		),
		yAxis: valueAxis(p),
		series: [
			{
				name: "上报量",
				type: "bar",
				barMaxWidth: 22,
				barGap: "18%",
				itemStyle: { color: p.series[0], borderRadius: [3, 3, 0, 0] },
				emphasis: { focus: "series" },
				data: rows.map((row) => row.total),
			},
			{
				name: "办结量",
				type: "bar",
				barMaxWidth: 22,
				itemStyle: { color: p.series[1], borderRadius: [3, 3, 0, 0] },
				emphasis: { focus: "series" },
				data: rows.map((row) => row.resolved),
			},
		],
	};
}

/* ── 03 / 排名条形图 ─────────────────────────────────────────────────── */
function barRankingOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const rows = data.ranking;
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		grid: { left: 12, right: 52, top: 12, bottom: 12, outerBoundsMode: "same", outerBoundsContain: "axisLabel" },
		xAxis: valueAxis(p, { axisLabel: { show: false }, splitLine: { show: false } }),
		yAxis: {
			type: "category",
			data: rows.map((row) => row.name),
			inverse: true,
			axisLine: { show: false },
			axisTick: { show: false },
			axisLabel: { color: p.inkSoft, fontSize: 11, margin: 10 },
		},
		series: [
			{
				name: "事件量",
				type: "bar",
				barWidth: 16,
				data: rows.map((row, index) => ({
					value: row.total,
					itemStyle: { color: p.series[index % p.series.length], borderRadius: [0, 6, 6, 0] },
				})),
				label: {
					show: true,
					position: "right",
					color: p.ink,
					fontSize: 11,
					fontWeight: 600,
					formatter: (params: { value?: number }) => fmt.format(params.value ?? 0),
				},
				emphasis: { itemStyle: { shadowBlur: 10, shadowColor: alpha(p.ink, 0.18) } },
			},
		],
	};
}

/* ── 04 / 瀑布图 ─────────────────────────────────────────────────────── */
function waterfallOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const stages = data.waterfall.stages;
	const base = stages.map((stage) => (stage.kind === "minus" ? stage.to : 0));
	const delta = stages.map((stage) => ({
		value: stage.kind === "minus" ? Math.abs(stage.value) : stage.value,
		itemStyle: {
			color: stage.kind === "total" ? p.series[0] : stage.kind === "minus" ? p.series[2] : p.success,
			borderRadius: [4, 4, 0, 0],
		},
	}));
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		grid: grid(p, { top: 26, bottom: 32 }),
		xAxis: categoryAxis(
			p,
			stages.map((stage) => stage.label),
		),
		yAxis: valueAxis(p),
		series: [
			{
				name: "基线",
				type: "bar",
				stack: "waterfall",
				silent: true,
				itemStyle: { color: "transparent" },
				tooltip: { show: false },
				data: base,
			},
			{
				name: "变化",
				type: "bar",
				stack: "waterfall",
				barWidth: 26,
				label: {
					show: true,
					position: "top",
					color: p.ink,
					fontSize: 10,
					formatter: (params: { dataIndex?: number }) => {
						const stage = stages[params.dataIndex ?? 0];
						if (!stage) return "";
						return stage.kind === "minus" ? `-${fmt.format(Math.abs(stage.value))}` : fmt.format(stage.value);
					},
				},
				data: delta,
			},
		],
	};
}

/* ── 05 / 极坐标柱状图 ───────────────────────────────────────────────── */

/* ── 06 / 象形柱图 ───────────────────────────────────────────────────── */
function pictorialBarOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const rows = data.ranking;
	const max = Math.max(...rows.map((row) => row.total), 1);
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		grid: grid(p, { top: 26, bottom: 36 }),
		xAxis: categoryAxis(
			p,
			rows.map((row) => row.short),
		),
		yAxis: valueAxis(p, { max: Math.ceil((max * 1.08) / 50) * 50 }),
		series: [
			{
				name: "事件量",
				type: "pictorialBar",
				symbol: "circle",
				symbolRepeat: true,
				symbolSize: [10, 10],
				symbolMargin: 3,
				symbolClip: true,
				symbolBoundingData: max * 1.08,
				symbolPosition: "start",
				data: rows.map((row, index) => ({
					value: row.total,
					itemStyle: { color: p.series[index % p.series.length] },
				})),
				animationDuration: 1100,
				animationDelay: (index: number) => index * 80,
			},
		],
	};
}

/* ── 07 / 环形图 ─────────────────────────────────────────────────────── */
function pieDonutOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		legend: legend(p, { bottom: 0, left: "center" }),
		series: [
			{
				name: "事件构成",
				type: "pie",
				radius: ["50%", "72%"],
				center: ["50%", "43%"],
				avoidLabelOverlap: true,
				itemStyle: { borderColor: p.surface, borderWidth: 3, borderRadius: 5 },
				label: { show: false },
				labelLine: { show: false },
				emphasis: {
					scale: true,
					scaleSize: 6,
					label: { show: true, formatter: "{b}\n{d}%", color: p.ink, fontSize: 11, lineHeight: 15 },
				},
				data: data.composition.map((item, index) => ({
					name: item.name,
					value: item.count,
					itemStyle: { color: p.series[index % p.series.length] },
				})),
			},
		],
	};
}

/* ── 08 / 玫瑰图 ─────────────────────────────────────────────────────── */
function pieRoseOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				name: "事件构成",
				type: "pie",
				roseType: "area",
				radius: ["16%", "66%"],
				center: ["50%", "50%"],
				itemStyle: { borderColor: p.surface, borderWidth: 2, borderRadius: 4 },
				label: { show: true, formatter: "{b}", color: p.inkSoft, fontSize: 10 },
				labelLine: { length: 5, length2: 6, lineStyle: { color: p.line } },
				labelLayout: { hideOverlap: true },
				emphasis: { scale: true, scaleSize: 4 },
				data: data.composition.map((item, index) => ({
					name: item.name,
					value: item.count,
					itemStyle: { color: p.series[index % p.series.length] },
				})),
			},
		],
	};
}

/* ── 09 / 矩形树图 ───────────────────────────────────────────────────── */

/* ── 10 / 旭日图 ─────────────────────────────────────────────────────── */

/* ── 11 / 雷达图 ─────────────────────────────────────────────────────── */

/* ── 12 / 漏斗图 ─────────────────────────────────────────────────────── */
function funnelOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const stages = topFunnelStages(data);
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				name: "处置流转",
				type: "funnel",
				sort: "descending",
				top: 12,
				bottom: 12,
				left: "6%",
				width: "88%",
				minSize: "24%",
				maxSize: "92%",
				gap: 3,
				label: { show: true, position: "inside", formatter: "{b}", color: p.paper, fontSize: 10 },
				labelLine: { show: false },
				itemStyle: { borderColor: p.surface, borderWidth: 2, borderRadius: 4 },
				emphasis: { label: { fontSize: 11, fontWeight: 600 } },
				data: stages.map((stage, index) => ({
					name: stage.label,
					value: stage.value,
					itemStyle: { color: p.series[index % p.series.length] },
				})),
			},
		],
	};
}

/* ── 13 / 仪表盘 ─────────────────────────────────────────────────────── */
function gaugeOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const value = Math.max(0, Math.min(100, data.summary.resolvedRate));
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "gauge",
				center: ["50%", "54%"],
				radius: "84%",
				startAngle: 210,
				endAngle: -30,
				min: 0,
				max: 100,
				progress: { show: true, width: 14, roundCap: true, itemStyle: { color: p.series[0] } },
				axisLine: { roundCap: true, lineStyle: { width: 14, color: [[1, alpha(p.line, 0.75)]] } },
				axisTick: { show: false },
				splitLine: { show: false },
				axisLabel: { show: true, distance: 18, color: p.inkSoft, fontSize: 9 },
				pointer: { show: false },
				anchor: { show: false },
				title: { offsetCenter: [0, "60%"], color: p.inkSoft, fontSize: 11 },
				detail: {
					offsetCenter: [0, "18%"],
					valueAnimation: true,
					color: p.ink,
					fontSize: 30,
					fontWeight: 600,
					formatter: "{value}%",
				},
				data: [{ name: "按期办结率", value }],
			},
		],
	};
}

/* ── 14 / 热力图 ─────────────────────────────────────────────────────── */
function heatmapOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const heatData: Array<[number, number, number]> = [];
	data.heat.forEach((row, dayIndex) => {
		row.forEach((value, hourIndex) => {
			heatData.push([hourIndex, dayIndex, value]);
		});
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		grid: grid(p, { top: 28, bottom: 36, left: 40, right: 16 }),
		xAxis: categoryAxis(p, HOURS, { splitArea: { show: false } }),
		yAxis: categoryAxis(p, WEEKDAYS, { inverse: true }),
		visualMap: {
			type: "continuous",
			show: false,
			min: 0,
			max: data.heatMax,
			inRange: { color: [alpha(p.series[0], 0.08), p.series[0]] },
		},
		series: [
			{
				name: "事件热力",
				type: "heatmap",
				data: heatData,
				itemStyle: { borderColor: p.surface, borderWidth: 2, borderRadius: 3 },
				emphasis: { itemStyle: { shadowBlur: 8, shadowColor: alpha(p.ink, 0.22) } },
			},
		],
	};
}

/* ── 15 / 气泡散点图 ─────────────────────────────────────────────────── */
function scatterOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const avgRate = data.scatter.reduce((sum, point) => sum + point.rate, 0) / data.scatter.length;
	const avgSat = data.scatter.reduce((sum, point) => sum + point.satisfaction, 0) / data.scatter.length;
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		grid: grid(p, { top: 30, bottom: 36, left: 16, right: 22 }),
		xAxis: valueAxis(p, {
			min: "dataMin",
			max: "dataMax",
			name: "办结率",
			nameLocation: "middle",
			nameGap: 24,
			nameTextStyle: { color: p.inkSoft, fontSize: 10 },
		}),
		yAxis: valueAxis(p, {
			min: "dataMin",
			max: "dataMax",
			name: "满意度",
			nameLocation: "middle",
			nameGap: 28,
			nameTextStyle: { color: p.inkSoft, fontSize: 10 },
		}),
		series: [
			{
				name: "街镇表现",
				type: "scatter",
				data: data.scatter.map((point) => ({
					name: point.name,
					value: [point.rate, point.satisfaction, point.total],
				})),
				symbolSize: (value: unknown) => {
					const total = Array.isArray(value) ? Number(value[2]) : 0;
					return 10 + Math.sqrt(Math.max(total, 1)) * 0.52;
				},
				itemStyle: { color: alpha(p.series[0], 0.72), borderColor: p.series[0], borderWidth: 1.5 },
				label: {
					show: true,
					position: "top",
					color: p.inkSoft,
					fontSize: 10,
					formatter: (params: { name?: string }) => params.name ?? "",
				},
				emphasis: { scale: 1.15, itemStyle: { shadowBlur: 12, shadowColor: alpha(p.ink, 0.18) } },
				markLine: {
					silent: true,
					symbol: "none",
					lineStyle: { color: p.line, type: "dashed", width: 1 },
					label: { show: false },
					data: [{ xAxis: avgRate }, { yAxis: avgSat }],
				},
			},
		],
	};
}

/* ── 16 / 涟漪散点图 ─────────────────────────────────────────────────── */

/* ── 17 / 箱线图 ─────────────────────────────────────────────────────── */
function boxplotOption(p: EChartPalette): EChartsCoreOption {
	const categories = STREETS.map((street) => street.short);
	const boxes = STREETS.map((_, index) => {
		const base = 4.6 + (index % 4) * 0.9 + rnd(index + 1, 31) * 1.4;
		const values = Array.from({ length: 60 }, (_, itemIndex) =>
			Math.max(0.5, base + (rnd(itemIndex + 1, index + 5) - 0.45) * 4.2),
		);
		return boxStats(values).map((value) => Number(value.toFixed(2)));
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		grid: grid(p, { top: 26, bottom: 36, left: 18, right: 18 }),
		xAxis: categoryAxis(p, categories, { splitLine: { show: false } }),
		yAxis: valueAxis(p, { name: "小时", nameTextStyle: { color: p.inkSoft, fontSize: 10 } }),
		series: [
			{
				name: "处置时长",
				type: "boxplot",
				data: boxes,
				boxWidth: [18, 34],
				itemStyle: { color: alpha(p.series[0], 0.18), borderColor: p.series[0], borderWidth: 1.6 },
				emphasis: { itemStyle: { borderWidth: 2.5, shadowBlur: 8, shadowColor: alpha(p.ink, 0.16) } },
			},
		],
	};
}

/* ── 18 / K 线图 ─────────────────────────────────────────────────────── */
function candlestickOption(p: EChartPalette, range: RangeKey): EChartsCoreOption {
	const count = range === "7d" ? 14 : range === "30d" ? 24 : 34;
	const dates = seededDates(count);
	const seed = RANGE_SEED[range];
	let close = 118 + seed * 0.8;
	const values = dates.map((_, index) => {
		const open = close;
		const drift = (rnd(index + 2, seed + 11) - 0.48) * 9;
		close = Math.max(70, open + drift);
		const low = Math.min(open, close) - rnd(index + 1, seed + 13) * 4.4;
		const high = Math.max(open, close) + rnd(index + 3, seed + 17) * 4.2;
		return [Number(open.toFixed(1)), Number(close.toFixed(1)), Number(low.toFixed(1)), Number(high.toFixed(1))];
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		grid: grid(p, { top: 24, bottom: 36 }),
		xAxis: categoryAxis(p, dates, { axisLabel: { color: p.inkSoft, fontSize: 9, hideOverlap: true } }),
		yAxis: valueAxis(p, { scale: true }),
		series: [
			{
				name: "工单指数",
				type: "candlestick",
				data: values,
				barWidth: "56%",
				itemStyle: {
					color: p.success,
					color0: p.danger,
					borderColor: p.success,
					borderColor0: p.danger,
				},
				emphasis: { itemStyle: { shadowBlur: 8, shadowColor: alpha(p.ink, 0.18) } },
			},
		],
	};
}

/* ── 19 / 桑基图 ─────────────────────────────────────────────────────── */

/* ── 20 / 和弦图 ─────────────────────────────────────────────────────── */

/* ── 21 / 关系图 ─────────────────────────────────────────────────────── */
function graphOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const nodes = [
		...STREETS.map((street, index) => ({
			name: street.name,
			value: data.ranking.find((row) => row.code === street.code)?.total ?? 0,
			symbolSize: 20 + (index % 3) * 7,
			itemStyle: { color: p.series[index % p.series.length] },
		})),
		...CATEGORIES.map((category, index) => ({
			name: category.name,
			value: data.composition[index]?.count ?? 0,
			symbolSize: 16 + (index % 2) * 5,
			itemStyle: { color: p.series[(index + 4) % p.series.length] },
		})),
	];
	const links: Array<{ source: string; target: string; value: number }> = [];
	STREETS.forEach((street, streetIndex) => {
		CATEGORIES.forEach((category, categoryIndex) => {
			if ((streetIndex + categoryIndex) % 3 === 0) {
				links.push({
					source: street.name,
					target: category.name,
					value: Math.max(
						4,
						Math.round(
							(data.composition[categoryIndex]?.count ?? 20) * (0.06 + rnd(streetIndex + 1, categoryIndex + 4) * 0.08),
						),
					),
				});
			}
		});
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "graph",
				layout: "force",
				roam: true,
				draggable: false,
				left: 20,
				right: 20,
				top: 18,
				bottom: 18,
				force: { repulsion: 170, edgeLength: [48, 96], gravity: 0.12 },
				label: { show: true, position: "right", color: p.inkSoft, fontSize: 10 },
				labelLayout: { hideOverlap: true },
				lineStyle: { color: "source", curveness: 0.18, opacity: 0.35 },
				emphasis: { focus: "adjacency", lineStyle: { width: 2.4, opacity: 0.8 } },
				data: nodes,
				links,
			},
		],
	};
}

/* ── 22 / 树图 ───────────────────────────────────────────────────────── */
function treeOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const root = {
		name: "城市治理",
		itemStyle: { color: p.series[0] },
		children: [
			{
				name: "网格来源",
				children: STREETS.slice(0, 3).map((street, index) => ({
					name: street.short,
					value: data.ranking.find((row) => row.code === street.code)?.total ?? 0,
					itemStyle: { color: p.series[(index + 1) % p.series.length] },
				})),
			},
			{
				name: "诉求来源",
				children: CATEGORIES.slice(0, 3).map((category, index) => ({
					name: category.name,
					value: data.composition[index]?.count ?? 0,
					itemStyle: { color: p.series[(index + 4) % p.series.length] },
				})),
			},
		],
	};
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "tree",
				data: [root],
				left: 14,
				right: 74,
				top: 16,
				bottom: 16,
				orient: "LR",
				symbol: "circle",
				symbolSize: 8,
				expandAndCollapse: false,
				initialTreeDepth: -1,
				itemStyle: { borderWidth: 0 },
				lineStyle: { color: alpha(p.line, 0.9), width: 1.4, curveness: 0.5 },
				label: { position: "right", color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
				leaves: { label: { position: "right", alignItems: "left", color: p.inkSoft, fontSize: 10 } },
				emphasis: { focus: "descendant" },
				animationDuration: 1050,
			},
		],
	};
}

/* ── 23 / 平行坐标 ───────────────────────────────────────────────────── */

/* ── 24 / 地图流向 ───────────────────────────────────────────────────── */

/* ── 25 / 主题河流图 ─────────────────────────────────────────────────── */

/* ── 26 / 日历热力图 ─────────────────────────────────────────────────── */
function calendarOption(p: EChartPalette, data: ChartsData): EChartsCoreOption {
	const start = Date.UTC(2025, 4, 1);
	const cells: Array<[string, number]> = [];
	for (let index = 0; index < 92; index++) {
		const date = new Date(start + index * 86_400_000);
		const label = `${date.getUTCFullYear()}-${String(date.getUTCMonth() + 1).padStart(2, "0")}-${String(date.getUTCDate()).padStart(2, "0")}`;
		const wave = 0.7 + 0.35 * Math.sin(index / 5.2) + rnd(index + 1, 7) * 0.25;
		cells.push([label, Math.round((data.summary.total / 52) * wave)]);
	}
	const max = Math.max(...cells.map((cell) => cell[1]), 1);
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		visualMap: {
			type: "continuous",
			show: false,
			min: 0,
			max,
			inRange: { color: [alpha(p.series[0], 0.08), p.series[0]] },
		},
		calendar: {
			range: ["2025-05-01", "2025-07-31"],
			top: 46,
			left: 28,
			right: 16,
			bottom: 16,
			cellSize: ["auto", 16],
			splitLine: { show: false },
			itemStyle: { borderWidth: 2, borderColor: p.surface, color: alpha(p.line, 0.35) },
			dayLabel: { color: p.inkSoft, fontSize: 9, nameMap: "ZH" },
			monthLabel: { color: p.inkSoft, fontSize: 10, nameMap: "ZH" },
			yearLabel: { show: false },
		},
		series: [
			{
				type: "heatmap",
				coordinateSystem: "calendar",
				data: cells,
				itemStyle: { borderWidth: 2, borderColor: p.surface, borderRadius: 3 },
				emphasis: { itemStyle: { shadowBlur: 8, shadowColor: alpha(p.ink, 0.22) } },
			},
		],
	};
}

/* ── 27 / 自定义系列 · 甘特条 ────────────────────────────────────────── */

export function buildChartSpecs(palette: EChartPalette, range: RangeKey): ChartSpec[] {
	const data = buildChartsData(range, null);
	return [
		{
			id: "line",
			title: "事件上报与办结趋势",
			subtitle: "多序列折线 + 面积渐变;区间较长时可滚轮缩放。",
			typeLabel: "Line",
			category: "trend",
			span: 8,
			ariaLabel: "近 N 天事件上报与按期办结趋势折线图",
			option: lineOption(palette, data, range),
		},
		{
			id: "bar-group",
			title: "街镇上报与办结对比",
			subtitle: "分组柱状图,图例可切换序列。",
			typeLabel: "Bar",
			category: "trend",
			span: 4,
			ariaLabel: "街镇事件上报量与办结量分组柱状图",
			option: barGroupOption(palette, data),
		},
		{
			id: "bar-ranking",
			title: "街镇事件量排名",
			subtitle: "横向条形图,数值标签直接落在条端。",
			typeLabel: "Bar",
			category: "trend",
			span: 4,
			ariaLabel: "街镇事件量横向排名条形图",
			option: barRankingOption(palette, data),
		},
		{
			id: "waterfall",
			title: "事件处置瀑布",
			subtitle: "瀑布图展示上报总量到归档办结的逐级扣减。",
			typeLabel: "Waterfall",
			category: "trend",
			span: 4,
			ariaLabel: "事件处置流转瀑布图",
			option: waterfallOption(palette, data),
		},
		{
			id: "polar-bar",
			title: "月度事件节律",
			subtitle: "极坐标柱状图,圆环角度表示月份、半径表示事件量。",
			typeLabel: "Polar Bar",
			category: "trend",
			span: 4,
			ariaLabel: "十二个月事件量极坐标柱状图",
			option: polarBarOption(palette, RANGE_SEED[range]),
		},
		{
			id: "pictorial-bar",
			title: "象形柱阵",
			subtitle: "象形柱图把数量拆成等距圆点,读起来像像素柱阵。",
			typeLabel: "Pictorial Bar",
			category: "trend",
			span: 4,
			ariaLabel: "街镇事件量象形圆点柱状图",
			option: pictorialBarOption(palette, data),
		},
		{
			id: "pie-donut",
			title: "事件类型构成",
			subtitle: "环形图;悬停显示百分比与分类名。",
			typeLabel: "Pie",
			category: "distribution",
			span: 4,
			ariaLabel: "事件类型构成环形图",
			option: pieDonutOption(palette, data),
		},
		{
			id: "pie-rose",
			title: "分类占比玫瑰图",
			subtitle: "南丁格尔玫瑰图,用半径表达占比差异。",
			typeLabel: "Pie",
			category: "distribution",
			span: 4,
			ariaLabel: "事件分类占比玫瑰图",
			option: pieRoseOption(palette, data),
		},
		{
			id: "treemap",
			title: "分类与街镇矩形树图",
			subtitle: "矩形树图在一张图里同时呈现分类体量与街镇分布。",
			typeLabel: "Treemap",
			category: "distribution",
			span: 4,
			ariaLabel: "事件分类与街镇矩形树图",
			option: treemapOption(palette, data),
		},
		{
			id: "sunburst",
			title: "分类层级旭日图",
			subtitle: "旭日图从内圈分类向外圈街镇逐层展开。",
			typeLabel: "Sunburst",
			category: "distribution",
			span: 4,
			ariaLabel: "事件分类与街镇层级旭日图",
			option: sunburstOption(palette, data),
		},
		{
			id: "radar",
			title: "街镇效能雷达",
			subtitle: "雷达图比较两个街镇在五个维度的表现。",
			typeLabel: "Radar",
			category: "distribution",
			span: 4,
			ariaLabel: "街镇事件处置效能五维雷达图",
			option: radarOption(palette, data),
		},
		{
			id: "funnel",
			title: "事件流转漏斗",
			subtitle: "漏斗图按流转顺序展示逐级留存。",
			typeLabel: "Funnel",
			category: "distribution",
			span: 4,
			ariaLabel: "事件处置流程漏斗图",
			option: funnelOption(palette, data),
		},
		{
			id: "gauge",
			title: "按期办结率",
			subtitle: "仪表盘展示当前口径下的核心达成率。",
			typeLabel: "Gauge",
			category: "distribution",
			span: 4,
			ariaLabel: "按期办结率仪表盘",
			option: gaugeOption(palette, data),
		},
		{
			id: "heatmap",
			title: "星期与时段热力分布",
			subtitle: "热力图定位一周内的事件高峰时段。",
			typeLabel: "Heatmap",
			category: "distribution",
			span: 8,
			ariaLabel: "星期与时段事件热力图",
			option: heatmapOption(palette, data),
		},
		{
			id: "scatter",
			title: "办结率与满意度相关",
			subtitle: "气泡散点图:气泡越大表示事件量越高。",
			typeLabel: "Scatter",
			category: "distribution",
			span: 4,
			ariaLabel: "街镇办结率与满意度气泡散点图",
			option: scatterOption(palette, data),
		},
		{
			id: "effect-scatter",
			title: "高频事件点位",
			subtitle: "涟漪散点图突出事件最集中的时段与星期。",
			typeLabel: "EffectScatter",
			category: "distribution",
			span: 4,
			ariaLabel: "高频事件时段涟漪散点图",
			option: effectScatterOption(palette, data),
		},
		{
			id: "boxplot",
			title: "街镇处置时长分布",
			subtitle: "箱线图显示中位数、四分位与上下须。",
			typeLabel: "Boxplot",
			category: "distribution",
			span: 4,
			ariaLabel: "街镇处置时长箱线图",
			option: boxplotOption(palette),
		},
		{
			id: "candlestick",
			title: "工单指数周度 K 线",
			subtitle: "K 线图模拟每日开高低收,区间切换联动。",
			typeLabel: "Candlestick",
			category: "distribution",
			span: 4,
			ariaLabel: "工单指数 K 线图",
			option: candlestickOption(palette, range),
		},
		{
			id: "sankey",
			title: "来源到归口的流转",
			subtitle: "桑基图展示来源、事件分类与处置去向的三段流向。",
			typeLabel: "Sankey",
			category: "relation",
			span: 6,
			ariaLabel: "事件来源到处置去向桑基图",
			option: sankeyOption(palette, data),
		},
		{
			id: "chord",
			title: "事件类型协同关系",
			subtitle: "和弦图表达分类之间的交叉关联强度。",
			typeLabel: "Chord",
			category: "relation",
			span: 6,
			ariaLabel: "事件类型之间协同关系和弦图",
			option: chordOption(palette, data),
		},
		{
			id: "graph",
			title: "街镇与事件关系网络",
			subtitle: "力导向关系图;可拖拽画布并悬停聚焦邻居。",
			typeLabel: "Graph",
			category: "relation",
			span: 6,
			ariaLabel: "街镇与事件分类关系网络图",
			option: graphOption(palette, data),
		},
		{
			id: "tree",
			title: "城市治理分类树",
			subtitle: "树图从左到右展开来源与分类层级。",
			typeLabel: "Tree",
			category: "relation",
			span: 6,
			ariaLabel: "城市治理分类树图",
			option: treeOption(palette, data),
		},
		{
			id: "parallel",
			title: "街镇多维效能平行坐标",
			subtitle: "平行坐标图把五个效能维度并排对比。",
			typeLabel: "Parallel",
			category: "relation",
			span: 6,
			ariaLabel: "街镇多维效能平行坐标图",
			option: parallelOption(palette, data),
		},
		{
			id: "map-flow",
			title: "街镇分布与事件流向",
			subtitle: "地图 + 涟漪散点 + 流向线,示意街镇范围与流转方向。",
			typeLabel: "Map / Lines",
			category: "relation",
			span: 6,
			ariaLabel: "街镇分布与事件流向地图",
			option: mapFlowOption(palette, data),
		},
		{
			id: "theme-river",
			title: "事件主题河流图",
			subtitle: "主题河流图按月份连续展示五类事件的此消彼长。",
			typeLabel: "ThemeRiver",
			category: "timeline",
			span: 8,
			ariaLabel: "事件分类月度变化主题河流图",
			option: themeRiverOption(palette, data, RANGE_SEED[range]),
		},
		{
			id: "calendar",
			title: "季度事件日历热力",
			subtitle: "日历热力图把每日事件量落在日期网格上。",
			typeLabel: "Calendar",
			category: "timeline",
			span: 4,
			ariaLabel: "季度每日事件量日历热力图",
			option: calendarOption(palette, data),
		},
		{
			id: "custom-gantt",
			title: "工单处置甘特条",
			subtitle: "自定义系列绘制胶囊进度条,模拟各街镇处置窗口。",
			typeLabel: "Custom",
			category: "timeline",
			span: 8,
			ariaLabel: "街镇工单处置窗口甘特条图",
			option: customGanttOption(palette, data),
		},
	];
}
