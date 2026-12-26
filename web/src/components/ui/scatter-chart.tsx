// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useId, useMemo, useRef, useState } from "react";
import { clamp, clipText, estimateTextWidth, linearRegression, niceTicks } from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import { EChartCanvas } from "./echart-canvas";
import { scatterRippleOption } from "./echart-chart-options";
import { useEChartPalette } from "./echart-palette";
import "./datav-charts.css";

export type ScatterShape = "circle" | "ring" | "diamond" | "square" | "triangle" | "cross";

export interface ScatterPoint {
	id: string;
	label: string;
	x: number;
	y: number;
	/** 气泡大小依据（如事件量）；缺省时取 y。 */
	size?: number;
	color?: string;
	/** 分组名；用于按组配色与图例。 */
	group?: string;
}

export interface ScatterChartProps {
	points: ScatterPoint[];
	label: string;
	xName?: string;
	yName?: string;
	domainX?: [number, number];
	domainY?: [number, number];
	/** 点样式：统一形状或按点返回；默认 circle。 */
	shape?: ScatterShape | ((point: ScatterPoint) => ScatterShape);
	/** 气泡半径范围（按 size 归一化）；无 size 时取中值。 */
	sizeRange?: [number, number];
	/** true = ECharts 涟漪散点模式:与普通散点共享同一份 points / 坐标口径,适合大屏强调高频点位。 */
	effect?: boolean;
	/** 值轴刻度间隔(涟漪散点模式使用)。 */
	xInterval?: number;
	yInterval?: number;
	colors?: string[];
	accent?: string;
	showTrend?: boolean;
	showStems?: boolean;
	/** 均值十字参考线（四象限）。 */
	showQuadrant?: boolean;
	showLabels?: boolean;
	showLegend?: boolean;
	unit?: string;
	formatX?: (value: number) => string;
	formatY?: (value: number) => string;
	sizeName?: string;
	formatSize?: (value: number) => string;
	tone?: "auto" | "light" | "dark";
	active?: string | null;
	defaultActive?: string | null;
	onActiveChange?: (id: string | null) => void;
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
const VIEW = { width: 320, height: 188, left: 38, right: 10, top: 14, bottom: 26 };

function meanOf(values: number[]): number {
	const valid = values.filter((value) => Number.isFinite(value));
	if (!valid.length) return 0;
	return valid.reduce((sum, value) => sum + value, 0) / valid.length;
}

function renderMark(shape: ScatterShape, cx: number, cy: number, r: number, color: string, active: boolean) {
	const stroke = active ? "var(--dvc-text)" : color;
	const strokeWidth = active ? 1.7 : 0.9;
	const halo = active ? (
		<circle cx={cx} cy={cy} r={r + 3.2} style={{ fill: color, opacity: 0.18 }} pointerEvents="none" />
	) : null;
	switch (shape) {
		case "ring":
			return (
				<>
					{halo}
					<circle
						className="dvc-scatter-mark dvc-focus-target"
						cx={cx}
						cy={cy}
						r={r}
						fill="none"
						stroke={color}
						strokeOpacity={0.88}
						strokeWidth={active ? 2.8 : 1.9}
					/>
				</>
			);
		case "diamond":
			return (
				<>
					{halo}
					<polygon
						className="dvc-scatter-mark dvc-focus-target"
						points={`${cx},${cy - r * 1.15} ${cx + r * 1.15},${cy} ${cx},${cy + r * 1.15} ${cx - r * 1.15},${cy}`}
						fill={color}
						fillOpacity={0.78}
						stroke={stroke}
						strokeWidth={strokeWidth}
					/>
				</>
			);
		case "square":
			return (
				<>
					{halo}
					<rect
						className="dvc-scatter-mark dvc-focus-target"
						x={cx - r * 0.86}
						y={cy - r * 0.86}
						width={r * 1.72}
						height={r * 1.72}
						rx={1}
						fill={color}
						fillOpacity={0.78}
						stroke={stroke}
						strokeWidth={strokeWidth}
					/>
				</>
			);
		case "triangle":
			return (
				<>
					{halo}
					<polygon
						className="dvc-scatter-mark dvc-focus-target"
						points={`${cx},${cy - r * 1.2} ${cx + r * 1.1},${cy + r * 0.9} ${cx - r * 1.1},${cy + r * 0.9}`}
						fill={color}
						fillOpacity={0.78}
						stroke={stroke}
						strokeWidth={strokeWidth}
					/>
				</>
			);
		case "cross":
			return (
				<>
					{halo}
					<path
						className="dvc-scatter-mark dvc-focus-target"
						d={`M ${cx - r} ${cy} H ${cx + r} M ${cx} ${cy - r} V ${cy + r}`}
						fill="none"
						stroke={color}
						strokeOpacity={active ? 1 : 0.86}
						strokeWidth={active ? 2.8 : 2}
						strokeLinecap="round"
					/>
				</>
			);
		default:
			return (
				<>
					{halo}
					<circle
						className="dvc-scatter-mark dvc-focus-target"
						cx={cx}
						cy={cy}
						r={r}
						fill={color}
						fillOpacity={0.78}
						stroke={stroke}
						strokeWidth={strokeWidth}
					/>
				</>
			);
	}
}

function PointScatterChart({
	points,
	label,
	xName,
	yName,
	domainX,
	domainY,
	shape = "circle",
	sizeRange = [3.2, 7.4],
	colors = FALLBACK_COLORS,
	accent = FALLBACK_COLORS[0],
	showTrend = false,
	showStems = false,
	showQuadrant = false,
	showLabels = false,
	showLegend,
	unit = "",
	formatX,
	formatY,
	sizeName = "规模",
	formatSize,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无散点数据",
	ref,
	className,
}: ScatterChartProps) {
	const uid = useId();
	const tip = useChartTip();
	const pointRefs = useRef<Array<SVGGElement | null>>([]);
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const current = active !== undefined ? active : ownActive;
	const currentIndex = points.findIndex((point) => point.id === current);

	const valid = useMemo(() => points.filter((point) => Number.isFinite(point.x) && Number.isFinite(point.y)), [points]);
	const groups = useMemo(() => [...new Set(valid.map((point) => point.group).filter(Boolean) as string[])], [valid]);
	const colorOf = (point: ScatterPoint) => {
		if (point.color) return point.color;
		if (point.group && groups.length) {
			const groupIndex = groups.indexOf(point.group);
			return colors[groupIndex % colors.length] ?? accent;
		}
		return groups.length ? colors[0] : accent;
	};

	const axisX = useMemo(() => {
		const values = valid.map((point) => point.x);
		return niceTicks(domainX?.[0] ?? Math.min(...values), domainX?.[1] ?? Math.max(...values), 4);
	}, [valid, domainX]);
	const axisY = useMemo(() => {
		const values = valid.map((point) => point.y);
		return niceTicks(domainY?.[0] ?? Math.min(...values), domainY?.[1] ?? Math.max(...values), 4);
	}, [valid, domainY]);

	const trend = useMemo(() => linearRegression(valid.map((point) => ({ x: point.x, y: point.y }))), [valid]);
	const sizes = valid.map((point) => point.size ?? point.y);
	const minSize = Math.min(...sizes);
	const maxSize = Math.max(...sizes);
	const spanSize = maxSize - minSize || 1;

	const radiusOf = (point: ScatterPoint) => {
		const value = point.size ?? point.y;
		const normalized = maxSize === minSize ? 0.5 : (value - minSize) / spanSize;
		return sizeRange[0] + normalized * (sizeRange[1] - sizeRange[0]);
	};
	const formatAxis = (value: number, formatter?: (value: number) => string) =>
		formatter
			? formatter(value)
			: `${new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 }).format(value)}${unit}`;
	const axisLeft = clamp(
		Math.max(...axisY.ticks.map((tick) => estimateTextWidth(formatAxis(tick, formatY), 9))) + 10,
		32,
		66,
	);
	const plotWidth = VIEW.width - axisLeft - VIEW.right;
	const plotHeight = VIEW.height - VIEW.top - VIEW.bottom;
	const rangeX = axisX.max - axisX.min || 1;
	const rangeY = axisY.max - axisY.min || 1;
	const xOf = (value: number) => axisLeft + clamp((value - axisX.min) / rangeX, 0, 1) * plotWidth;
	const yOf = (value: number) => VIEW.top + plotHeight - clamp((value - axisY.min) / rangeY, 0, 1) * plotHeight;

	const setActive = (id: string | null) => {
		if (active === undefined) setOwnActive(id);
		if (id !== current) onActiveChange?.(id);
	};

	const linesFor = (point: ScatterPoint): ChartTipLine[] => {
		const lines: ChartTipLine[] = [
			{ label: xName ?? "X", value: formatAxis(point.x, formatX) },
			{ label: yName ?? "Y", value: formatAxis(point.y, formatY) },
		];
		if (point.size !== undefined) {
			lines.push({
				label: sizeName,
				value: formatSize ? formatSize(point.size) : new Intl.NumberFormat("zh-CN").format(point.size),
			});
		}
		return lines;
	};
	const showAt = (event: PointerEvent<SVGGElement>, point: ScatterPoint) => {
		tip.show(event, point.label, linesFor(point));
	};
	const showByFocus = (target: SVGGElement, point: ScatterPoint) => {
		const rect = target.getBoundingClientRect();
		tip.show(
			{ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 },
			point.label,
			linesFor(point),
		);
	};
	const handleKey = (event: KeyboardEvent<SVGGElement>, index: number, point: ScatterPoint) => {
		if (event.key === "Enter" || event.key === " ") {
			event.preventDefault();
			setActive(current === point.id ? null : point.id);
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
			pointRefs.current[(index + delta + valid.length) % valid.length]?.focus();
		}
	};

	if (!valid.length) {
		return (
			<figure
				ref={ref}
				className={`dvc-figure dvc-scatter-chart ${className ?? ""}`}
				data-tone={tone}
				aria-label={label}
			>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}

	const meanX = meanOf(valid.map((point) => point.x));
	const meanY = meanOf(valid.map((point) => point.y));
	const trendStart = { x: axisX.min, y: trend.slope * axisX.min + trend.intercept };
	const trendEnd = { x: axisX.max, y: trend.slope * axisX.max + trend.intercept };
	const shapeOf = (point: ScatterPoint) => (typeof shape === "function" ? shape(point) : shape);
	const showGroupLegend = showLegend ?? groups.length > 1;

	return (
		<figure ref={ref} className={`dvc-figure dvc-scatter-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
			<div className="dvc-plot" ref={tip.ref}>
				<svg
					viewBox={`0 0 ${VIEW.width} ${VIEW.height}`}
					className="dvc-svg"
					role="img"
					aria-label={`${label}：${valid.length} 个点`}
					onPointerLeave={tip.hide}
				>
					<defs>
						<clipPath id={`${uid}-plot`}>
							<rect x={axisLeft} y={VIEW.top} width={plotWidth} height={plotHeight} rx={2} />
						</clipPath>
					</defs>
					{axisY.ticks.map((tick) => (
						<g key={`y-${tick}`}>
							<line
								className="dvc-grid-line"
								x1={axisLeft}
								y1={yOf(tick)}
								x2={VIEW.width - VIEW.right}
								y2={yOf(tick)}
							/>
							<text className="dvc-axis-text" x={axisLeft - 6} y={yOf(tick) + 3} textAnchor="end">
								{formatAxis(tick, formatY)}
							</text>
						</g>
					))}
					{axisX.ticks.map((tick, index) => (
						<g key={`x-${tick}`}>
							<line
								className="dvc-grid-line"
								x1={xOf(tick)}
								y1={VIEW.top}
								x2={xOf(tick)}
								y2={VIEW.top + plotHeight}
								style={{ opacity: 0.45 }}
							/>
							<text
								className="dvc-axis-text"
								x={xOf(tick)}
								y={VIEW.top + plotHeight + 14}
								textAnchor={index === 0 ? "start" : index === axisX.ticks.length - 1 ? "end" : "middle"}
							>
								{formatAxis(tick, formatX)}
							</text>
						</g>
					))}
					{yName ? (
						<text className="dvc-axis-strong" x={axisLeft} y={10} style={{ fontSize: 8 }}>
							{yName}
						</text>
					) : null}
					{xName ? (
						<text
							className="dvc-axis-strong"
							x={VIEW.width - VIEW.right}
							y={VIEW.height - 3}
							textAnchor="end"
							style={{ fontSize: 8 }}
						>
							{xName}
						</text>
					) : null}
					{showQuadrant ? (
						<g clipPath={`url(#${uid}-plot)`}>
							<line
								className="dvc-scatter-quadrant"
								x1={xOf(meanX)}
								y1={VIEW.top}
								x2={xOf(meanX)}
								y2={VIEW.top + plotHeight}
							/>
							<line
								className="dvc-scatter-quadrant"
								x1={axisLeft}
								y1={yOf(meanY)}
								x2={VIEW.width - VIEW.right}
								y2={yOf(meanY)}
							/>
						</g>
					) : null}
					{showTrend ? (
						<g clipPath={`url(#${uid}-plot)`}>
							<line
								className="dvc-scatter-trend"
								x1={xOf(trendStart.x)}
								y1={yOf(trendStart.y)}
								x2={xOf(trendEnd.x)}
								y2={yOf(trendEnd.y)}
							/>
						</g>
					) : null}
					{valid.map((point, index) => {
						const cx = xOf(point.x);
						const cy = yOf(point.y);
						const r = radiusOf(point);
						const isActive = current === point.id;
						const dim = current !== null && !isActive;
						const color = colorOf(point);
						const mark = shapeOf(point);
						return (
							<g
								key={point.id}
								ref={(node) => {
									pointRefs.current[index] = node;
								}}
								className="dvc-focusable"
								tabIndex={index === (currentIndex >= 0 ? currentIndex : 0) ? 0 : -1}
								role="button"
								aria-label={`${point.label}：${xName ?? "X"} ${formatAxis(point.x, formatX)}，${yName ?? "Y"} ${formatAxis(point.y, formatY)}`}
								aria-pressed={isActive}
								style={{ opacity: dim ? 0.32 : 1, transition: "opacity 160ms ease" }}
								onPointerEnter={(event) => showAt(event, point)}
								onPointerMove={(event) => showAt(event, point)}
								onPointerLeave={tip.hide}
								onFocus={(event) => showByFocus(event.currentTarget, point)}
								onBlur={tip.hide}
								onClick={() => setActive(isActive ? null : point.id)}
								onKeyDown={(event) => handleKey(event, index, point)}
							>
								{showStems ? (
									<line className="dvc-scatter-stem" x1={cx} y1={cy} x2={cx} y2={VIEW.top + plotHeight} />
								) : null}
								{renderMark(mark, cx, cy, r, color, isActive)}
								{showLabels ? (
									<text
										className="dvc-axis-strong"
										x={cx}
										y={cy - r - 4}
										textAnchor="middle"
										style={{ fontSize: 7.5, pointerEvents: "none" }}
									>
										{clipText(point.label, 6)}
									</text>
								) : null}
							</g>
						);
					})}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			{showGroupLegend ? (
				<div className="dvc-legend">
					<div className="dvc-legend-chips">
						{groups.map((group, index) => (
							<span key={group} className="dvc-legend-swatch-label">
								<i className="dvc-legend-swatch" style={{ background: colors[index % colors.length] ?? accent }} />
								{group}
							</span>
						))}
					</div>
				</div>
			) : null}
		</figure>
	);
}

function RippleScatterChart({
	points,
	label,
	xName,
	yName,
	domainX,
	domainY,
	xInterval,
	yInterval,
	accent,
	colors,
	formatX,
	formatY,
	sizeName = "规模",
	formatSize,
	showLabels = false,
	tone = "auto",
	emptyLabel = "暂无散点数据",
	className,
}: ScatterChartProps) {
	const palette = useEChartPalette(tone === "dark" ? "datav" : "app");
	const valid = useMemo(() => points.filter((point) => Number.isFinite(point.x) && Number.isFinite(point.y)), [points]);
	const option = useMemo(
		() =>
			scatterRippleOption(palette, valid, {
				xName,
				yName,
				domainX,
				domainY,
				xInterval,
				yInterval,
				accent,
				colors,
				formatX,
				formatY,
				sizeName,
				formatSize,
				showLabels,
			}),
		[
			accent,
			colors,
			domainX,
			domainY,
			formatSize,
			formatX,
			formatY,
			palette,
			sizeName,
			showLabels,
			valid,
			xInterval,
			xName,
			yInterval,
			yName,
		],
	);
	if (!valid.length) {
		return (
			<figure className={`dvc-figure dvc-scatter-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}
	return (
		<EChartCanvas option={option} ariaLabel={label} animationKey="scatter-ripple" height="100%" className={className} />
	);
}

/** 散点图入口:`effect` 切换 ECharts 涟漪散点,其余走 DataV SVG 散点;两者共用同一份 points 口径。 */
export function ScatterChart(props: ScatterChartProps) {
	return props.effect ? <RippleScatterChart {...props} /> : <PointScatterChart {...props} />;
}
