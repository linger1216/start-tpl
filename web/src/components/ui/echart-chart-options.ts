import { type EChartPalette, withAlpha } from "./echart-palette";
import { type EChartsCoreOption, echarts } from "./echarts-core";

/**
 * Demo 图表页与 DataV 大屏共用的 ECharts option 构建器。
 *
 * 只依赖最小数据结构 `EChartSharedData`,不依赖 Demo 的数据模块 ——
 * 图表页和大屏面板各自传入自己的数据源,样式/动画/tooltip 口径保持一致。
 */
export type EChartStreetMetric = {
	code?: string;
	name: string;
	short: string;
	total: number;
	resolved?: number;
	rate?: number;
};

export type EChartCategoryMetric = {
	key?: string;
	name: string;
	count: number;
	pct?: number;
};

export type EChartSharedData = {
	ranking: readonly EChartStreetMetric[];
	composition: readonly EChartCategoryMetric[];
	heat: readonly (readonly number[])[];
};

const DEFAULT_HOURS = Array.from({ length: 12 }, (_, index) => `${String(8 + index).padStart(2, "0")}:00`);
const DEFAULT_WEEKDAYS = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];

function rnd(i: number, k: number) {
	return Math.abs(((i * 73856093) ^ (k * 19349663)) % 1000) / 1000;
}

export function alpha(color: string, opacity: number) {
	return withAlpha(color, opacity);
}

export function baseOption(p: EChartPalette): EChartsCoreOption {
	return {
		color: p.series,
		backgroundColor: "transparent",
		animation: true,
		animationDuration: 920,
		animationEasing: "cubicOut",
		animationDurationUpdate: 460,
		animationEasingUpdate: "cubicInOut",
		textStyle: { fontFamily: p.fontFamily, color: p.inkSoft },
		aria: { enabled: true },
	};
}

export function tooltip(p: EChartPalette, trigger: "axis" | "item" = "axis"): EChartsCoreOption["tooltip"] {
	return {
		trigger,
		confine: true,
		backgroundColor: p.surface,
		borderColor: p.line,
		borderWidth: 1,
		padding: [9, 12],
		textStyle: { color: p.ink, fontSize: 12, fontFamily: p.fontFamily },
		extraCssText: "border-radius:10px;box-shadow:var(--shadow-card);",
	};
}

export function legend(p: EChartPalette, extra: Record<string, unknown> = {}) {
	return {
		type: "scroll",
		itemWidth: 8,
		itemHeight: 8,
		itemGap: 12,
		textStyle: { color: p.inkSoft, fontSize: 11, fontFamily: p.fontFamily },
		pageIconColor: p.inkSoft,
		pageIconInactiveColor: p.line,
		pageTextStyle: { color: p.inkSoft, fontSize: 10 },
		...extra,
	};
}

export function grid(p: EChartPalette, extra: Record<string, unknown> = {}) {
	return {
		left: 14,
		right: 16,
		top: 52,
		bottom: 30,
		outerBoundsMode: "same",
		outerBoundsContain: "axisLabel",
		...extra,
		splitLine: { show: false },
		...({ borderColor: p.line } as Record<string, unknown>),
	};
}

export function categoryAxis(p: EChartPalette, data: readonly string[], extra: Record<string, unknown> = {}) {
	return {
		type: "category",
		data,
		axisLine: { lineStyle: { color: p.line } },
		axisTick: { show: false },
		axisLabel: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily, hideOverlap: true },
		splitLine: { show: false },
		...extra,
	};
}

export function valueAxis(p: EChartPalette, extra: Record<string, unknown> = {}) {
	return {
		type: "value",
		axisLine: { show: false },
		axisTick: { show: false },
		axisLabel: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
		splitLine: { lineStyle: { color: alpha(p.line, 0.62), type: "dashed" } },
		...extra,
	};
}

const GEO_CENTROIDS: Record<string, [number, number]> = {
	qibao: [34, 40],
	hongqiao: [84, 32],
	pujin: [128, 35],
	xinzhuang: [38, 72],
	meilong: [92, 66],
	pujiang: [132, 68],
};

const DEMO_GEOJSON = {
	type: "FeatureCollection",
	features: [
		{
			type: "Feature",
			properties: { name: "七宝镇" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[6, 30],
						[58, 24],
						[64, 48],
						[12, 56],
						[6, 30],
					],
				],
			},
		},
		{
			type: "Feature",
			properties: { name: "虹桥镇" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[60, 22],
						[102, 16],
						[110, 44],
						[66, 46],
						[60, 22],
					],
				],
			},
		},
		{
			type: "Feature",
			properties: { name: "浦锦街道" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[104, 14],
						[150, 24],
						[146, 56],
						[112, 44],
						[104, 14],
					],
				],
			},
		},
		{
			type: "Feature",
			properties: { name: "莘庄镇" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[4, 58],
						[64, 50],
						[72, 82],
						[18, 92],
						[4, 58],
					],
				],
			},
		},
		{
			type: "Feature",
			properties: { name: "梅陇镇" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[66, 48],
						[110, 46],
						[120, 78],
						[74, 80],
						[66, 48],
					],
				],
			},
		},
		{
			type: "Feature",
			properties: { name: "浦江镇" },
			geometry: {
				type: "Polygon",
				coordinates: [
					[
						[112, 46],
						[146, 58],
						[152, 86],
						[122, 76],
						[112, 46],
					],
				],
			},
		},
	],
};

echarts.registerMap("demo-streets", DEMO_GEOJSON as never);

function monthsOfYear() {
	return ["1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"];
}

function treeChildren(composition: readonly EChartCategoryMetric[], ranking: readonly EChartStreetMetric[]) {
	return composition.map((item, index) => {
		const ratios = [
			Math.max(1, Math.round(item.count * (0.34 + (index % 3) * 0.04))),
			Math.max(1, Math.round(item.count * (0.27 + ((index + 1) % 3) * 0.03))),
		];
		ratios.push(Math.max(1, item.count - ratios[0] - ratios[1]));
		const children = ratios.map((value, childIndex) => ({
			name: ranking[childIndex]?.short ?? `分组 ${childIndex + 1}`,
			value,
		}));
		const total = children.reduce((sum, child) => sum + child.value, 0);
		return { name: item.name, value: total, children };
	});
}

export function polarBarOption(p: EChartPalette, seed: number): EChartsCoreOption {
	const months = monthsOfYear();
	const values = months.map((_, index) =>
		Math.round(46 + Math.sin((index + seed) / 2.3) * 22 + rnd(index + 4, seed) * 26),
	);
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		polar: { radius: ["22%", "76%"] },
		angleAxis: {
			type: "category",
			data: months,
			startAngle: 105,
			axisLine: { lineStyle: { color: p.line } },
			axisTick: { show: false },
			axisLabel: { color: p.inkSoft, fontSize: 9 },
			splitLine: { lineStyle: { color: alpha(p.line, 0.55) } },
		},
		radiusAxis: {
			axisLine: { show: false },
			axisTick: { show: false },
			axisLabel: { color: p.inkSoft, fontSize: 9 },
			splitLine: { lineStyle: { color: alpha(p.line, 0.55) } },
		},
		series: [
			{
				name: "月度事件",
				type: "bar",
				coordinateSystem: "polar",
				roundCap: true,
				data: values.map((value, index) => ({
					value,
					itemStyle: {
						color: index === seed % 12 ? p.series[2] : p.series[0],
						borderRadius: 4,
					},
				})),
				emphasis: { itemStyle: { shadowBlur: 8, shadowColor: alpha(p.ink, 0.2) } },
			},
		],
	};
}

export function treemapOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "treemap",
				roam: false,
				nodeClick: false,
				breadcrumb: { show: false },
				width: "100%",
				height: "100%",
				top: 4,
				bottom: 4,
				left: 4,
				right: 4,
				itemStyle: { borderColor: p.surface, borderWidth: 2, gapWidth: 2, borderRadius: 4 },
				label: { show: true, fontSize: 9, color: p.paper, formatter: "{b}\n{c}" },
				labelLayout: { hideOverlap: true },
				upperLabel: { show: false },
				levels: [
					{ itemStyle: { borderWidth: 0, gapWidth: 3 } },
					{ itemStyle: { borderWidth: 2, gapWidth: 2, borderColor: p.surface } },
				],
				data: treeChildren(data.composition, data.ranking).map((item, index) => ({
					...item,
					itemStyle: { color: p.series[index % p.series.length] },
				})),
			},
		],
	};
}

export function sunburstOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "sunburst",
				radius: ["10%", "82%"],
				center: ["50%", "50%"],
				itemStyle: { borderColor: p.surface, borderWidth: 2, borderRadius: 3 },
				label: { show: true, fontSize: 9, color: p.ink, minAngle: 8 },
				labelLayout: { hideOverlap: true },
				data: treeChildren(data.composition, data.ranking),
				levels: [
					{},
					{ r0: "10%", r: "44%", label: { rotate: 0, fontSize: 9, color: p.paper }, itemStyle: { borderWidth: 3 } },
					{ r0: "46%", r: "82%", label: { show: false } },
				],
			},
		],
	};
}

export function radarOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const rows = data.ranking;
	const top = rows.slice(0, 2);
	const dimensions = ["响应速度", "按期办结", "群众满意", "归档闭环", "协同效率"];
	const profile = (offset: number) =>
		dimensions.map((_, index) => Number((72 + rnd(index + offset, 17) * 26).toFixed(1)));
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		legend: legend(p, { bottom: 0, left: "center" }),
		radar: {
			center: ["50%", "46%"],
			radius: "62%",
			splitNumber: 4,
			axisName: { color: p.inkSoft, fontSize: 10 },
			splitLine: { lineStyle: { color: alpha(p.line, 0.8) } },
			splitArea: { areaStyle: { color: ["transparent"] } },
			axisLine: { lineStyle: { color: alpha(p.line, 0.8) } },
			indicator: dimensions.map((name) => ({ name, max: 100 })),
		},
		series: [
			{
				type: "radar",
				symbol: "circle",
				symbolSize: 4,
				lineStyle: { width: 2 },
				data: top.map((row, index) => ({
					name: row.name,
					value: profile(index * 9 + 3),
					areaStyle: { color: alpha(p.series[index], 0.18) },
					itemStyle: { color: p.series[index] },
					lineStyle: { color: p.series[index], width: 2 },
				})),
			},
		],
	};
}

export function effectScatterOption(
	p: EChartPalette,
	data: EChartSharedData,
	xLabels: readonly string[] = DEFAULT_HOURS,
	yLabels: readonly string[] = DEFAULT_WEEKDAYS,
): EChartsCoreOption {
	const points: Array<{ value: [number, number, number] }> = [];
	data.heat
		.flatMap((row, dayIndex) => row.map((value, hourIndex) => ({ value, dayIndex, hourIndex })))
		.sort((a, b) => b.value - a.value)
		.slice(0, 14)
		.forEach((cell) => {
			points.push({ value: [cell.hourIndex, cell.dayIndex, cell.value] });
		});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		grid: grid(p, { top: 24, bottom: 36 }),
		xAxis: categoryAxis(p, xLabels),
		yAxis: categoryAxis(p, yLabels, { inverse: true }),
		series: [
			{
				name: "高频事件点",
				type: "effectScatter",
				data: points,
				symbolSize: (value: unknown) => {
					const weight = Array.isArray(value) ? Number(value[2]) : 0;
					return 7 + Math.min(18, Math.sqrt(Math.max(weight, 1)) * 2.1);
				},
				rippleEffect: { brushType: "stroke", scale: 3.2, period: 4.2 },
				itemStyle: { color: p.series[2] },
				emphasis: { scale: 1.25 },
			},
		],
	};
}

export function sankeyOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const sources = ["巡查上报", "12345 热线", "视频识别"].map((name, index) => ({
		name,
		itemStyle: { color: p.series[index] },
	}));
	const categories = data.composition.map((item, index) => ({
		name: item.name,
		itemStyle: { color: p.series[(index + 2) % p.series.length] },
	}));
	const outcomes = [
		{ name: "属地处置", itemStyle: { color: p.series[5] } },
		{ name: "委办协办", itemStyle: { color: p.series[6] } },
		{ name: "归档办结", itemStyle: { color: p.series[7] } },
	];
	const links: Array<{ source: string; target: string; value: number }> = [];
	const shares = [0.38, 0.33, 0.29];
	data.composition.forEach((category, index) => {
		const total = category.count;
		sources.forEach((source, sourceIndex) => {
			links.push({
				source: source.name,
				target: category.name,
				value: Math.max(1, Math.round(total * shares[sourceIndex] * (0.8 + rnd(index + 1, sourceIndex + 2) * 0.35))),
			});
		});
		const outShares = [0.44, 0.32, 0.24];
		outcomes.forEach((outcome, outcomeIndex) => {
			links.push({
				source: category.name,
				target: outcome.name,
				value: Math.max(1, Math.round(total * outShares[outcomeIndex])),
			});
		});
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "sankey",
				left: 12,
				right: 84,
				top: 12,
				bottom: 12,
				nodeWidth: 12,
				nodeGap: 12,
				draggable: false,
				emphasis: { focus: "adjacency" },
				lineStyle: { color: "gradient", curveness: 0.48, opacity: 0.28 },
				label: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
				itemStyle: { borderWidth: 0 },
				data: [...sources, ...categories, ...outcomes],
				links,
			},
		],
	};
}

export function chordOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const names = data.composition.map((item) => item.name);
	const nodes = data.composition.map((item, index) => ({
		name: item.name,
		value: item.count,
		itemStyle: { color: p.series[index % p.series.length] },
	}));
	const links: Array<{ source: string; target: string; value: number }> = [];
	names.forEach((source, sourceIndex) => {
		names.forEach((target, targetIndex) => {
			if (sourceIndex === targetIndex) return;
			const value = Math.round(
				data.composition[targetIndex].count * (0.26 + rnd(sourceIndex + 1, targetIndex + 5) * 0.22),
			);
			if (value > 0) links.push({ source, target, value });
		});
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		series: [
			{
				type: "chord",
				radius: ["58%", "72%"],
				center: ["50%", "50%"],
				padAngle: 1,
				itemStyle: { borderColor: p.surface, borderWidth: 2, borderRadius: 4 },
				label: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
				lineStyle: { color: "source", opacity: 0.32, curveness: 0.5 },
				emphasis: { focus: "adjacency", lineStyle: { opacity: 0.72 } },
				data: nodes,
				links,
			},
		],
	};
}

export function parallelOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const dims = ["响应速度", "按期办结", "群众满意", "归档闭环", "协同效率"];
	const rows = data.ranking.map((row, index) => ({
		name: row.name,
		value: dims.map((_, dimIndex) => Number((62 + rnd(index * 5 + dimIndex + 1, 19) * 36).toFixed(1))),
		lineStyle: { color: p.series[index % p.series.length] },
	}));
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		parallel: { left: 36, right: 36, top: 54, bottom: 24 },
		parallelAxis: dims.map((name, dim) => ({
			dim,
			name,
			type: "value",
			min: 50,
			max: 100,
			nameTextStyle: { color: p.inkSoft, fontSize: 10 },
			axisLine: { lineStyle: { color: p.line } },
			axisTick: { show: false },
			axisLabel: { color: p.inkSoft, fontSize: 9, show: dim === 0 || dim === dims.length - 1 },
			splitLine: { show: false },
		})),
		series: [
			{
				type: "parallel",
				smooth: true,
				lineStyle: { width: 1.5, opacity: 0.38 },
				emphasis: { lineStyle: { width: 3, opacity: 0.95 } },
				data: rows,
			},
		],
	};
}

export type EChartRipplePoint = {
	id?: string;
	label: string;
	x: number;
	y: number;
	size?: number;
	color?: string;
	group?: string;
};

export type EChartRippleScatterConfig = {
	xName?: string;
	yName?: string;
	domainX?: [number, number];
	domainY?: [number, number];
	xInterval?: number;
	yInterval?: number;
	accent?: string;
	colors?: readonly string[];
	formatX?: (value: number) => string;
	formatY?: (value: number) => string;
	sizeName?: string;
	formatSize?: (value: number) => string;
	showLabels?: boolean;
};

function escapeHtml(value: string) {
	return value.replace(/[&<>"']/g, (char) => {
		switch (char) {
			case "&":
				return "&amp;";
			case "<":
				return "&lt;";
			case ">":
				return "&gt;";
			case '"':
				return "&quot;";
			default:
				return "&#39;";
		}
	});
}

/** 通用涟漪散点 option —— 大屏 ScatterChart 的 effect 模式与 Demo 共用同一套坐标轴/提示口径。 */
export function scatterRippleOption(
	p: EChartPalette,
	points: readonly EChartRipplePoint[],
	config: EChartRippleScatterConfig = {},
): EChartsCoreOption {
	const valid = points.filter((point) => Number.isFinite(point.x) && Number.isFinite(point.y));
	const sizes = valid.map((point) => point.size ?? point.y);
	const minSize = Math.min(...sizes);
	const maxSize = Math.max(...sizes);
	const spanSize = maxSize - minSize || 1;
	const groups = [...new Set(valid.map((point) => point.group).filter(Boolean) as string[])];
	const baseColor = config.accent ?? p.series[0] ?? p.primary;
	const swatches = config.colors?.length ? config.colors : p.series;
	const colorOf = (point: EChartRipplePoint) => {
		if (point.color) return point.color;
		if (point.group && groups.length) {
			return swatches[groups.indexOf(point.group) % swatches.length] ?? baseColor;
		}
		return baseColor;
	};
	const formatX = (value: number) => config.formatX?.(value) ?? fmtNumber(value);
	const formatY = (value: number) => config.formatY?.(value) ?? fmtNumber(value);
	const formatSize = (value: number) => config.formatSize?.(value) ?? fmtNumber(value);
	const xMin = config.domainX?.[0] ?? (valid.length ? Math.min(...valid.map((point) => point.x)) : 0);
	const xMax = config.domainX?.[1] ?? (valid.length ? Math.max(...valid.map((point) => point.x)) : 1);
	const yMin = config.domainY?.[0] ?? (valid.length ? Math.min(...valid.map((point) => point.y)) : 0);
	const yMax = config.domainY?.[1] ?? (valid.length ? Math.max(...valid.map((point) => point.y)) : 1);
	const radiusOf = (point: EChartRipplePoint) => {
		const value = point.size ?? point.y;
		const ratio = maxSize === minSize ? 0.5 : (value - minSize) / spanSize;
		return 7 + ratio * 11;
	};
	return {
		...baseOption(p),
		tooltip: {
			...(tooltip(p, "item") as Record<string, unknown>),
			formatter: (params: unknown) => {
				const item = params as { data?: { name?: string; value?: [number, number, number, number] } };
				const value = item.data?.value;
				if (!value) return "";
				const rows = [
					{ label: config.xName ?? "X", value: formatX(Number(value[0])) },
					{ label: config.yName ?? "Y", value: formatY(Number(value[1])) },
					{ label: config.sizeName ?? "规模", value: formatSize(Number(value[2])) },
				];
				return (
					`<div style="font-weight:600;margin-bottom:4px">${escapeHtml(item.data?.name ?? "")}</div>` +
					rows
						.map(
							(row) =>
								`<div style="display:flex;align-items:center;justify-content:space-between;gap:16px"><span style="color:${p.inkSoft}">${escapeHtml(row.label)}</span><span style="font-variant-numeric:tabular-nums">${escapeHtml(row.value)}</span></div>`,
						)
						.join("")
				);
			},
		},
		grid: grid(p, {
			top: config.yName ? 34 : 24,
			bottom: config.xName ? 40 : 30,
			left: config.yName ? 42 : 18,
			right: 16,
		}),
		xAxis: valueAxis(p, {
			min: xMin,
			max: xMax,
			interval: config.xInterval,
			name: config.xName,
			nameLocation: "middle",
			nameGap: 24,
			nameTextStyle: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
			axisLine: { lineStyle: { color: p.line } },
			axisLabel: {
				color: p.inkSoft,
				fontSize: 10,
				fontFamily: p.fontFamily,
				hideOverlap: true,
				formatter: config.formatX ? (value: number) => config.formatX?.(Number(value)) ?? "" : undefined,
			},
			splitLine: { show: false },
		}),
		yAxis: valueAxis(p, {
			min: yMin,
			max: yMax,
			interval: config.yInterval,
			name: config.yName,
			nameLocation: "middle",
			nameGap: 30,
			nameTextStyle: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
			axisLine: { show: false },
			axisLabel: {
				color: p.inkSoft,
				fontSize: 10,
				fontFamily: p.fontFamily,
				hideOverlap: true,
				formatter: config.formatY ? (value: number) => config.formatY?.(Number(value)) ?? "" : undefined,
			},
		}),
		series: [
			{
				name: "高频事件点",
				type: "effectScatter",
				data: valid.map((point) => ({
					name: point.label,
					value: [point.x, point.y, point.size ?? point.y, radiusOf(point)],
					itemStyle: { color: colorOf(point) },
				})),
				symbolSize: (value: unknown) => (Array.isArray(value) ? Number(value[3]) : 10),
				rippleEffect: { brushType: "stroke", scale: 3.1, period: 4.4 },
				label: config.showLabels
					? {
							show: true,
							position: "top",
							color: p.inkSoft,
							fontSize: 9,
							formatter: (params: { name?: string }) => params.name ?? "",
						}
					: { show: false },
				emphasis: { scale: 1.22, itemStyle: { shadowBlur: 10, shadowColor: alpha(p.ink, 0.22) } },
			},
		],
	};
}

function fmtNumber(value: number) {
	return new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 1 }).format(value);
}

export function themeRiverOption(p: EChartPalette, data: EChartSharedData, seed: number): EChartsCoreOption {
	const months = monthsOfYear();
	const riverData: Array<[string, number, string]> = [];
	data.composition.forEach((category, categoryIndex) => {
		const base = data.composition[categoryIndex]?.count ?? 20;
		months.forEach((_, monthIndex) => {
			const wave = 0.76 + 0.3 * Math.sin((monthIndex + categoryIndex * 1.7 + seed) / 2.4);
			const value = Math.max(4, Math.round((base / 4) * wave));
			riverData.push([`2026-${String(monthIndex + 1).padStart(2, "0")}-01`, value, category.name]);
		});
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "axis"),
		legend: legend(p, {
			type: "plain",
			top: 0,
			left: "center",
			itemGap: 6,
			textStyle: { color: p.inkSoft, fontSize: 10, fontFamily: p.fontFamily },
		}),
		singleAxis: {
			top: 42,
			bottom: 30,
			left: 32,
			right: 24,
			type: "time",
			axisLine: { lineStyle: { color: p.line } },
			axisTick: { show: false },
			axisLabel: { color: p.inkSoft, fontSize: 9 },
			splitLine: { lineStyle: { color: alpha(p.line, 0.55), type: "dashed" } },
		},
		series: [
			{
				type: "themeRiver",
				boundaryGap: ["8%", "8%"],
				data: riverData,
				label: { show: false },
				itemStyle: { borderColor: p.surface, borderWidth: 1 },
				emphasis: { itemStyle: { shadowBlur: 10, shadowColor: alpha(p.ink, 0.18) } },
			},
		],
	};
}

export function customGanttOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const rows = data.ranking.map((row, index) => {
		const start = 2 + ((index * 3) % 9);
		const duration = 5 + (index % 4) * 2 + rnd(index + 2, 9);
		return {
			name: row.name,
			value: [index, start, start + duration, row.total],
			itemStyle: { color: p.series[index % p.series.length] },
		};
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		grid: grid(p, { top: 26, bottom: 36, left: 14, right: 24 }),
		xAxis: valueAxis(p, {
			min: 0,
			max: 26,
			name: "小时",
			nameLocation: "middle",
			nameGap: 22,
			nameTextStyle: { color: p.inkSoft, fontSize: 10 },
		}),
		yAxis: categoryAxis(
			p,
			data.ranking.map((row) => row.name),
			{
				inverse: true,
				axisLine: { show: false },
				axisTick: { show: false },
				axisLabel: { color: p.inkSoft, fontSize: 10, margin: 10 },
			},
		),
		series: [
			{
				type: "custom",
				renderItem: (
					params: { coordSys: { x: number; y: number; width: number; height: number }; dataIndex: number },
					api: {
						value: (dim: number) => number;
						coord: (point: [number, number]) => [number, number];
						size: (size: [number, number]) => [number, number];
					},
				) => {
					const categoryIndex = api.value(0);
					const start = api.coord([api.value(1), categoryIndex]);
					const end = api.coord([api.value(2), categoryIndex]);
					const height = api.size([0, 1])[1] * 0.46;
					const rect = echarts.graphic.clipRectByRect(
						{ x: start[0], y: start[1] - height / 2, width: Math.max(end[0] - start[0], 2), height },
						params.coordSys,
					);
					const fill = rows[params.dataIndex]?.itemStyle.color ?? p.series[0];
					return (
						rect && {
							type: "rect",
							shape: rect,
							style: { fill, opacity: 0.92 },
							emphasis: { style: { fill, opacity: 1 } },
						}
					);
				},
				encode: { x: [1, 2], y: 0 },
				data: rows,
			},
		],
	};
}

export function mapFlowOption(p: EChartPalette, data: EChartSharedData): EChartsCoreOption {
	const ranking = data.ranking;
	const max = Math.max(...ranking.map((row) => row.total), 1);
	const regions = ranking.map((row, index) => {
		const ratio = row.total / max;
		return {
			name: row.name,
			itemStyle: {
				areaColor: alpha(p.series[index % p.series.length], 0.12 + ratio * 0.22),
				borderColor: p.surface,
				borderWidth: 2,
			},
		};
	});
	const centroids = ranking.map((row) => ({
		name: row.name,
		value: [...(row.code ? (GEO_CENTROIDS[row.code] ?? [50, 50]) : [50, 50]), row.total],
	}));
	const lines = ranking.slice(0, 5).map((row, index) => {
		const next = ranking[(index + 1) % ranking.length] ?? row;
		const from = row.code ? (GEO_CENTROIDS[row.code] ?? [50, 50]) : [50, 50];
		const to = next.code ? (GEO_CENTROIDS[next.code] ?? [50, 50]) : [50, 50];
		return { coords: [from, to] };
	});
	return {
		...baseOption(p),
		tooltip: tooltip(p, "item"),
		geo: {
			map: "demo-streets",
			roam: false,
			aspectScale: 1,
			left: 12,
			right: 12,
			top: 8,
			bottom: 8,
			label: { show: false },
			itemStyle: { areaColor: alpha(p.series[0], 0.08), borderColor: p.surface, borderWidth: 2 },
			emphasis: {
				label: { show: true, color: p.ink, fontSize: 10 },
				itemStyle: { areaColor: alpha(p.series[0], 0.24) },
			},
			regions,
		},
		series: [
			{
				name: "街镇事件量",
				type: "effectScatter",
				coordinateSystem: "geo",
				data: centroids,
				symbolSize: (value: unknown) => 8 + Math.sqrt(Math.max(Array.isArray(value) ? Number(value[2]) : 1, 1)) * 0.32,
				rippleEffect: { brushType: "stroke", scale: 3 },
				itemStyle: { color: p.series[0] },
				label: {
					show: true,
					position: "bottom",
					formatter: (params: { name?: string }) => (params.name ?? "").replace("街道", "").replace("镇", ""),
					color: p.ink,
					fontSize: 9,
					distance: 7,
					backgroundColor: alpha(p.surface, 0.92),
					borderColor: p.line,
					borderWidth: 1,
					borderRadius: 4,
					padding: [2, 4],
				},
				zlevel: 2,
			},
			{
				name: "流转方向",
				type: "lines",
				coordinateSystem: "geo",
				polyline: false,
				effect: {
					show: true,
					period: 5,
					trailLength: 0.22,
					symbol: "circle",
					symbolSize: 4,
					color: p.series[2],
				},
				lineStyle: { color: p.series[0], width: 1.2, opacity: 0.35, curveness: 0.22 },
				data: lines,
				zlevel: 1,
			},
		],
	};
}
