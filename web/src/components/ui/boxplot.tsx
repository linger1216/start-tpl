// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useId, useMemo, useRef, useState } from "react";
import { type BoxplotStats, clipText, computeBoxplotStats, niceTicks } from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import "./datav-charts.css";

export interface BoxplotSummary {
	min: number;
	q1: number;
	median: number;
	q3: number;
	max: number;
	whiskerLow?: number;
	whiskerHigh?: number;
	outliers?: number[];
	count?: number;
}

export interface BoxplotGroup {
	id: string;
	label: string;
	/** 原始观测值，组件内计算四分位与离群点。 */
	values?: number[];
	/** 已聚合的五数概括；与 values 同时提供时优先生效。 */
	summary?: BoxplotSummary;
	color?: string;
}

export interface BoxplotProps {
	groups: BoxplotGroup[];
	label: string;
	unit?: string;
	formatValue?: (value: number) => string;
	/** 纵轴取值范围；默认由数据与离群点自动取整。 */
	domain?: [number, number];
	/** 须长度系数（IQR 的倍数），默认 1.5。 */
	whisker?: number;
	/** 箱体宽度（viewBox 单位）；缺省按槽位自适应，蜡烛图取细。 */
	boxWidth?: number;
	showOutliers?: boolean;
	colors?: string[];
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
const grouped = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });
const PLOT = { width: 320, height: 188, left: 34, right: 10, top: 12, bottom: 26 };

function summaryStats(summary: BoxplotSummary): BoxplotStats {
	return {
		min: summary.min,
		max: summary.max,
		q1: summary.q1,
		median: summary.median,
		q3: summary.q3,
		whiskerLow: summary.whiskerLow ?? summary.min,
		whiskerHigh: summary.whiskerHigh ?? summary.max,
		outliers: summary.outliers ?? [],
		count: summary.count ?? 0,
	};
}

export function Boxplot({
	groups,
	label,
	unit = "",
	formatValue,
	domain,
	whisker = 1.5,
	boxWidth: boxWidthProp,
	showOutliers = true,
	colors = FALLBACK_COLORS,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无分布数据",
	ref,
	className,
}: BoxplotProps) {
	const uid = useId();
	const figureRef = useRef<HTMLElement | null>(null);
	const groupRefs = useRef<Array<SVGGElement | null>>([]);
	const tip = useChartTip();
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const current = active !== undefined ? active : ownActive;

	const model = useMemo(() => {
		const resolved = groups.map((group, index) => {
			const stats = group.summary ? summaryStats(group.summary) : computeBoxplotStats(group.values ?? [], whisker);
			return {
				group,
				stats,
				color: group.color ?? colors[index % colors.length],
				valid: Boolean(group.summary) || stats.count > 0,
			};
		});
		const visible = resolved.filter((item) => item.valid);
		if (!visible.length) return { resolved, valid: resolved, axis: null };
		const lows = visible.map((item) => item.stats.min);
		const highs = visible.map((item) => item.stats.max);
		const axis = niceTicks(domain?.[0] ?? Math.min(...lows), domain?.[1] ?? Math.max(...highs), 4);
		return { resolved, valid: visible, axis };
	}, [groups, colors, domain, whisker]);

	const format = (value: number) => (formatValue ? formatValue(value) : `${grouped.format(value)}${unit}`);
	const setActive = (id: string | null) => {
		if (active === undefined) setOwnActive(id);
		if (id !== current) onActiveChange?.(id);
	};

	const plotWidth = PLOT.width - PLOT.left - PLOT.right;
	const plotHeight = PLOT.height - PLOT.top - PLOT.bottom;
	const slot = model.resolved.length ? plotWidth / Math.max(1, model.resolved.length) : plotWidth;
	/** 蜡烛图取细：默认不超过槽位的 26%，显式 boxWidth 优先。 */
	const boxWidth = boxWidthProp ?? Math.min(14, Math.max(7, slot * 0.26));
	const capWidth = boxWidth * 0.56;
	const axis = model.axis;
	const range = axis ? axis.max - axis.min || 1 : 1;
	const yOf = (value: number) => PLOT.top + (1 - (value - (axis?.min ?? 0)) / range) * plotHeight;

	const linesFor = (stats: BoxplotStats): ChartTipLine[] => {
		const lines: ChartTipLine[] = [
			{ label: "最大", value: format(stats.max) },
			{ label: "上四分位", value: format(stats.q3) },
			{ label: "中位数", value: format(stats.median) },
			{ label: "下四分位", value: format(stats.q1) },
			{ label: "最小", value: format(stats.min) },
		];
		if (showOutliers && stats.outliers.length) {
			lines.push({ label: "离群点", value: `${stats.outliers.length} 个` });
		}
		if (stats.count) lines.push({ label: "样本数", value: String(stats.count) });
		return lines;
	};

	const showAt = (event: PointerEvent<SVGGElement>, group: BoxplotGroup, stats: BoxplotStats) => {
		tip.show(event, group.label, linesFor(stats));
	};
	const showByFocus = (target: SVGGElement, group: BoxplotGroup, stats: BoxplotStats) => {
		const rect = target.getBoundingClientRect();
		tip.show(
			{ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 },
			group.label,
			linesFor(stats),
		);
	};

	const handleKey = (event: KeyboardEvent<SVGGElement>, index: number, id: string) => {
		if (event.key === "Enter" || event.key === " ") {
			event.preventDefault();
			setActive(current === id ? null : id);
		} else if (event.key === "Escape") {
			setActive(null);
		} else if (event.key === "ArrowRight" || event.key === "ArrowLeft") {
			event.preventDefault();
			const next = index + (event.key === "ArrowRight" ? 1 : -1);
			groupRefs.current[next]?.focus();
		}
	};

	const ariaLabel = `${label}：${model.valid.map((item) => `${item.group.label}中位数 ${format(item.stats.median)}`).join("，")}`;

	return (
		<figure
			ref={(node) => {
				figureRef.current = node;
				if (typeof ref === "function") ref(node);
				else if (ref) (ref as { current: HTMLElement | null }).current = node;
			}}
			className={`dvc-figure dvc-boxplot ${className ?? ""}`}
			data-tone={tone}
			aria-label={label}
		>
			{!axis ? (
				<div className="dvc-empty">{emptyLabel}</div>
			) : (
				<div className="dvc-plot" ref={tip.ref}>
					<svg
						viewBox={`0 0 ${PLOT.width} ${PLOT.height}`}
						className="dvc-svg"
						role="img"
						aria-label={ariaLabel}
						onPointerLeave={tip.hide}
					>
						<defs>
							{model.resolved.map((item, index) => (
								<linearGradient key={item.group.id} id={`${uid}-fill-${index}`} x1="0" x2="0" y1="0" y2="1">
									<stop offset="0%" stopColor={item.color} stopOpacity={0.72} />
									<stop offset="100%" stopColor={item.color} stopOpacity={0.28} />
								</linearGradient>
							))}
						</defs>
						{axis.ticks.map((tick) => (
							<g key={tick}>
								<line
									className="dvc-grid-line"
									x1={PLOT.left}
									x2={PLOT.width - PLOT.right}
									y1={yOf(tick)}
									y2={yOf(tick)}
								/>
								<text className="dvc-axis-text" x={PLOT.left - 6} y={yOf(tick) + 3} textAnchor="end">
									{format(tick)}
								</text>
							</g>
						))}
						{model.resolved.map((item, index) => {
							const { group, stats, color, valid } = item;
							const cx = PLOT.left + (index + 0.5) * slot;
							if (!valid) {
								return (
									<text
										key={group.id}
										className="dvc-axis-text"
										x={cx}
										y={PLOT.top + plotHeight / 2}
										textAnchor="middle"
									>
										无数据
									</text>
								);
							}
							const dim = current !== null && current !== group.id;
							const yTop = yOf(stats.q3);
							const yBottom = yOf(stats.q1);
							const boxHeight = Math.max(2, yBottom - yTop);
							const yMedian = yOf(stats.median);
							const yHigh = yOf(stats.whiskerHigh);
							const yLow = yOf(stats.whiskerLow);
							return (
								<g
									key={group.id}
									ref={(node) => {
										groupRefs.current[index] = node;
									}}
									className="dvc-focusable"
									tabIndex={0}
									role="button"
									aria-label={`${group.label}：中位数 ${format(stats.median)}，最大 ${format(stats.max)}，最小 ${format(stats.min)}`}
									aria-pressed={current === group.id}
									style={{ opacity: dim ? 0.32 : 1, transition: "opacity 160ms ease" }}
									onPointerEnter={(event) => showAt(event, group, stats)}
									onPointerMove={(event) => showAt(event, group, stats)}
									onPointerLeave={tip.hide}
									onFocus={(event) => showByFocus(event.currentTarget, group, stats)}
									onBlur={tip.hide}
									onClick={() => setActive(current === group.id ? null : group.id)}
									onKeyDown={(event) => handleKey(event, index, group.id)}
								>
									<rect x={PLOT.left + index * slot} y={PLOT.top} width={slot} height={plotHeight} fill="transparent" />
									<line
										x1={cx}
										x2={cx}
										y1={yHigh}
										y2={yTop}
										style={{ stroke: color }}
										strokeWidth={1.1}
										strokeLinecap="round"
									/>
									<line
										x1={cx}
										x2={cx}
										y1={yBottom}
										y2={yLow}
										style={{ stroke: color }}
										strokeWidth={1.1}
										strokeLinecap="round"
									/>
									<line
										x1={cx - capWidth}
										x2={cx + capWidth}
										y1={yHigh}
										y2={yHigh}
										style={{ stroke: color }}
										strokeWidth={1.1}
										strokeLinecap="round"
									/>
									<line
										x1={cx - capWidth}
										x2={cx + capWidth}
										y1={yLow}
										y2={yLow}
										style={{ stroke: color }}
										strokeWidth={1.1}
										strokeLinecap="round"
									/>
									<rect
										className="dvc-reveal"
										x={cx - boxWidth / 2}
										y={yTop}
										width={boxWidth}
										height={boxHeight}
										rx={2.5}
										style={{ fill: `url(#${uid}-fill-${index})`, stroke: color }}
										strokeWidth={1}
									/>
									<line
										x1={cx - boxWidth / 2}
										x2={cx + boxWidth / 2}
										y1={yMedian}
										y2={yMedian}
										style={{ stroke: color }}
										strokeWidth={1.8}
										strokeLinecap="round"
									/>
									{showOutliers
										? stats.outliers.map((value, pointIndex) => (
												<circle
													key={`${value}-${pointIndex}`}
													cx={cx}
													cy={yOf(value)}
													r={1.7}
													style={{ fill: color, opacity: 0.82 }}
												/>
											))
										: null}
									<rect
										className="dvc-focus-target"
										x={cx - boxWidth / 2 - 2}
										y={Math.min(yTop, yHigh) - 2}
										width={boxWidth + 4}
										height={Math.max(yBottom, yLow) - Math.min(yTop, yHigh) + 4}
										rx={4}
										fill="none"
										stroke="none"
										style={{ pointerEvents: "none" }}
									/>
									<text className="dvc-axis-text" x={cx} y={PLOT.height - 8} textAnchor="middle">
										{clipText(group.label, Math.floor(slot / 9))}
									</text>
								</g>
							);
						})}
						<line
							className="dvc-grid-line"
							x1={PLOT.left}
							x2={PLOT.width - PLOT.right}
							y1={PLOT.top + plotHeight}
							y2={PLOT.top + plotHeight}
						/>
					</svg>
					<ChartTip tip={tip.tip} />
				</div>
			)}
		</figure>
	);
}
