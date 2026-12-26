// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useId, useMemo, useRef, useState } from "react";
import { categoryBarDomain, clamp, estimateTextWidth, fitText, sortCategories, stackOffsets } from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import "./datav-charts.css";

/** 柱状图分类值；id 缺省时用标签 + 下标生成稳定键。 */
export interface BarCategory {
	id?: string;
	label: string;
	value: number;
	color?: string;
}

/** 与 categories 等长对齐的附加序列；提供后按 group / stack 渲染。 */
export interface BarSeries {
	name: string;
	values: number[];
	color?: string;
}

/**
 * 柱状/条形图：纵向柱、横向条、胶囊排行、分组与堆叠共用一个数据模型——
 * 分类 × 序列 → 长度正比于数值的条，差异只在方向、形状与排布。
 */
export interface BarChartProps {
	label: string;
	categories: BarCategory[];
	series?: BarSeries[];
	/** 多序列时堆叠；否则分组并列。 */
	stack?: boolean;
	/** 主序列名称（tooltip 与图例）。 */
	seriesName?: string;
	orientation?: "vertical" | "horizontal";
	/** bar 矩形条；capsule 两端半圆的胶囊条（排行榜常用）。 */
	shape?: "bar" | "capsule";
	sort?: "none" | "asc" | "desc";
	/** 显式坐标轴最大值；默认按数据取整。 */
	max?: number;
	showValues?: boolean;
	showAxis?: boolean;
	showLegend?: boolean;
	/** 横向排行时在标签前显示名次。 */
	showRank?: boolean;
	/** 胶囊条背部轨道。 */
	showTrack?: boolean;
	/** 高亮最大值。 */
	highlightMax?: boolean;
	/** 显式高亮某几个分类（值分类 id）。 */
	highlight?: string[];
	/** 高亮时其余条使用的淡色（缺省保留原色，仅降低不透明度）。 */
	mutedColor?: string;
	accent?: string;
	colors?: string[];
	/** 单条厚度占槽位的比例（0–1）。 */
	barRatio?: number;
	unit?: string;
	formatValue?: (value: number) => string;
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
const VIEW = { width: 320, height: 188 };
const grouped = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });

export function BarChart({
	label,
	categories,
	series,
	stack = false,
	seriesName = "数值",
	orientation = "vertical",
	shape = "bar",
	sort = "none",
	max,
	showValues = true,
	showAxis = true,
	showLegend,
	showRank = false,
	showTrack = shape === "capsule",
	highlightMax = false,
	highlight,
	mutedColor,
	accent = FALLBACK_COLORS[0],
	colors = FALLBACK_COLORS,
	barRatio = 0.58,
	unit = "",
	formatValue,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无分类数据",
	ref,
	className,
}: BarChartProps) {
	const uid = useId();
	const tip = useChartTip();
	const groupRefs = useRef<Array<SVGGElement | null>>([]);
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const current = active !== undefined ? active : ownActive;

	const model = useMemo(() => {
		const extras = series ?? [];
		const seriesCount = extras.length + 1;
		const unsorted = categories.map((category, index) => {
			const values = [category.value, ...extras.map((item) => item.values[index] ?? 0)].map((value) =>
				Number.isFinite(value) && value > 0 ? value : 0,
			);
			return {
				key: category.id ?? `${category.label}-${index}`,
				label: category.label,
				value: values[0],
				category,
				values,
				total: values.reduce((sum, value) => sum + value, 0),
			};
		});
		const sorted = sortCategories(unsorted, sort, (item) => item.total);
		const bySeries = Array.from({ length: seriesCount }, (_, seriesIndex) =>
			sorted.map((item) => item.values[seriesIndex]),
		);
		const offsets = stack ? stackOffsets(bySeries) : null;
		const metrics = sorted.map((item) => (stack ? item.total : Math.max(...item.values)));
		const primaryMetrics = sorted.map((item) => (stack ? item.total : item.values[0]));
		const maxIndex = primaryMetrics.reduce(
			(best, value, index) => (best === -1 || value > primaryMetrics[best] ? index : best),
			-1,
		);
		const domain = categoryBarDomain(metrics, max);
		const names = [seriesName, ...extras.map((item) => item.name)];
		const swatches = [
			colors[0] ?? accent,
			...extras.map(
				(item, index) =>
					item.color ?? colors[(index + 1) % colors.length] ?? FALLBACK_COLORS[(index + 1) % FALLBACK_COLORS.length],
			),
		];
		return {
			sorted,
			offsets,
			domain,
			maxIndex,
			names,
			swatches,
			seriesCount,
			total: sorted.reduce((sum, item) => sum + item.total, 0),
		};
	}, [categories, series, stack, seriesName, sort, max, accent, colors]);

	const format = (value: number) => (formatValue ? formatValue(value) : `${grouped.format(value)}${unit}`);
	const setActive = (key: string | null) => {
		if (active === undefined) setOwnActive(key);
		if (key !== current) onActiveChange?.(key);
	};

	const colorOf = (seriesIndex: number, index: number) => {
		const item = model.sorted[index];
		if (!item) return accent;
		if (seriesIndex === 0) return item.category.color ?? colors[0] ?? accent;
		const extra = (series ?? [])[seriesIndex - 1];
		return extra?.color ?? colors[seriesIndex % colors.length] ?? FALLBACK_COLORS[seriesIndex % FALLBACK_COLORS.length];
	};

	const isHighlighted = (index: number, key: string) =>
		(highlight?.includes(key) ?? false) || (highlightMax && index === model.maxIndex);
	const hasExplicitHighlight = Boolean(highlight?.length);
	const groupOpacity = (index: number, key: string) => {
		if (current !== null) return current === key ? 1 : 0.34;
		if (hasExplicitHighlight) return isHighlighted(index, key) ? 1 : 0.42;
		if (highlightMax) return isHighlighted(index, key) ? 1 : 0.78;
		return 1;
	};
	const barFillColor = (seriesIndex: number, index: number, key: string) => {
		if (hasExplicitHighlight && mutedColor && !(highlight?.includes(key) ?? false)) return mutedColor;
		return colorOf(seriesIndex, index);
	};

	const linesFor = (index: number): ChartTipLine[] => {
		const item = model.sorted[index];
		if (!item) return [];
		const lines: ChartTipLine[] = item.values.map((value, seriesIndex) => ({
			color: colorOf(seriesIndex, index),
			label: model.names[seriesIndex],
			value: format(value),
		}));
		if (model.seriesCount > 1) {
			lines.push({ label: "合计", value: format(item.total) });
		} else {
			const share = model.total > 0 ? (item.total / model.total) * 100 : 0;
			lines.push({ label: "占合计", value: `${Math.round(share * 10) / 10}%` });
		}
		return lines;
	};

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
			groupRefs.current[index + delta]?.focus();
		}
	};

	if (!model.sorted.length) {
		return (
			<figure ref={ref} className={`dvc-figure dvc-bar-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}

	const vertical = orientation === "vertical";
	const domain = model.domain;
	const span = domain.max - domain.min || 1;
	const ratioOf = (value: number) => clamp((value - domain.min) / span, 0, 1);
	const capsule = shape === "capsule";
	const axisWidth = Math.max(...domain.ticks.map((tick) => estimateTextWidth(format(tick), 9))) + 10;
	const horizontalLeft = clamp(
		model.sorted.reduce((peak, item) => Math.max(peak, estimateTextWidth(item.label, 9)), 0) + (showRank ? 28 : 10) + 8,
		40,
		108,
	);
	const metrics = vertical
		? { left: showAxis ? clamp(axisWidth, 26, 68) : 10, right: 8, top: 16, bottom: 24 }
		: { left: horizontalLeft, right: showValues ? 44 : 10, top: 8, bottom: showAxis ? 22 : 8 };
	const plotWidth = VIEW.width - metrics.left - metrics.right;
	const plotHeight = VIEW.height - metrics.top - metrics.bottom;
	const count = model.sorted.length;

	const xOf = (value: number) => metrics.left + ratioOf(value) * plotWidth;
	const yOf = (value: number) => metrics.top + plotHeight - ratioOf(value) * plotHeight;

	const renderGroup = (index: number) => {
		const item = model.sorted[index];
		if (!item) return null;
		const key = item.key;
		const isActive = current === key;
		const opacity = groupOpacity(index, key);
		const showAt = (event: PointerEvent<SVGGElement>) => tip.show(event, item.label, linesFor(index));
		const showFocus = (target: SVGGElement) => {
			const rect = target.getBoundingClientRect();
			tip.show(
				{ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 },
				item.label,
				linesFor(index),
			);
		};
		const shared = {
			ref: (node: SVGGElement | null) => {
				groupRefs.current[index] = node;
			},
			className: "dvc-focusable",
			tabIndex: 0,
			role: "button" as const,
			"aria-label": `${item.label}：${model.names
				.map((name, seriesIndex) => `${name} ${format(item.values[seriesIndex])}`)
				.join("，")}`,
			"aria-pressed": isActive,
			style: { opacity, transition: "opacity 160ms ease" },
			onPointerEnter: showAt,
			onPointerMove: showAt,
			onPointerLeave: tip.hide,
			onFocus: (event: { currentTarget: SVGGElement }) => showFocus(event.currentTarget),
			onBlur: tip.hide,
			onClick: () => setActive(isActive ? null : key),
			onKeyDown: (event: KeyboardEvent<SVGGElement>) => handleKey(event, index, key),
		};

		if (vertical) {
			const slot = plotWidth / count;
			const groupWidth = slot * barRatio;
			const groupLeft = metrics.left + index * slot + (slot - groupWidth) / 2;
			const singleWidth = capsule ? Math.min(18, Math.max(6, groupWidth)) : Math.min(30, Math.max(8, groupWidth));
			const barWidth =
				model.seriesCount > 1 && !stack ? Math.max(3, (groupWidth * 0.9) / model.seriesCount) : singleWidth;
			const bars = item.values.map((value, seriesIndex) => {
				const start = model.offsets ? (model.offsets[seriesIndex]?.[index] ?? 0) : 0;
				const end = start + value;
				const yBottom = yOf(start);
				const yTop = yOf(end);
				const height = Math.max(1.5, yBottom - yTop);
				const x =
					model.seriesCount > 1 && !stack
						? groupLeft + seriesIndex * barWidth + (groupWidth - barWidth * model.seriesCount) / 2
						: metrics.left + index * slot + (slot - barWidth) / 2;
				const color = barFillColor(seriesIndex, index, key);
				const gradientId = `${uid}-bar-${index}-${seriesIndex}`;
				return (
					<g key={seriesIndex}>
						<defs>
							<linearGradient id={gradientId} x1="0" x2="0" y1="1" y2="0">
								<stop offset="0%" stopColor={color} stopOpacity={0.4} />
								<stop offset="100%" stopColor={color} stopOpacity={0.96} />
							</linearGradient>
						</defs>
						{showTrack && capsule ? (
							<rect
								className="dvc-bar-track"
								x={x}
								y={metrics.top}
								width={barWidth}
								height={plotHeight}
								rx={barWidth / 2}
							/>
						) : null}
						<rect
							className="dvc-focus-target dvc-rise"
							x={x}
							y={yTop}
							width={barWidth}
							height={height}
							rx={capsule ? barWidth / 2 : 2.5}
							fill={`url(#${gradientId})`}
							stroke={isActive ? "var(--dvc-text)" : color}
							strokeWidth={isActive ? 1.4 : 0.7}
							style={{ animationDelay: `${(index * model.seriesCount + seriesIndex) * 0.03}s` }}
						/>
					</g>
				);
			});
			const primaryTop = yOf(item.values[0]);
			const stackTop = yOf(model.sorted[index].values.reduce((sum, value) => sum + value, 0));
			const valueY = (stack || model.seriesCount === 1 ? stackTop : primaryTop) - 4;
			return (
				<g key={key} {...shared}>
					<rect x={metrics.left + index * slot} y={metrics.top} width={slot} height={plotHeight} fill="transparent" />
					{bars}
					{showValues &&
						(!stack && model.seriesCount > 1 && barWidth >= 7 ? (
							item.values.map((value, seriesIndex) => {
								const text = format(value);
								if (estimateTextWidth(text, 6.8) > barWidth * 1.25) return null;
								const color = colorOf(seriesIndex, index);
								const x =
									groupLeft + seriesIndex * barWidth + (groupWidth - barWidth * model.seriesCount) / 2 + barWidth / 2;
								return (
									<text
										key={seriesIndex}
										className="dvc-axis-strong"
										x={x}
										y={yOf(value) - 3}
										textAnchor="middle"
										style={{ fontSize: 6.8, fill: color }}
									>
										{text}
									</text>
								);
							})
						) : (
							<text
								className="dvc-axis-strong"
								x={metrics.left + (index + 0.5) * slot}
								y={valueY}
								textAnchor="middle"
								style={{ fontSize: 8.5 }}
							>
								{format(stack ? item.total : item.values[0])}
							</text>
						))}
					<text
						className="dvc-axis-text"
						x={metrics.left + (index + 0.5) * slot}
						y={VIEW.height - 8}
						textAnchor="middle"
					>
						{fitText(item.label, vertical ? plotWidth / count - 4 : metrics.left - (showRank ? 22 : 8), 9)}
					</text>
				</g>
			);
		}

		const slot = plotHeight / count;
		const thickness = capsule ? Math.min(14, Math.max(5, slot * barRatio)) : Math.min(18, Math.max(6, slot * barRatio));
		const rowTop = metrics.top + index * slot;
		const barThickness =
			model.seriesCount > 1 && !stack ? Math.max(2.5, (thickness * 0.92) / model.seriesCount) : thickness;
		const bars = item.values.map((value, seriesIndex) => {
			const start = model.offsets ? (model.offsets[seriesIndex]?.[index] ?? 0) : 0;
			const end = start + value;
			const x = xOf(start);
			const width = Math.max(1.5, xOf(end) - x);
			const y =
				model.seriesCount > 1 && !stack
					? rowTop + (slot - thickness) / 2 + seriesIndex * barThickness
					: rowTop + (slot - barThickness) / 2;
			const color = barFillColor(seriesIndex, index, key);
			const gradientId = `${uid}-hbar-${index}-${seriesIndex}`;
			return (
				<g key={seriesIndex}>
					<defs>
						<linearGradient id={gradientId} x1="0" x2="1" y1="0" y2="0">
							<stop offset="0%" stopColor={color} stopOpacity={0.4} />
							<stop offset="100%" stopColor={color} stopOpacity={0.96} />
						</linearGradient>
					</defs>
					{showTrack && capsule ? (
						<rect
							className="dvc-bar-track"
							x={metrics.left}
							y={y}
							width={plotWidth}
							height={barThickness}
							rx={barThickness / 2}
						/>
					) : null}
					<rect
						className="dvc-focus-target dvc-grow-x"
						x={x}
						y={y}
						width={width}
						height={barThickness}
						rx={capsule ? barThickness / 2 : 2.5}
						fill={`url(#${gradientId})`}
						stroke={isActive ? "var(--dvc-text)" : color}
						strokeWidth={isActive ? 1.4 : 0.7}
						style={{ animationDelay: `${(index * model.seriesCount + seriesIndex) * 0.03}s` }}
					/>
				</g>
			);
		});
		const centerY = rowTop + slot / 2;
		const valueX = Math.min(
			VIEW.width - 6,
			metrics.left + ratioOf(stack ? item.total : item.values[0]) * plotWidth + 4,
		);
		return (
			<g key={key} {...shared}>
				<rect x={0} y={rowTop} width={VIEW.width} height={slot} fill="transparent" />
				{showRank ? (
					<g>
						<circle
							cx={11}
							cy={centerY}
							r={6}
							fill={isHighlighted(index, key) ? model.swatches[0] : "none"}
							stroke={isHighlighted(index, key) ? "none" : "var(--dvc-line)"}
							strokeWidth={0.8}
						/>
						<text
							x={11}
							y={centerY + 2.6}
							textAnchor="middle"
							style={{
								fontSize: 7.5,
								fontWeight: 700,
								fill: isHighlighted(index, key) ? "var(--ink)" : "var(--dvc-muted)",
							}}
						>
							{index + 1}
						</text>
					</g>
				) : null}
				<text className="dvc-axis-text" x={metrics.left - 6} y={centerY + 3} textAnchor="end">
					{fitText(item.label, vertical ? plotWidth / count - 4 : metrics.left - (showRank ? 22 : 8), 9)}
				</text>
				{bars}
				{showValues ? (
					model.seriesCount > 1 && !stack && barThickness >= 7 ? (
						item.values.map((value, seriesIndex) => (
							<text
								key={seriesIndex}
								className="dvc-axis-strong"
								x={Math.min(VIEW.width - 4, xOf(value) + 3)}
								y={rowTop + (slot - thickness) / 2 + seriesIndex * barThickness + barThickness / 2 + 2.6}
								style={{ fontSize: 6.8, fill: colorOf(seriesIndex, index) }}
							>
								{format(value)}
							</text>
						))
					) : (
						<text className="dvc-axis-strong" x={valueX} y={centerY + 3} style={{ fontSize: 8.5 }}>
							{format(stack ? item.total : item.values[0])}
						</text>
					)
				) : null}
			</g>
		);
	};

	const showSeriesLegend = showLegend ?? model.seriesCount > 1;

	return (
		<figure ref={ref} className={`dvc-figure dvc-bar-chart ${className ?? ""}`} data-tone={tone} aria-label={label}>
			<div className="dvc-plot" ref={tip.ref}>
				<svg
					viewBox={`0 0 ${VIEW.width} ${VIEW.height}`}
					className="dvc-svg"
					preserveAspectRatio="xMidYMid meet"
					role="img"
					aria-label={`${label}：${model.sorted.map((item) => `${item.label} ${format(item.total)}`).join("，")}`}
					onPointerLeave={tip.hide}
				>
					{showAxis
						? domain.ticks.map((tick) => {
								if (vertical) {
									const y = yOf(tick);
									return (
										<g key={tick}>
											<line className="dvc-grid-line" x1={metrics.left} x2={VIEW.width - metrics.right} y1={y} y2={y} />
											<text className="dvc-axis-text" x={metrics.left - 6} y={y + 3} textAnchor="end">
												{format(tick)}
											</text>
										</g>
									);
								}
								const x = xOf(tick);
								return (
									<g key={tick}>
										<line className="dvc-grid-line" x1={x} x2={x} y1={metrics.top} y2={VIEW.height - metrics.bottom} />
										<text className="dvc-axis-text" x={x} y={VIEW.height - 7} textAnchor="middle">
											{format(tick)}
										</text>
									</g>
								);
							})
						: null}
					{model.sorted.map((_, index) => renderGroup(index))}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			{showSeriesLegend ? (
				<div className="dvc-legend">
					<div className="dvc-legend-chips">
						{model.names.map((name, seriesIndex) => (
							<span key={name} className="dvc-legend-swatch-label">
								<i className="dvc-legend-swatch" style={{ background: model.swatches[seriesIndex] }} />
								{name}
							</span>
						))}
					</div>
				</div>
			) : null}
		</figure>
	);
}
