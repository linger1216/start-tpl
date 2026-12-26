// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import type { KeyboardEvent, PointerEvent, Ref } from "react";
import { useMemo, useRef, useState } from "react";
import {
	activityStats,
	buildMonthGrid,
	calendarGrid,
	calendarHeatLayout,
	type HeatDatum,
	type HeatLayoutModel,
	heatFill,
	heatScale,
	matrixHeatLayout,
	monthHeatLayout,
	resolveHeatMatrix,
} from "./chart-math";
import { ChartTip, type ChartTipLine, useChartTip } from "./chart-tooltip";
import "./datav-charts.css";

/**
 * 热力格：矩阵 / 年度日历 / 月度面板三种布局共用一套「格子 + 色阶 + 提示 + 键盘导航」。
 * 本质是同一件事——把数值映射成格子颜色，区别只在格子怎么排。
 */
export type HeatGridLayout = "matrix" | "calendar" | "month";

export interface HeatGridProps {
	label: string;
	/** 格子排布方式：matrix 行列矩阵，calendar 年度周历，month 单月面板。 */
	layout?: HeatGridLayout;
	/** matrix：行标签。 */
	rows?: string[];
	/** matrix：列标签。 */
	columns?: string[];
	/** matrix：二维数值矩阵，缺格用 null。 */
	values?: Array<Array<number | null>>;
	/** matrix：稀疏格列表，与 values 二选一。 */
	cells?: Array<{ row: string | number; column: string | number; value: number | null }>;
	/** calendar / month：按日期（YYYY-MM-DD）给出的数值。 */
	data?: HeatDatum[];
	/** calendar：可切换的年份列表；数据跨年时自动启用。 */
	years?: number[];
	/** calendar：受控年份；不传时由组件内部切换。 */
	year?: number;
	defaultYear?: number;
	onYearChange?: (year: number) => void;
	/** calendar：未按年份展示时的起止日期。 */
	start?: string;
	end?: string;
	/** month：受控月份（YYYY-MM）。 */
	month?: string;
	defaultMonth?: string;
	/** month：可切换的月份列表；内置上一月/下一月切换。 */
	months?: string[];
	onMonthChange?: (month: string) => void;
	weekStart?: 0 | 1;
	levels?: number;
	accent?: string;
	/** 格内显示数值（格子过小时自动省略）。 */
	showValues?: boolean;
	showLegend?: boolean;
	/** matrix：左侧行标签。 */
	showRowLabels?: boolean;
	/** matrix：底部列标签。 */
	showColumnLabels?: boolean;
	/** calendar：顶部月份标签。 */
	showMonthLabels?: boolean;
	/** calendar：左侧周几标签。 */
	showWeekdayLabels?: boolean;
	/** month：格内日期号。 */
	showDayNumbers?: boolean;
	/** calendar：累计、活跃天数与连续活跃统计。 */
	showStats?: boolean;
	unit?: string;
	formatValue?: (value: number) => string;
	tone?: "auto" | "light" | "dark";
	/** 受控选中格：矩阵为 `行:列`，日历与月度面板为日期。 */
	active?: string | null;
	defaultActive?: string | null;
	onActiveChange?: (key: string | null) => void;
	emptyLabel?: string;
	ref?: Ref<HTMLElement>;
	className?: string;
}

function monthTitle(month: string): string {
	const match = /^(\d{4})-(\d{2})$/.exec(month);
	if (!match) return month;
	return `${match[1]} 年 ${Number(match[2])} 月`;
}

export function HeatGrid({
	label,
	layout = "matrix",
	rows,
	columns,
	values,
	cells: sparseCells,
	data = [],
	years,
	year,
	defaultYear,
	onYearChange,
	start,
	end,
	month,
	defaultMonth,
	months,
	onMonthChange,
	weekStart = 1,
	levels = 5,
	accent = "var(--dvc-series-1)",
	showValues = false,
	showLegend = true,
	showRowLabels = true,
	showColumnLabels = true,
	showMonthLabels = true,
	showWeekdayLabels = true,
	showDayNumbers = true,
	showStats = true,
	unit = "",
	formatValue,
	tone = "auto",
	active,
	defaultActive = null,
	onActiveChange,
	emptyLabel = "暂无热力数据",
	ref,
	className,
}: HeatGridProps) {
	const tip = useChartTip();
	const cellRefs = useRef(new Map<string, SVGGElement>());
	const [ownActive, setOwnActive] = useState<string | null>(defaultActive);
	const [ownYear, setOwnYear] = useState<number | null>(defaultYear ?? null);
	const [ownMonth, setOwnMonth] = useState<string | null>(defaultMonth ?? null);
	const [focusKey, setFocusKey] = useState<string | null>(null);
	const current = active !== undefined ? active : ownActive;

	const yearOptions = useMemo(() => {
		if (layout !== "calendar") return [];
		if (years?.length) return years;
		const derived = [
			...new Set(data.map((item) => item.date.slice(0, 4)).filter((item) => /^\d{4}$/.test(item))),
		].sort();
		return derived.length > 1 ? derived.map(Number) : [];
	}, [layout, data, years]);
	const selectedYear = useMemo(() => {
		if (year !== undefined) return year;
		if (ownYear !== null) return ownYear;
		if (yearOptions.length) return yearOptions[yearOptions.length - 1];
		return undefined;
	}, [year, ownYear, yearOptions]);

	const monthOptions = useMemo(() => {
		if (layout !== "month") return [];
		if (months?.length) return months;
		return [...new Set(data.map((item) => item.date.slice(0, 7)).filter((item) => /^\d{4}-\d{2}$/.test(item)))].sort();
	}, [layout, data, months]);
	const selectedMonth = month ?? ownMonth ?? monthOptions[0] ?? "";

	const model = useMemo(() => {
		let grid: HeatLayoutModel;
		let scaleValues: number[];
		let stats: ReturnType<typeof activityStats> | null = null;
		if (layout === "matrix") {
			const matrix = resolveHeatMatrix({ rows, columns, values, cells: sparseCells });
			if (!matrix.cells.length) return null;
			grid = matrixHeatLayout(matrix, { showRowLabels, showColumnLabels });
			scaleValues = matrix.cells.map((cell) => cell.value ?? 0);
		} else if (layout === "calendar") {
			const scoped =
				selectedYear === undefined ? data : data.filter((item) => item.date.startsWith(`${selectedYear}-`));
			const calendar = calendarGrid(scoped, {
				year: selectedYear,
				start: selectedYear === undefined ? start : undefined,
				end: selectedYear === undefined ? end : undefined,
				weekStart,
			});
			if (!calendar.cells.length) return null;
			grid = calendarHeatLayout(calendar, { weekStart, showMonthLabels, showWeekdayLabels });
			scaleValues = scoped.map((item) => item.value);
			stats = showStats ? activityStats(scoped) : null;
		} else {
			const monthGrid = buildMonthGrid(data, selectedMonth, weekStart);
			if (!monthGrid.cells.length) return null;
			grid = monthHeatLayout(monthGrid, { weekStart, showWeekdays: showWeekdayLabels });
			scaleValues = monthGrid.cells.map((cell) => cell.value);
		}
		return { grid, scale: heatScale(scaleValues, levels), stats };
	}, [
		layout,
		rows,
		columns,
		values,
		sparseCells,
		data,
		selectedYear,
		selectedMonth,
		start,
		end,
		weekStart,
		showRowLabels,
		showColumnLabels,
		showMonthLabels,
		showWeekdayLabels,
		showStats,
		levels,
	]);

	const format = (value: number) =>
		formatValue ? formatValue(value) : `${new Intl.NumberFormat("zh-CN").format(value)}${unit}`;
	const setActive = (key: string | null) => {
		if (active === undefined) setOwnActive(key);
		if (key !== current) onActiveChange?.(key);
	};
	const selectYear = (next: number) => {
		if (year === undefined) setOwnYear(next);
		if (next !== selectedYear) onYearChange?.(next);
		setFocusKey(null);
	};
	const selectMonth = (next: string) => {
		if (month === undefined) setOwnMonth(next);
		if (next !== selectedMonth) onMonthChange?.(next);
		setFocusKey(null);
	};
	const shiftMonth = (delta: number) => {
		if (monthOptions.length < 2) return;
		const index = Math.max(0, monthOptions.indexOf(selectedMonth));
		const next = monthOptions[(index + delta + monthOptions.length) % monthOptions.length];
		if (next) selectMonth(next);
	};

	if (!model) {
		return (
			<figure ref={ref} className={`dvc-figure dvc-heat-grid ${className ?? ""}`} data-tone={tone} aria-label={label}>
				<div className="dvc-empty">{emptyLabel}</div>
			</figure>
		);
	}

	const { grid, scale, stats } = model;
	const cellByPosition = new Map(grid.cells.map((cell) => [`${cell.row}:${cell.col}`, cell]));
	const focusTarget =
		focusKey && grid.cells.some((cell) => cell.key === focusKey)
			? focusKey
			: current && grid.cells.some((cell) => cell.key === current)
				? current
				: (grid.cells[0]?.key ?? "");
	const strongLevel = Math.ceil(scale.levels * 0.6);
	const linesFor = (cell: (typeof grid.cells)[number]): ChartTipLine[] => [
		{ color: accent, label: "数值", value: cell.value === null ? "无数据" : format(cell.value) },
	];
	const showAt = (event: PointerEvent<SVGGElement>, cell: (typeof grid.cells)[number]) => {
		tip.show(event, cell.title, linesFor(cell));
	};
	const showByFocus = (target: SVGGElement, cell: (typeof grid.cells)[number]) => {
		const rect = target.getBoundingClientRect();
		tip.show({ clientX: rect.left + rect.width / 2, clientY: rect.top + rect.height / 2 }, cell.title, linesFor(cell));
	};
	const handleKey = (event: KeyboardEvent<SVGGElement>, cell: (typeof grid.cells)[number]) => {
		const rowDelta = event.key === "ArrowUp" ? -1 : event.key === "ArrowDown" ? 1 : 0;
		const colDelta = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0;
		if (rowDelta !== 0 || colDelta !== 0) {
			event.preventDefault();
			const next = cellByPosition.get(`${cell.row + rowDelta}:${cell.col + colDelta}`);
			if (next) cellRefs.current.get(next.key)?.focus();
			return;
		}
		if (event.key === "Enter" || event.key === " ") {
			event.preventDefault();
			setActive(current === cell.key ? null : cell.key);
		} else if (event.key === "Escape") {
			setActive(null);
		}
	};
	const scaleLabels = layout === "matrix" ? ["低", "高"] : ["少", "多"];

	return (
		<figure
			ref={ref}
			className={`dvc-figure dvc-heat-grid ${className ?? ""}`}
			data-tone={tone}
			data-layout={layout}
			aria-label={label}
		>
			{layout === "calendar" && yearOptions.length > 1 ? (
				<div className="dvc-head">
					<strong>
						{selectedYear !== undefined ? `${selectedYear} 年` : "全部区间"}
						{stats ? (
							<span className="dvc-axis-text">
								{" "}
								· 累计 {format(stats.total)} · 活跃 {stats.activeDays} 天
							</span>
						) : null}
					</strong>
					<div className="dvc-pager" role="group" aria-label="切换年份">
						{yearOptions.map((option) => (
							<button
								key={option}
								type="button"
								aria-pressed={selectedYear === option}
								onClick={() => selectYear(option)}
							>
								{option}
							</button>
						))}
					</div>
				</div>
			) : null}
			{layout === "month" ? (
				<div className="dvc-head">
					<strong>{monthTitle(selectedMonth)}</strong>
					{monthOptions.length > 1 ? (
						<div className="dvc-pager" role="group" aria-label="切换月份">
							<button type="button" aria-label="上一月" onClick={() => shiftMonth(-1)}>
								‹ 上一月
							</button>
							<button type="button" aria-label="下一月" onClick={() => shiftMonth(1)}>
								下一月 ›
							</button>
						</div>
					) : null}
				</div>
			) : null}
			<div className="dvc-plot" ref={tip.ref}>
				<svg
					viewBox={`0 0 ${grid.width} ${grid.height}`}
					className="dvc-svg"
					preserveAspectRatio="xMidYMid meet"
					role="img"
					aria-label={`${label}：${grid.cells.length} 格`}
					onPointerLeave={tip.hide}
				>
					{grid.labels.map((item) => (
						<text
							key={`${item.text}-${item.x}-${item.y}`}
							className="dvc-axis-text"
							x={item.x}
							y={item.y}
							textAnchor={item.anchor}
							style={{ fontSize: item.fontSize }}
						>
							{item.text}
						</text>
					))}
					{grid.cells.map((cell, index) => {
						const level = cell.value === null ? 0 : scale.levelOf(cell.value);
						const isActive = current === cell.key;
						const textColor = level >= strongLevel ? "var(--ink)" : "var(--dvc-text)";
						const canShowValue = showValues && cell.value !== null && cell.width >= 12 && cell.height >= 9;
						return (
							<g
								key={cell.key}
								ref={(node) => {
									if (node) cellRefs.current.set(cell.key, node);
									else cellRefs.current.delete(cell.key);
								}}
								className="dvc-focusable dvc-reveal"
								tabIndex={cell.key === focusTarget ? 0 : -1}
								role="button"
								aria-label={`${cell.title}：${cell.value === null ? "无数据" : format(cell.value)}`}
								aria-pressed={isActive}
								style={{ animationDelay: `${Math.min(index, 80) * 0.003}s` }}
								onPointerEnter={(event) => showAt(event, cell)}
								onPointerMove={(event) => showAt(event, cell)}
								onPointerLeave={tip.hide}
								onFocus={(event) => {
									setFocusKey(cell.key);
									showByFocus(event.currentTarget, cell);
								}}
								onBlur={tip.hide}
								onClick={() => setActive(isActive ? null : cell.key)}
								onKeyDown={(event) => handleKey(event, cell)}
							>
								<rect
									className="dvc-focus-target"
									x={cell.x}
									y={cell.y}
									width={cell.width}
									height={cell.height}
									rx={cell.rx}
									style={{
										fill: cell.value === null ? "transparent" : heatFill(accent, level, scale.levels),
										stroke: isActive ? "var(--dvc-text)" : cell.value === null ? "var(--dvc-line)" : "none",
										strokeWidth: isActive ? 1.2 : cell.value === null ? 0.7 : 0,
										strokeDasharray: cell.value === null ? "2 2" : undefined,
									}}
								/>
								{showDayNumbers && cell.label && layout === "month" ? (
									<text
										x={cell.x + 5}
										y={cell.y + cell.height / 2 + 3}
										style={{ fill: textColor, fontSize: 8.5, fontWeight: 600, pointerEvents: "none" }}
									>
										{cell.label}
									</text>
								) : null}
								{canShowValue ? (
									<text
										x={layout === "month" ? cell.x + cell.width - 5 : cell.x + cell.width / 2}
										y={cell.y + cell.height / 2 + 3}
										textAnchor={layout === "month" ? "end" : "middle"}
										style={{
											fill: textColor,
											fontSize: heatCellFontSize(cell.width, cell.height),
											fontWeight: 600,
											pointerEvents: "none",
											opacity: 0.92,
										}}
									>
										{format(cell.value as number)}
									</text>
								) : null}
							</g>
						);
					})}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			{showLegend || stats ? (
				<div className="dvc-legend">
					{stats ? (
						<div className="dvc-legend-chips">
							<span>
								累计 <b>{format(stats.total)}</b>
							</span>
							<span>
								活跃 <b>{stats.activeDays}</b> 天
							</span>
							<span>
								最长连续 <b>{stats.longestStreak}</b> 天
							</span>
							<span>
								当前连续 <b>{stats.latestStreak}</b> 天
							</span>
						</div>
					) : (
						<span />
					)}
					{showLegend ? (
						<span className="dvc-legend-scale">
							{scaleLabels[0]}
							{Array.from({ length: scale.levels + 1 }, (_, level) => (
								<i
									key={level}
									className="dvc-legend-swatch"
									style={{ background: heatFill(accent, level, scale.levels) }}
								/>
							))}
							{scaleLabels[1]}
						</span>
					) : null}
					{showLegend && layout === "matrix" ? (
						<span>
							{format(0)} → {format(scale.max)}
						</span>
					) : null}
				</div>
			) : null}
		</figure>
	);
}

function heatCellFontSize(width: number, height: number): number {
	return Math.min(8.5, Math.max(5.5, Math.min(width * 0.3, height * 0.44)));
}
