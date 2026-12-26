// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useId, useMemo, useRef, useState } from "react";
import { clamp, estimateTextWidth, fitText, linePath, niceTicks } from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import "./datav-charts.css";

export interface LineSeries {
	id?: string;
	name: string;
	values: number[];
	color?: string;
}

export interface LineChartProps {
	label: string;
	categories: string[];
	series: LineSeries[];
	/** 平滑曲线（Catmull-Rom 三次贝塞尔）。 */
	smooth?: boolean;
	/** 面积填充：none 不填充，first 仅首序列，all 所有序列。 */
	area?: "none" | "first" | "all";
	showPoints?: boolean;
	lineWidth?: number;
	showAxis?: boolean;
	showLegend?: boolean;
	/** 高亮分类标签（如双峰时段）。 */
	highlight?: string[];
	accent?: string;
	colors?: string[];
	unit?: string;
	formatValue?: (value: number) => string;
	tone?: "auto" | "light" | "dark";
	/** 受控选中的分类（x 轴标签）。 */
	active?: string | null;
	defaultActive?: string | null;
	onActiveChange?: (key: string | null) => void;
	emptyLabel?: string;
	ref?: Ref<HTMLElement>;
	className?: string;
}

const FALLBACK_COLORS = [
	"var(--dvc-series-1)",
	"var(--dvc-series-2)",
	"var(--dvc-series-3)",
	"var(--dvc-series-4)",
	"var(--dvc-series-5)",
];
const VIEW = { width: 320, height: 188 };
const grouped = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });

export function LineChart({
	label,
	categories,
	series,
	smooth = false,
	area = "none",
	showPoints = true,
	lineWidth = 1.8,
	showAxis = true,
	showLegend,
	highlight,
	accent = FALLBACK_COLORS[0],
	colors = FALLBACK_COLORS,
	unit = "",
	formatValue,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无趋势数据",
	ref,
	className,
}: LineChartProps) {
	const uid = useId();
	const tip = useChartTip();
	const bandRefs = useRef<Array<SVGGElement | null>>([]);
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const current = active !== undefined ? active : ownActive;

	const model = useMemo(() => {
		const count = categories.length;
		const validSeries = series
			.map((item, index) => ({
				...item,
				key: item.id ?? `${item.name}-${index}`,
				color: item.color ?? (series.length > 1 ? colors[index % colors.length] : accent),
				values: categories.map((_, categoryIndex) => {
					const value = item.values[categoryIndex];
					return value !== undefined && Number.isFinite(value) ? value : 0;
				}),
			}))
			.filter((item) => item.values.length > 0);
		if (!count || !validSeries.length) return null;
		const all = validSeries.flatMap((item) => item.values);
		const axis = niceTicks(all.some((value) => value < 0) ? Math.min(...all) : 0, Math.max(...all), 4);
		return { validSeries, axis };
	}, [categories, series, colors, accent]);

	const format = (value: number) => (formatValue ? formatValue(value) : `${grouped.format(value)}${unit}`);
	const setActive = (key: string | null) => {
		if (active === undefined) setOwnActive(key);
		if (key !== current) onActiveChange?.(key);
	};

	if (!model) {
		return (
			<figure ref={ref} className={`dvc-figure dvc-line-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}

	const { validSeries, axis } = model;
	const axisLeft = showAxis
		? clamp(Math.max(...axis.ticks.map((tick) => estimateTextWidth(format(tick), 9))) + 10, 30, 68)
		: 10;
	const metrics = { left: axisLeft, right: 12, top: 14, bottom: showAxis ? 24 : 14 };
	const plotWidth = VIEW.width - metrics.left - metrics.right;
	const plotHeight = VIEW.height - metrics.top - metrics.bottom;
	const bottom = metrics.top + plotHeight;
	const count = categories.length;
	const xOf = (index: number) =>
		count === 1 ? metrics.left + plotWidth / 2 : metrics.left + (index / (count - 1)) * plotWidth;
	const range = axis.max - axis.min || 1;
	const yOf = (value: number) => bottom - clamp((value - axis.min) / range, 0, 1) * plotHeight;
	const bandWidth = plotWidth / Math.max(1, count);
	const showSeriesLegend = showLegend ?? validSeries.length > 1;
	const hasHighlight = Boolean(highlight?.length);
	const labelStep = Math.max(1, Math.ceil(38 / Math.max(1, bandWidth)));

	const pointsOf = (values: number[]): Array<[number, number]> =>
		values.map((value, index) => [xOf(index), yOf(value)]);
	const linesFor = (index: number): ChartTipLine[] =>
		validSeries.map((item) => ({ color: item.color, label: item.name, value: format(item.values[index] ?? 0) }));

	const handleKey = (event: KeyboardEvent<SVGGElement>, index: number, key: string) => {
		if (event.key === "Enter" || event.key === " ") {
			event.preventDefault();
			setActive(current === key ? null : key);
		} else if (event.key === "Escape") {
			setActive(null);
		} else if (
			event.key === "ArrowRight" ||
			event.key === "ArrowDown" ||
			event.key === "ArrowLeft" ||
			event.key === "ArrowUp"
		) {
			event.preventDefault();
			const delta = event.key === "ArrowRight" || event.key === "ArrowDown" ? 1 : -1;
			bandRefs.current[(index + delta + count) % count]?.focus();
		}
	};

	return (
		<figure ref={ref} className={`dvc-figure dvc-line-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
			<div className="dvc-plot" ref={tip.ref}>
				<svg
					viewBox={`0 0 ${VIEW.width} ${VIEW.height}`}
					className="dvc-svg"
					preserveAspectRatio="xMidYMid meet"
					role="img"
					aria-label={`${label}：${validSeries
						.map((item) => `${item.name} 峰值 ${format(Math.max(...item.values))}`)
						.join("，")}`}
					onPointerLeave={tip.hide}
				>
					<defs>
						{validSeries.map((item, index) => (
							<linearGradient key={item.key} id={`${uid}-area-${index}`} x1="0" x2="0" y1="0" y2="1">
								<stop offset="0%" stopColor={item.color} stopOpacity={0.34} />
								<stop offset="100%" stopColor={item.color} stopOpacity={0.02} />
							</linearGradient>
						))}
					</defs>
					{showAxis
						? axis.ticks.map((tick) => (
								<g key={tick}>
									<line
										className="dvc-grid-line"
										x1={metrics.left}
										x2={VIEW.width - metrics.right}
										y1={yOf(tick)}
										y2={yOf(tick)}
									/>
									<text className="dvc-axis-text" x={metrics.left - 6} y={yOf(tick) + 3} textAnchor="end">
										{format(tick)}
									</text>
								</g>
							))
						: null}
					{hasHighlight
						? categories.map((category, index) =>
								highlight?.includes(category) ? (
									<rect
										key={category}
										className="dvc-line-highlight"
										x={xOf(index) - bandWidth / 2}
										y={metrics.top}
										width={bandWidth}
										height={plotHeight}
										rx={2}
									/>
								) : null,
							)
						: null}
					{categories.map((category, index) =>
						index % labelStep === 0 ? (
							<text
								key={category}
								className="dvc-axis-text"
								x={xOf(index)}
								y={VIEW.height - 8}
								textAnchor={index === 0 ? "start" : index === count - 1 ? "end" : "middle"}
							>
								{fitText(category, bandWidth * labelStep - 4, 9)}
							</text>
						) : null,
					)}
					{validSeries.map((item, seriesIndex) => {
						const points = pointsOf(item.values);
						const line = linePath(points, smooth);
						const fillArea = area === "all" || (area === "first" && seriesIndex === 0);
						const areaPath = `${line} L ${xOf(count - 1).toFixed(2)} ${bottom} L ${xOf(0).toFixed(2)} ${bottom} Z`;
						return (
							<g key={item.key} className="dvc-reveal">
								{fillArea ? <path d={areaPath} fill={`url(#${uid}-area-${seriesIndex})`} stroke="none" /> : null}
								<path
									d={line}
									fill="none"
									style={{ stroke: item.color }}
									strokeWidth={lineWidth}
									strokeLinecap="round"
									strokeLinejoin="round"
								/>
								{showPoints
									? points.map(([x, y], index) => (
											<circle
												key={categories[index]}
												cx={x}
												cy={y}
												r={current === categories[index] ? 3 : 2}
												style={{ fill: item.color }}
												stroke="var(--dvc-tooltip-bg)"
												strokeWidth={0.8}
											/>
										))
									: null}
							</g>
						);
					})}
					{categories.map((category, index) => {
						const key = category;
						const isActive = current === key;
						const showAt = (event: PointerEvent<SVGGElement>) => tip.show(event, category, linesFor(index));
						const showFocus = (target: SVGGElement) => {
							const rect = target.getBoundingClientRect();
							tip.show(
								{ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 },
								category,
								linesFor(index),
							);
						};
						return (
							<g
								key={category}
								ref={(node) => {
									bandRefs.current[index] = node;
								}}
								className="dvc-focusable"
								tabIndex={0}
								role="button"
								aria-label={`${category}：${validSeries
									.map((item) => `${item.name} ${format(item.values[index] ?? 0)}`)
									.join("，")}`}
								aria-pressed={isActive}
								onPointerEnter={showAt}
								onPointerMove={showAt}
								onPointerLeave={tip.hide}
								onFocus={(event) => showFocus(event.currentTarget)}
								onBlur={tip.hide}
								onClick={() => setActive(isActive ? null : key)}
								onKeyDown={(event) => handleKey(event, index, key)}
							>
								<rect
									className="dvc-focus-target"
									x={xOf(index) - bandWidth / 2}
									y={metrics.top}
									width={bandWidth}
									height={plotHeight}
									fill="transparent"
									stroke="none"
								/>
								<line
									className={`dvc-line-cursor${isActive ? " is-active" : ""}`}
									x1={xOf(index)}
									x2={xOf(index)}
									y1={metrics.top}
									y2={bottom}
								/>
							</g>
						);
					})}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			{showSeriesLegend ? (
				<div className="dvc-legend">
					<div className="dvc-legend-chips">
						{validSeries.map((item) => (
							<span key={item.key} className="dvc-legend-swatch-label">
								<i className="dvc-legend-swatch" style={{ background: item.color }} />
								{item.name}
							</span>
						))}
					</div>
				</div>
			) : null}
		</figure>
	);
}
