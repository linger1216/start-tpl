// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useId, useMemo, useRef, useState } from "react";
import { clamp, clipText, funnelMetrics } from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import "./datav-charts.css";

export interface FunnelStage {
	id?: string;
	label: string;
	value: number;
	color?: string;
}

export interface FunnelChartProps {
	stages: FunnelStage[];
	label: string;
	unit?: string;
	formatValue?: (value: number) => string;
	/** 漏斗方向：vertical 自上而下，horizontal 自左向右。 */
	orientation?: "vertical" | "horizontal";
	showConversion?: boolean;
	showPercent?: boolean;
	showValue?: boolean;
	/** 非零阶段的视觉最小宽度/高度比例，避免小值几乎不可见。 */
	minRatio?: number;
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
const VIEW = { width: 320, height: 188 };
const grouped = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });

function percentText(ratio: number): string {
	return `${Math.round(ratio * 1000) / 10}%`;
}

export function FunnelChart({
	stages,
	label,
	unit = "",
	formatValue,
	orientation = "vertical",
	showConversion = true,
	showPercent = true,
	showValue = true,
	minRatio = 0.16,
	colors = FALLBACK_COLORS,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无漏斗数据",
	ref,
	className,
}: FunnelChartProps) {
	const uid = useId();
	const tip = useChartTip();
	const stageRefs = useRef<Array<SVGGElement | null>>([]);
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const current = active !== undefined ? active : ownActive;

	const items = useMemo(() => {
		const metrics = funnelMetrics(stages.map((stage) => stage.value));
		return stages.map((stage, index) => ({
			...stage,
			key: stage.id ?? `${stage.label}-${index}`,
			color: stage.color ?? colors[index % colors.length],
			metric: metrics[index] ?? { ratio: 0, share: 0, stepRate: null },
			index,
		}));
	}, [stages, colors]);

	const format = (value: number) => (formatValue ? formatValue(value) : `${grouped.format(value)}${unit}`);
	const setActive = (id: string | null) => {
		if (active === undefined) setOwnActive(id);
		if (id !== current) onActiveChange?.(id);
	};

	const linesFor = (item: (typeof items)[number]): ChartTipLine[] => {
		const lines: ChartTipLine[] = [{ color: item.color, label: "数量", value: format(item.value) }];
		if (showPercent) lines.push({ label: "占首环节", value: percentText(item.metric.ratio) });
		if (showConversion) {
			lines.push({ label: "环节转化", value: item.metric.stepRate === null ? "—" : percentText(item.metric.stepRate) });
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
			stageRefs.current[index + delta]?.focus();
		}
	};

	if (!items.length) {
		return (
			<figure ref={ref} className={`dvc-figure dvc-funnel ${className ?? ""}`} data-tone={tone} aria-label={label}>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}

	const visual = (ratio: number) => (ratio <= 0 ? 0 : clamp(minRatio + (1 - minRatio) * clamp(ratio, 0, 1), 0, 1));
	const count = items.length;
	const vertical = orientation === "vertical";
	const top = 10;
	const plotHeight = VIEW.height - top - 12;
	const slotHeight = plotHeight / count;
	const cx = 160;
	const maxHalfVertical = 74;
	const labelX = 74;
	const valueX = 246;

	return (
		<figure ref={ref} className={`dvc-figure dvc-funnel ${className ?? ""}`} data-tone={tone} aria-label={label}>
			<div className="dvc-plot" ref={tip.ref}>
				<svg
					viewBox={`0 0 ${VIEW.width} ${VIEW.height}`}
					className="dvc-svg"
					preserveAspectRatio="xMidYMid meet"
					role="img"
					aria-label={`${label}：${items.map((item) => `${item.label} ${format(item.value)}`).join("，")}`}
					onPointerLeave={tip.hide}
				>
					<defs>
						{items.map((item, index) => (
							<linearGradient key={item.key} id={`${uid}-funnel-${index}`} x1="0" x2="1" y1="0" y2="0">
								<stop offset="0%" stopColor={item.color} stopOpacity={0.42} />
								<stop offset="50%" stopColor={item.color} stopOpacity={0.95} />
								<stop offset="100%" stopColor={item.color} stopOpacity={0.42} />
							</linearGradient>
						))}
					</defs>
					{items.map((item, index) => {
						const dim = current !== null && current !== item.key;
						const isActive = current === item.key;
						const ratioTop = visual(item.metric.ratio);
						const nextRatio = items[index + 1]?.metric.ratio ?? item.metric.ratio * 0.78;
						const ratioBottom = visual(nextRatio);
						const showAt = (event: PointerEvent<SVGGElement>) => tip.show(event, item.label, linesFor(item));
						const showFocus = (target: SVGGElement) => {
							const rect = target.getBoundingClientRect();
							tip.show(
								{ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 },
								item.label,
								linesFor(item),
							);
						};
						const valueText = showValue ? format(item.value) : "";
						const subText =
							showConversion && item.metric.stepRate !== null ? `环节转化 ${percentText(item.metric.stepRate)}` : "";

						if (vertical) {
							const yTop = top + index * slotHeight + 2;
							const yBottom = top + (index + 1) * slotHeight - 2;
							const halfTop = maxHalfVertical * ratioTop;
							const halfBottom = maxHalfVertical * ratioBottom;
							const points = `${cx - halfTop},${yTop} ${cx + halfTop},${yTop} ${cx + halfBottom},${yBottom} ${cx - halfBottom},${yBottom}`;
							return (
								<g
									key={item.key}
									ref={(node) => {
										stageRefs.current[index] = node;
									}}
									className="dvc-focusable"
									tabIndex={0}
									role="button"
									aria-label={`${item.label}：${format(item.value)}${showPercent ? `，占首环节 ${percentText(item.metric.ratio)}` : ""}`}
									aria-pressed={isActive}
									style={{ opacity: dim ? 0.34 : 1, transition: "opacity 160ms ease" }}
									onPointerEnter={showAt}
									onPointerMove={showAt}
									onPointerLeave={tip.hide}
									onFocus={(event) => showFocus(event.currentTarget)}
									onBlur={tip.hide}
									onClick={() => setActive(isActive ? null : item.key)}
									onKeyDown={(event) => handleKey(event, index, item.key)}
								>
									<rect x={0} y={top + index * slotHeight} width={VIEW.width} height={slotHeight} fill="transparent" />
									<polygon
										className="dvc-focus-target dvc-reveal"
										points={points}
										style={{ fill: `url(#${uid}-funnel-${index})` }}
										stroke={item.color}
										strokeWidth={1.1}
										strokeOpacity={0.9}
									/>
									<text className="dvc-axis-strong" x={labelX} y={(yTop + yBottom) / 2 + 3} textAnchor="end">
										{clipText(item.label, 7)}
									</text>
									{showValue || showPercent ? (
										<text className="dvc-axis-strong" x={valueX} y={(yTop + yBottom) / 2 + (subText ? -1 : 3)}>
											{showValue ? valueText : ""}
											{showValue && showPercent ? " " : ""}
											{showPercent ? (
												<tspan className="dvc-axis-text" dx={showValue ? 3 : 0}>
													{percentText(item.metric.ratio)}
												</tspan>
											) : null}
										</text>
									) : null}
									{subText ? (
										<text className="dvc-axis-text" x={valueX} y={(yTop + yBottom) / 2 + 10}>
											{subText}
										</text>
									) : null}
								</g>
							);
						}

						const x0 = 8 + index * ((VIEW.width - 16) / count) + 2;
						const x1 = 8 + (index + 1) * ((VIEW.width - 16) / count) - 2;
						const centerY = 83;
						const maxHalf = 52;
						const halfLeft = maxHalf * ratioTop;
						const halfRight = maxHalf * ratioBottom;
						const points = `${x0},${centerY - halfLeft} ${x1},${centerY - halfRight} ${x1},${centerY + halfRight} ${x0},${centerY + halfLeft}`;
						return (
							<g
								key={item.key}
								ref={(node) => {
									stageRefs.current[index] = node;
								}}
								className="dvc-focusable"
								tabIndex={0}
								role="button"
								aria-label={`${item.label}：${format(item.value)}${showPercent ? `，占首环节 ${percentText(item.metric.ratio)}` : ""}`}
								aria-pressed={isActive}
								style={{ opacity: dim ? 0.34 : 1, transition: "opacity 160ms ease" }}
								onPointerEnter={showAt}
								onPointerMove={showAt}
								onPointerLeave={tip.hide}
								onFocus={(event) => showFocus(event.currentTarget)}
								onBlur={tip.hide}
								onClick={() => setActive(isActive ? null : item.key)}
								onKeyDown={(event) => handleKey(event, index, item.key)}
							>
								<rect x={x0} y={0} width={Math.max(1, x1 - x0)} height={VIEW.height} fill="transparent" />
								<polygon
									className="dvc-focus-target dvc-reveal"
									points={points}
									style={{ fill: `url(#${uid}-funnel-${index})` }}
									stroke={item.color}
									strokeWidth={1.1}
									strokeOpacity={0.9}
								/>
								<text className="dvc-axis-strong" x={(x0 + x1) / 2} y={145} textAnchor="middle">
									{clipText(item.label, Math.max(2, Math.floor((x1 - x0) / 9)))}
								</text>
								{showValue ? (
									<text
										className="dvc-axis-text"
										x={(x0 + x1) / 2}
										y={157}
										textAnchor="middle"
										style={{ fill: "var(--dvc-text)", fontWeight: 600 }}
									>
										{format(item.value)}
									</text>
								) : null}
								{showConversion && item.metric.stepRate !== null ? (
									<text
										className="dvc-axis-text"
										x={(x0 + x1) / 2}
										y={169}
										textAnchor="middle"
										style={{ fontSize: 7.5 }}
									>
										转化 {percentText(item.metric.stepRate)}
									</text>
								) : showPercent ? (
									<text
										className="dvc-axis-text"
										x={(x0 + x1) / 2}
										y={169}
										textAnchor="middle"
										style={{ fontSize: 7.5 }}
									>
										{percentText(item.metric.ratio)}
									</text>
								) : null}
							</g>
						);
					})}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
		</figure>
	);
}
