import { BarChart, LineChart, PieChart } from "echarts/charts";
import { DataZoomComponent, GridComponent, LegendComponent, TooltipComponent } from "echarts/components";
import type { EChartsCoreOption, EChartsType } from "echarts/core";
import * as echarts from "echarts/core";
import { CanvasRenderer } from "echarts/renderers";
import { useEffect, useMemo, useRef, useSyncExternalStore } from "react";
import type { PreviewRow } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import { formatMetricNumber, formatMetricRatio } from "../metrics/preview";
import { isRatioVariant, readPreviewVariantValue as readPreviewVariant, variantLabel } from "../shared/model";
import { type ChartAppearance, reportGroupLabel } from "./model";

echarts.use([
	BarChart,
	LineChart,
	PieChart,
	DataZoomComponent,
	GridComponent,
	LegendComponent,
	TooltipComponent,
	CanvasRenderer,
]);

// ─── 配色：全部读现有 design token，不写死色值 ──────────

const SERIES_COLOR_VARS = [
	"--hue-blue",
	"--hue-teal",
	"--hue-amber",
	"--hue-violet",
	"--hue-emerald",
	"--hue-sky",
	"--hue-orange",
	"--hue-rose",
];

type ReportChartPalette = {
	series: string[];
	ink: string;
	inkSoft: string;
	line: string;
	surface: string;
};

let colorProbe: CanvasRenderingContext2D | null | undefined;

/** 把 CSS token（可能是 oklch / color-mix）交给 canvas 归一成可稳定消费的颜色值。 */
function normalizeColor(raw: string): string {
	if (!raw || typeof document === "undefined") return raw;
	if (colorProbe === undefined) colorProbe = document.createElement("canvas").getContext("2d");
	if (!colorProbe) return raw;
	// 固定探针值只用于判断浏览器是否接受了 raw；不是设计色值。
	colorProbe.fillStyle = "#000000";
	colorProbe.fillStyle = raw;
	const resolved = colorProbe.fillStyle;
	return typeof resolved === "string" && resolved !== "#000000" ? resolved : raw;
}

function readReportChartPalette(): ReportChartPalette {
	if (typeof document === "undefined") {
		return { series: [], ink: "", inkSoft: "", line: "", surface: "" };
	}
	const style = getComputedStyle(document.documentElement);
	const read = (name: string) => normalizeColor(style.getPropertyValue(name).trim());
	return {
		series: SERIES_COLOR_VARS.map(read).filter(Boolean),
		ink: read("--ink"),
		inkSoft: read("--ink-soft"),
		line: read("--line"),
		surface: read("--paper-raised"),
	};
}

function subscribeColorScheme(onStoreChange: () => void) {
	if (typeof document === "undefined") return () => undefined;
	const observer = new MutationObserver(onStoreChange);
	observer.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style"] });
	return () => observer.disconnect();
}

function getColorSchemeSnapshot(): string {
	if (typeof document === "undefined") return "";
	return `${document.documentElement.className}|${document.documentElement.style.colorScheme}`;
}

function getColorSchemeServerSnapshot(): string {
	return "";
}

export function useReportChartPalette(): ReportChartPalette {
	const snapshot = useSyncExternalStore(subscribeColorScheme, getColorSchemeSnapshot, getColorSchemeServerSnapshot);
	// biome-ignore lint/correctness/useExhaustiveDependencies: snapshot 变化(明暗主题切换)时重建配色
	return useMemo(() => readReportChartPalette(), [snapshot]);
}

// ─── 格式化 ────────────────────────────────────────────

const compactNumber = new Intl.NumberFormat("zh-CN", { notation: "compact", maximumFractionDigits: 1 });

type TooltipDatum = {
	name?: string;
	seriesIndex?: number;
	value?: unknown;
	marker?: string;
	percent?: number;
};

function escapeHtml(value: string): string {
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

/** ratioScaled = true 时 value 是已乘 100 的百分比数值（柱/折线为了坐标轴展示做了缩放）。 */
function formatTooltipValue(variant: string, value: number, ratioScaled: boolean): string {
	if (isRatioVariant(variant)) {
		const ratio = ratioScaled ? value / 100 : value;
		return formatMetricRatio(ratio, { signed: variant === "yoy" || variant === "mom" });
	}
	return formatMetricNumber(value);
}

function formatAxisTooltip(params: unknown, variants: string[]): string {
	const list = (Array.isArray(params) ? params : [params]).filter(
		(item): item is TooltipDatum => Boolean(item) && typeof item === "object",
	);
	const title = list.find((item) => typeof item.name === "string")?.name ?? "";
	const rows = list.map((item) => {
		const variant = variants[item.seriesIndex ?? 0] ?? "current";
		const raw = typeof item.value === "number" ? item.value : null;
		const text = raw === null ? "—" : formatTooltipValue(variant, raw, true);
		const label = `${item.marker ?? ""}${escapeHtml(variantLabel(variant))}`;
		return `<div style="display:flex;align-items:center;justify-content:space-between;gap:16px"><span>${label}</span><span style="font-variant-numeric:tabular-nums">${escapeHtml(text)}</span></div>`;
	});
	return `<div style="font-weight:600;margin-bottom:4px">${escapeHtml(title)}</div>${rows.join("")}`;
}

function formatPieTooltip(params: unknown, variant: string, showPercent: boolean): string {
	const rawParam = Array.isArray(params) ? params[0] : params;
	if (!rawParam || typeof rawParam !== "object") return "";
	const item = rawParam as TooltipDatum;
	const name = typeof item.name === "string" ? item.name : "";
	const raw = typeof item.value === "number" ? item.value : null;
	const text = raw === null ? "—" : formatTooltipValue(variant, raw, false);
	const percentText = showPercent && typeof item.percent === "number" ? `（${item.percent.toFixed(1)}%）` : "";
	const label = `${item.marker ?? ""}${escapeHtml(variantLabel(variant))}`;
	return `<div style="font-weight:600;margin-bottom:4px">${escapeHtml(name)}</div><div style="display:flex;align-items:center;justify-content:space-between;gap:16px"><span>${label}</span><span style="font-variant-numeric:tabular-nums">${escapeHtml(text + percentText)}</span></div>`;
}

// ─── option 构建 ───────────────────────────────────────

export function buildBarLineOption(input: {
	kind: "bar" | "line";
	rows: PreviewRow[];
	variants: string[];
	appearance: ChartAppearance | undefined;
	palette: ReportChartPalette;
}): EChartsCoreOption {
	const { kind, rows, variants, appearance, palette } = input;
	const categories = rows.map((row) => reportGroupLabel(row.group));
	const horizontal = Boolean(appearance?.horizontal);
	const stack = Boolean(appearance?.stack);
	const showArea = Boolean(appearance?.showArea);
	const smooth = Boolean(appearance?.smooth);
	const legendBottom = appearance?.legendBottom ?? 0;
	const xRotate = appearance?.xRotate ?? 0;
	const xIntervalValue = appearance?.xInterval;
	const showAllXLabel = Boolean(appearance?.showAllXLabel);
	const labelInterval: number | "auto" = showAllXLabel
		? 0
		: xIntervalValue !== undefined && Number.isFinite(xIntervalValue)
			? Math.max(0, Math.round(xIntervalValue))
			: "auto";

	const ratioFlags = variants.map((variant) => isRatioVariant(variant));
	const hasValue = ratioFlags.some((flag) => !flag);
	const hasRatio = ratioFlags.some((flag) => flag);
	const ratioAxisIndex = hasValue ? 1 : 0;

	const valueAxis = {
		type: "value",
		axisLabel: {
			color: palette.inkSoft,
			fontSize: 11,
			formatter: (value: number) => compactNumber.format(value),
		},
		splitLine: { lineStyle: { color: palette.line } },
		axisLine: { show: false },
		axisTick: { show: false },
	};
	const ratioAxis = {
		type: "value",
		axisLabel: { color: palette.inkSoft, fontSize: 11, formatter: "{value}%" },
		splitLine: { show: !hasValue, lineStyle: { color: palette.line } },
		axisLine: { show: false },
		axisTick: { show: false },
	};
	const valueAxes: unknown[] = [];
	if (hasValue) valueAxes.push(valueAxis);
	if (hasRatio) valueAxes.push(ratioAxis);

	const categoryAxis = {
		type: "category",
		data: categories,
		axisLabel: {
			color: palette.inkSoft,
			fontSize: 11,
			interval: labelInterval,
			rotate: xRotate,
			margin: 8,
			hideOverlap: true,
			width: 96,
			overflow: "truncate",
		},
		axisLine: { lineStyle: { color: palette.line } },
		axisTick: { show: false },
	};

	const series = variants.map((variant, index) => {
		const ratio = isRatioVariant(variant);
		const axisIndex = ratio ? ratioAxisIndex : 0;
		const data = rows.map((row) => {
			const value = readPreviewVariant(row, variant);
			if (value === null) return null;
			return ratio ? value * 100 : value;
		});
		const color = palette.series[index % palette.series.length] ?? palette.ink;
		const axisBinding = horizontal ? { xAxisIndex: axisIndex } : { yAxisIndex: axisIndex };
		if (kind === "bar") {
			return {
				...axisBinding,
				name: variantLabel(variant),
				type: "bar",
				data,
				barMaxWidth: 28,
				stack: stack ? "report-stack" : undefined,
				itemStyle: { color, borderRadius: horizontal ? [0, 3, 3, 0] : [3, 3, 0, 0] },
			};
		}
		return {
			...axisBinding,
			name: variantLabel(variant),
			type: "line",
			data,
			smooth,
			showSymbol: rows.length <= 24,
			symbolSize: 5,
			connectNulls: true,
			lineStyle: { width: 2, color },
			itemStyle: { color },
			areaStyle: showArea ? { color, opacity: 0.12 } : undefined,
		};
	});

	const needZoom = categories.length > 10;
	const dataZoom = needZoom
		? horizontal
			? [{ type: "inside" as const, yAxisIndex: 0 }]
			: [{ type: "inside" as const, start: 0, end: categories.length > 20 ? 50 : 100 }]
		: [];

	return {
		animationDuration: 220,
		color: palette.series,
		legend: {
			show: variants.length > 0,
			bottom: legendBottom,
			left: 0,
			right: 0,
			itemWidth: 8,
			itemHeight: 8,
			itemGap: 10,
			textStyle: { color: palette.inkSoft, fontSize: 11 },
			pageTextStyle: { color: palette.inkSoft, fontSize: 11 },
			pageIconColor: palette.inkSoft,
			pageIconInactiveColor: palette.line,
		},
		grid: {
			top: 16,
			right: 16,
			bottom: legendBottom + 28,
			left: 8,
			containLabel: true,
		},
		tooltip: {
			trigger: "axis",
			axisPointer: { type: kind === "bar" ? "shadow" : "line" },
			backgroundColor: palette.surface,
			borderColor: palette.line,
			borderWidth: 1,
			padding: [6, 8],
			textStyle: { color: palette.ink, fontSize: 12 },
			formatter: (params: unknown) => formatAxisTooltip(params, variants),
		},
		xAxis: horizontal ? valueAxes : categoryAxis,
		yAxis: horizontal ? categoryAxis : valueAxes,
		dataZoom,
		series,
	} as EChartsCoreOption;
}

export function buildPieOption(input: {
	rows: PreviewRow[];
	variants: string[];
	appearance: ChartAppearance | undefined;
	palette: ReportChartPalette;
}): EChartsCoreOption {
	const { rows, variants, appearance, palette } = input;
	const categories = rows.map((row) => reportGroupLabel(row.group));
	const variant = variants[0] ?? "current";
	const roseType = Boolean(appearance?.roseType);
	const percent = Boolean(appearance?.percent);
	const legendBottom = appearance?.legendBottom ?? 0;

	const data = rows.map((row) => {
		const value = readPreviewVariant(row, variant);
		return { name: reportGroupLabel(row.group), value: value === null ? 0 : Math.max(value, 0) };
	});

	return {
		animationDuration: 220,
		color: palette.series,
		legend: {
			show: categories.length > 1,
			type: "scroll",
			bottom: legendBottom,
			left: 0,
			right: 0,
			itemWidth: 8,
			itemHeight: 8,
			itemGap: 8,
			textStyle: { color: palette.inkSoft, fontSize: 11 },
			pageIconColor: palette.inkSoft,
			pageIconInactiveColor: palette.line,
			pageTextStyle: { color: palette.inkSoft, fontSize: 11 },
		},
		tooltip: {
			trigger: "item",
			backgroundColor: palette.surface,
			borderColor: palette.line,
			borderWidth: 1,
			padding: [6, 8],
			textStyle: { color: palette.ink, fontSize: 12 },
			formatter: (params: unknown) => formatPieTooltip(params, variant, percent),
		},
		series: [
			{
				name: variantLabel(variant),
				type: "pie",
				radius: roseType ? ["20%", "58%"] : ["0%", "58%"],
				center: ["50%", legendBottom > 0 ? "44%" : "48%"],
				roseType: roseType ? "area" : undefined,
				avoidLabelOverlap: true,
				data,
				itemStyle: { borderColor: palette.surface, borderWidth: 2 },
				label: {
					show: true,
					formatter: percent ? "{b}({d}%)" : "{b}",
					color: palette.inkSoft,
					fontSize: 11,
				},
				labelLine: { length: 6, length2: 6, lineStyle: { color: palette.line } },
				labelLayout: { hideOverlap: true },
				emphasis: { scale: true, scaleSize: 4 },
			},
		],
	} as EChartsCoreOption;
}

// ─── ECharts 容器 ──────────────────────────────────────

/** 图表容器：挂载时 init，props/时间/主题变化时重建 option，容器尺寸变化时 resize。 */
export function ReportChart({ option, className }: { option: EChartsCoreOption; className?: string }) {
	const containerRef = useRef<HTMLDivElement>(null);
	const chartRef = useRef<EChartsType | null>(null);

	useEffect(() => {
		const container = containerRef.current;
		if (!container) return;
		const chart = echarts.init(container, undefined, { renderer: "canvas" });
		chartRef.current = chart;
		const observer = new ResizeObserver(() => {
			chart.resize();
		});
		observer.observe(container);
		return () => {
			observer.disconnect();
			chart.dispose();
			chartRef.current = null;
		};
	}, []);

	useEffect(() => {
		const chart = chartRef.current;
		if (!chart) return;
		chart.setOption(option, { notMerge: true });
		chart.resize();
	}, [option]);

	return <div ref={containerRef} className={cn("h-full min-h-0 w-full", className)} />;
}
