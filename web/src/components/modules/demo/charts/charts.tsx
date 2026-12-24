// biome-ignore-all lint/a11y/useSemanticElements: SVG 图表交互热区只能用图形元素
import { type KeyboardEvent, useState } from "react";
import { ChartCard, ChartHint, ChartTip, LegendToggle, useChartTip } from "./chart-kit";
import { type ChartsData, HOURS, STREETS, type StreetCode, toneColor, WEEKDAYS } from "./data";

function keyboardActivate(action: () => void) {
	return (event: KeyboardEvent) => {
		if (event.key !== "Enter" && event.key !== " ") return;
		event.preventDefault();
		action();
	};
}

function formatInt(value: number) {
	return Math.round(value).toLocaleString("zh-CN");
}

function niceStep(value: number) {
	const power = 10 ** Math.floor(Math.log10(Math.max(value, 1)));
	const fraction = value / power;
	const nice = fraction <= 1 ? 1 : fraction <= 2 ? 2 : fraction <= 5 ? 5 : 10;
	return Math.max(1, Math.round(nice * power));
}

/* ════ F5 · Tick Rows — 街镇事件量排名 ════ */
export function RankingChart({
	data,
	activeStreet,
	onSelectStreet,
	animationKey,
	className,
}: {
	data: ChartsData;
	activeStreet: StreetCode | null;
	onSelectStreet: (code: StreetCode | null) => void;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const rows = data.ranking;
	const maxTotal = Math.max(...rows.map((row) => row.total), 1);
	const unit = niceStep(maxTotal / 22);
	const maxTicks = Math.max(...rows.map((row) => Math.max(1, Math.round(row.total / unit))), 1);
	const x0 = 112;
	const plotWidth = 276;
	const tickGap = plotWidth / Math.max(maxTicks, 1);
	const y0 = (index: number) => 52 + index * 36;
	const selectedRow = rows.find((row) => row.code === activeStreet) ?? null;

	return (
		<ChartCard
			title="浦锦街道事件量在各街镇中排第一"
			subtitle={`一格 = ${unit} 件事件 · 从上到下按事件量排序 · ${data.rangeLabel}`}
			code="F5"
			source="TICK ROWS · 网格事件台账 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 440 280"
					className="h-[280px] w-full"
					role="img"
					aria-label="街镇事件量排名横向条形图"
					onMouseLeave={tip.hide}
				>
					{rows.map((row, index) => {
						const y = y0(index);
						const ticks = Math.max(1, Math.round(row.total / unit));
						const active = row.code === activeStreet;
						const dim = Boolean(activeStreet) && !active;
						return (
							<g
								key={row.code}
								className="lf-fade"
								style={{ animationDelay: `${index * 0.07}s`, opacity: dim ? 0.42 : 1 }}
							>
								<text
									x={x0 - 12}
									y={y + 4}
									textAnchor="end"
									fontSize={11}
									fontWeight={600}
									style={{ fill: active ? "var(--hue-blue)" : "var(--ink-soft)" }}
								>
									{row.name}
								</text>
								<line
									x1={x0}
									y1={y + 10}
									x2={x0 + plotWidth}
									y2={y + 10}
									style={{ stroke: "var(--border)" }}
									strokeWidth={0.7}
								/>
								{Array.from({ length: ticks }, (_, tick) => {
									const x = x0 + tick * tickGap + 4;
									const height = 8 + ((tick * 37 + index * 13) % 6);
									return (
										<line
											key={`${row.code}-${x.toFixed(2)}`}
											x1={x}
											y1={y + 10}
											x2={x}
											y2={y + 10 - height}
											strokeWidth={1}
											className="lf-fade"
											style={{
												stroke: active ? "var(--hue-blue)" : "var(--ink-soft)",
												opacity: active ? 1 : 0.45 + ((tick * 17 + index) % 5) * 0.1,
												animationDelay: `${0.08 + index * 0.07 + tick * 0.008}s`,
											}}
										/>
									);
								})}
								{Array.from({ length: Math.floor(ticks / 5) }, (_, mark) => (
									<circle
										key={`mark-${(x0 + (mark + 1) * 5 * tickGap).toFixed(2)}`}
										cx={x0 + (mark + 1) * 5 * tickGap}
										cy={y + 14}
										r={1}
										style={{ fill: "var(--border)" }}
									/>
								))}
								<text
									x={x0 + ticks * tickGap + 10}
									y={y + 4}
									fontSize={12}
									fontWeight={700}
									style={{ fill: active ? "var(--hue-blue)" : "var(--ink)" }}
								>
									{formatInt(row.total)}
								</text>
								<rect
									x={4}
									y={y - 15}
									width={432}
									height={32}
									rx={6}
									fill="transparent"
									role="button"
									tabIndex={0}
									aria-label={`查看 ${row.name} 并筛选`}
									style={{ cursor: "pointer" }}
									onKeyDown={keyboardActivate(() => onSelectStreet(active ? null : row.code))}
									onMouseMove={(event) =>
										tip.show(event, row.name, [
											{ color: "var(--hue-blue)", label: "事件总量", value: `${formatInt(row.total)} 件` },
											{ color: "var(--hue-teal)", label: "已办结", value: `${formatInt(row.resolved)} 件` },
											{ color: "var(--hue-amber)", label: "按期办结率", value: `${(row.rate * 100).toFixed(1)}%` },
										])
									}
									onMouseLeave={tip.hide}
									onClick={() => onSelectStreet(active ? null : row.code)}
								/>
							</g>
						);
					})}
					<line x1={26} y1={252} x2={414} y2={252} style={{ stroke: "var(--border)" }} strokeWidth={0.8} />
					<text
						x={220}
						y={270}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.1em"
						style={{ fill: "var(--ink-soft)" }}
					>
						一格 = {unit} 件 · 每 5 格标点 · 点击行可联动筛选其它图表
					</text>
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<ChartHint
				hint="点击任意街镇，联动下方趋势、构成、热力与瀑布图；再次点击取消锁定"
				selected={selectedRow ? `${selectedRow.name} · ${formatInt(selectedRow.total)} 件` : null}
				onClear={() => onSelectStreet(null)}
			/>
		</ChartCard>
	);
}

/* ════ F2 / F3 · Hairline Line / Area — 近 N 天事件趋势 ════ */
export function TrendChart({
	data,
	animationKey,
	className,
}: {
	data: ChartsData;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const [visible, setVisible] = useState({ reported: true, resolved: true });
	const [hoverIndex, setHoverIndex] = useState<number | null>(null);
	const [pinnedIndex, setPinnedIndex] = useState<number | null>(null);
	const points = data.daily;
	const count = points.length;
	const areaMode = count > 30;
	const maxValue = Math.max(
		...(visible.reported ? points.map((point) => point.reported) : [1]),
		...(visible.resolved ? points.map((point) => point.resolved) : [1]),
		1,
	);
	const scaleMax = maxValue * 1.12;
	const left = 48;
	const right = 876;
	const base = 214;
	const top = 36;
	const xOf = (index: number) => left + (index / Math.max(count - 1, 1)) * (right - left);
	const yOf = (value: number) => base - (value / scaleMax) * (base - top);
	const activeIndex = pinnedIndex ?? hoverIndex;
	const activePoint = activeIndex != null ? points[activeIndex] : null;
	const peakReported = points.reduce((best, point) => (point.reported > best.reported ? point : best), points[0]);
	const peakResolved = points.reduce((best, point) => (point.resolved > best.resolved ? point : best), points[0]);
	const totalReported = points.reduce((sum, point) => sum + point.reported, 0);
	const totalResolved = points.reduce((sum, point) => sum + point.resolved, 0);
	const xTickIndexes = Array.from(
		new Set([
			0,
			Math.round((count - 1) / 4),
			Math.round((count - 1) / 2),
			Math.round(((count - 1) * 3) / 4),
			count - 1,
		]),
	);

	function toggleSeries(key: "reported" | "resolved") {
		setVisible((previous) => {
			const next = { ...previous, [key]: !previous[key] };
			if (!next.reported && !next.resolved) return previous;
			return next;
		});
	}

	const series = [
		{
			key: "reported" as const,
			label: "上报量",
			color: "var(--hue-blue)",
			active: visible.reported,
			peak: peakReported,
		},
		{
			key: "resolved" as const,
			label: "办结量",
			color: "var(--hue-teal)",
			active: visible.resolved,
			peak: peakResolved,
		},
	];

	return (
		<ChartCard
			title={`近 ${data.rangeDays} 天事件量呈双峰波动，办结率保持稳定`}
			subtitle={`一根发丝 = 一天 · 实心点 = 工作日 / 空心点 = 周末 · 可点击图例切换系列 · ${data.rangeLabel}`}
			code={areaMode ? "F3" : "F2"}
			source="HAIRLINE LINE / AREA · 网格事件日报 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div className="mb-1 flex flex-wrap items-center gap-1.5">
				{series.map((item) => (
					<LegendToggle
						key={item.key}
						label={item.label}
						color={item.color}
						active={item.active}
						count={formatInt(item.key === "reported" ? totalReported : totalResolved)}
						onClick={() => toggleSeries(item.key)}
					/>
				))}
			</div>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 900 270"
					className="h-[270px] w-full"
					role="img"
					aria-label="近阶段每日事件上报与办结趋势图"
					onMouseLeave={() => {
						setHoverIndex(null);
						tip.hide();
					}}
				>
					{[0, 0.5, 1].map((ratio) => {
						const y = yOf(scaleMax * ratio);
						return (
							<g key={ratio} className="lf-fade">
								<line
									x1={left}
									y1={y}
									x2={right}
									y2={y}
									style={{ stroke: "var(--border)" }}
									strokeWidth={0.6}
									strokeDasharray={ratio === 0 ? undefined : "2 4"}
								/>
								<text x={left - 8} y={y + 3} textAnchor="end" fontSize={10} style={{ fill: "var(--ink-soft)" }}>
									{formatInt(scaleMax * ratio)}
								</text>
							</g>
						);
					})}
					<line x1={left} y1={base} x2={right} y2={base} style={{ stroke: "var(--border)" }} strokeWidth={0.9} />
					{!areaMode
						? points.map((point, index) => (
								<line
									key={`floor-${point.index}`}
									x1={xOf(index)}
									y1={base}
									x2={xOf(index)}
									y2={base - 7}
									className="lf-fade"
									style={{ stroke: "var(--border)", animationDelay: `${index * 0.008}s` }}
									strokeWidth={0.7}
								/>
							))
						: null}
					{areaMode
						? series
								.filter((item) => item.active)
								.flatMap((item) =>
									points.map((point, index) => (
										<line
											key={`hair-${item.key}-${point.index}`}
											x1={xOf(index)}
											y1={base}
											x2={xOf(index)}
											y2={yOf(point[item.key])}
											className="lf-fade"
											style={{ stroke: item.color, opacity: 0.26, animationDelay: `${index * 0.009}s` }}
											strokeWidth={0.65}
										/>
									)),
								)
						: null}
					{series
						.filter((item) => item.active)
						.map((item) => {
							const path = points
								.map((point, index) => `${index === 0 ? "M" : "L"} ${xOf(index)} ${yOf(point[item.key])}`)
								.join(" ");
							return (
								<path
									key={`line-${item.key}`}
									d={path}
									fill="none"
									pathLength={1}
									className="lf-draw"
									style={{ stroke: item.color, strokeWidth: 1.4, animationDelay: "0.18s", animationDuration: "1.2s" }}
								/>
							);
						})}
					{!areaMode
						? series
								.filter((item) => item.active)
								.flatMap((item) =>
									points.map((point, index) => {
										const big = activeIndex === index || item.peak === point;
										const hollow = point.weekend && item.key === "reported";
										return (
											<circle
												key={`dot-${item.key}-${point.index}`}
												cx={xOf(index)}
												cy={yOf(point[item.key])}
												r={big ? 4.2 : 2.2}
												className="lf-pop"
												style={{
													fill: hollow ? "var(--card)" : item.color,
													stroke: item.color,
													strokeWidth: hollow ? 1.1 : 0,
													animationDelay: `${0.22 + index * 0.022}s`,
												}}
											/>
										);
									}),
								)
						: null}
					{series
						.filter((item) => item.active)
						.map((item) => {
							const index = points.indexOf(item.peak);
							return (
								<g key={`peak-${item.key}`} className="lf-fade" style={{ animationDelay: "1.05s" }}>
									<circle
										cx={xOf(index)}
										cy={yOf(item.peak[item.key])}
										r={4}
										className="lf-pop"
										style={{ fill: item.color }}
									/>
									<text
										x={xOf(index)}
										y={yOf(item.peak[item.key]) - 10}
										textAnchor="middle"
										fontSize={10}
										fontWeight={700}
										style={{ fill: "var(--ink)", paintOrder: "stroke", stroke: "var(--card)", strokeWidth: 3 }}
									>
										{formatInt(item.peak[item.key])}
									</text>
								</g>
							);
						})}
					{activePoint && activeIndex != null ? (
						<g className="lf-fade">
							<line
								x1={xOf(activeIndex)}
								y1={top - 8}
								x2={xOf(activeIndex)}
								y2={base}
								style={{ stroke: "var(--ink-soft)" }}
								strokeWidth={0.7}
								strokeDasharray="3 3"
							/>
							{series
								.filter((item) => item.active)
								.map((item) => (
									<circle
										key={`active-${item.key}`}
										cx={xOf(activeIndex)}
										cy={yOf(activePoint[item.key])}
										r={4.2}
										style={{ fill: item.color, stroke: "var(--card)", strokeWidth: 1.5 }}
									/>
								))}
						</g>
					) : null}
					{xTickIndexes.map((index) => (
						<text
							key={`xtick-${index}`}
							x={xOf(index)}
							y={base + 17}
							textAnchor={index === 0 ? "start" : index === count - 1 ? "end" : "middle"}
							fontSize={10}
							fontWeight={600}
							letterSpacing="0.04em"
							style={{ fill: "var(--ink-soft)" }}
						>
							{points[index]?.label}
						</text>
					))}
					<text
						x={450}
						y={260}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.08em"
						style={{ fill: "var(--ink-soft)" }}
					>
						一天一根发丝 · 点击锁定某天 · 图例可开关系列
					</text>
					{points.map((point, index) => {
						const step = Math.max(6, (right - left) / Math.max(count, 1));
						return (
							<rect
								key={`hit-${point.index}`}
								x={xOf(index) - step / 2}
								y={top}
								width={step}
								height={base - top}
								fill="transparent"
								role="button"
								tabIndex={0}
								aria-label={`查看 ${point.label} 明细`}
								style={{ cursor: "pointer" }}
								onKeyDown={keyboardActivate(() => setPinnedIndex((previous) => (previous === index ? null : index)))}
								onMouseMove={(event) => {
									setHoverIndex(index);
									tip.show(event, point.label, [
										{ color: "var(--hue-blue)", label: "上报量", value: `${formatInt(point.reported)} 件` },
										{ color: "var(--hue-teal)", label: "办结量", value: `${formatInt(point.resolved)} 件` },
										{
											color: "var(--hue-amber)",
											label: "当日办结率",
											value: `${((point.resolved / point.reported) * 100).toFixed(1)}%`,
										},
									]);
								}}
								onMouseLeave={() => {
									setHoverIndex(null);
									tip.hide();
								}}
								onClick={() => setPinnedIndex((previous) => (previous === index ? null : index))}
							/>
						);
					})}
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<ChartHint
				hint="悬停查看每日明细，点击锁定某天；图例可切换上报 / 办结系列"
				selected={
					pinnedIndex != null && points[pinnedIndex]
						? `${points[pinnedIndex].label} · 上报 ${formatInt(points[pinnedIndex].reported)} 件 / 办结 ${formatInt(points[pinnedIndex].resolved)} 件`
						: null
				}
				onClear={() => setPinnedIndex(null)}
			/>
		</ChartCard>
	);
}

/* ════ F4 · Tick Donut — 事件类型构成 ════ */
function polar(cx: number, cy: number, radius: number, degree: number): [number, number] {
	const rad = (degree * Math.PI) / 180;
	return [cx + radius * Math.cos(rad), cy + radius * Math.sin(rad)];
}

function sectorPath(cx: number, cy: number, r0: number, r1: number, a0: number, a1: number) {
	const [x0, y0] = polar(cx, cy, r1, a0);
	const [x1, y1] = polar(cx, cy, r1, a1);
	const [x2, y2] = polar(cx, cy, r0, a1);
	const [x3, y3] = polar(cx, cy, r0, a0);
	const large = a1 - a0 > 180 ? 1 : 0;
	return `M${x0} ${y0} A${r1} ${r1} 0 ${large} 1 ${x1} ${y1} L${x2} ${y2} A${r0} ${r0} 0 ${large} 0 ${x3} ${y3} Z`;
}

export function CompositionChart({
	data,
	animationKey,
	className,
}: {
	data: ChartsData;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const [selectedKey, setSelectedKey] = useState<string | null>(null);
	const rows = data.composition;
	const selected = rows.find((row) => row.key === selectedKey) ?? null;
	const cx = 220;
	const cy = 142;
	const r0 = 60;
	let start = 0;
	const totalCount = rows.reduce((sum, row) => sum + row.count, 0);

	return (
		<ChartCard
			title="事件构成集中在环境卫生与安全隐患"
			subtitle={`一格 = 1 个百分点 · 5 类事件围成整圈 · 点击环形或图例锁定分类 · ${data.rangeLabel}`}
			code="F4"
			source="TICK DONUT · 网格事件分类 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 440 292"
					className="h-[292px] w-full"
					role="img"
					aria-label="事件类型构成环形刻度图"
					onMouseLeave={tip.hide}
				>
					{rows.map((row) => {
						const a0 = start * 3.6 - 90;
						const a1 = (start + row.pct) * 3.6 - 90;
						start += row.pct;
						const isSelected = row.key === selectedKey;
						return (
							<path
								key={`bg-${row.key}`}
								d={sectorPath(cx, cy, r0 - 2, r0 + 24, a0, a1)}
								style={{
									fill: toneColor(row.tone),
									opacity: isSelected ? 0.14 : 0,
									transition: "opacity 160ms ease",
								}}
							/>
						);
					})}
					{rows.map((row, rowIndex) => {
						const rowStart = rows.slice(0, rowIndex).reduce((sum, item) => sum + item.pct, 0);
						const isSelected = row.key === selectedKey;
						const dim = Boolean(selectedKey) && !isSelected;
						const color = toneColor(row.tone);
						return (
							<g
								key={row.key}
								className="lf-fade"
								style={{ animationDelay: `${rowIndex * 0.06}s`, opacity: dim ? 0.28 : 1 }}
							>
								{Array.from({ length: row.pct }, (_, tick) => {
									const tickIndex = rowStart + tick;
									const angle = tickIndex * 3.6 - 90;
									const length = 10 + ((tickIndex * 19 + rowIndex * 7) % 6);
									const [x1, y1] = polar(cx, cy, r0, angle);
									const [x2, y2] = polar(cx, cy, r0 + length + (isSelected ? 2 : 0), angle);
									return (
										<line
											key={`${row.key}-${angle.toFixed(2)}`}
											x1={x1}
											y1={y1}
											x2={x2}
											y2={y2}
											strokeWidth={isSelected ? 1.25 : 1}
											className="lf-fade"
											style={{ stroke: color, animationDelay: `${tickIndex * 0.008}s` }}
										/>
									);
								})}
								{Array.from({ length: Math.floor(row.pct / 10) }, (_, mark) => {
									const angle = (rowStart + Math.min(row.pct, (mark + 1) * 10) - 1) * 3.6 - 90;
									const [x, y] = polar(cx, cy, r0 - 5, angle);
									return (
										<circle
											key={`mark-${x.toFixed(2)}-${y.toFixed(2)}`}
											cx={x}
											cy={y}
											r={0.9}
											style={{ fill: "var(--border)" }}
										/>
									);
								})}
								{(() => {
									const mid = (rowStart + row.pct / 2) * 3.6 - 90;
									const [lx, ly] = polar(cx, cy, r0 + 46, mid);
									const [gx, gy] = polar(cx, cy, r0 + 18, mid);
									const anchor =
										Math.cos((mid * Math.PI) / 180) > 0.25
											? "start"
											: Math.cos((mid * Math.PI) / 180) < -0.25
												? "end"
												: "middle";
									return (
										<g>
											<line
												x1={gx}
												y1={gy}
												x2={lx}
												y2={ly}
												style={{ stroke: "var(--border)" }}
												strokeWidth={0.7}
												strokeDasharray="1 3"
											/>
											<text
												x={lx + (anchor === "start" ? 4 : anchor === "end" ? -4 : 0)}
												y={ly + 3}
												textAnchor={anchor}
												fontSize={10.5}
												fontWeight={isSelected ? 700 : 600}
												style={{
													fill: isSelected ? "var(--ink)" : "var(--ink-soft)",
													paintOrder: "stroke",
													stroke: "var(--card)",
													strokeWidth: 2.5,
												}}
											>
												{row.name} {row.pct}%
											</text>
										</g>
									);
								})()}
							</g>
						);
					})}
					{rows.map((row, rowIndex) => {
						const rowStart = rows.slice(0, rowIndex).reduce((sum, item) => sum + item.pct, 0);
						const a0 = rowStart * 3.6 - 90;
						const a1 = (rowStart + row.pct) * 3.6 - 90;
						return (
							<path
								key={`hit-${row.key}`}
								d={sectorPath(cx, cy, r0 - 8, r0 + 46, a0, a1)}
								fill="transparent"
								role="button"
								tabIndex={0}
								aria-label={`查看 ${row.name} 分类`}
								style={{ cursor: "pointer" }}
								onKeyDown={keyboardActivate(() =>
									setSelectedKey((previous) => (previous === row.key ? null : row.key)),
								)}
								onMouseMove={(event) =>
									tip.show(event, row.name, [
										{ color: toneColor(row.tone), label: "占比", value: `${row.pct}%` },
										{ color: toneColor(row.tone), label: "约", value: `${formatInt(row.count)} 件` },
									])
								}
								onMouseLeave={tip.hide}
								onClick={() => setSelectedKey((previous) => (previous === row.key ? null : row.key))}
							/>
						);
					})}
					<text x={cx} y={cy - 2} textAnchor="middle" fontSize={24} fontWeight={800} style={{ fill: "var(--ink)" }}>
						{selected ? `${selected.pct}%` : "100%"}
					</text>
					<text
						x={cx}
						y={cy + 16}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.08em"
						style={{ fill: "var(--ink-soft)" }}
					>
						{selected ? selected.name : "事件构成"}
					</text>
					<text x={cx} y={cy + 31} textAnchor="middle" fontSize={9} style={{ fill: "var(--ink-soft)" }}>
						{selected ? `约 ${formatInt(selected.count)} 件` : `${formatInt(totalCount)} 件事件`}
					</text>
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<div className="mt-1 flex flex-wrap items-center gap-1.5">
				{rows.map((row) => (
					<LegendToggle
						key={row.key}
						label={row.name}
						color={toneColor(row.tone)}
						active={selectedKey === row.key}
						count={`${row.pct}%`}
						onClick={() => setSelectedKey((previous) => (previous === row.key ? null : row.key))}
					/>
				))}
			</div>
			<ChartHint
				hint="点击环形扇区或图例锁定分类；再次点击取消"
				selected={selected ? `${selected.name} · ${selected.pct}% · 约 ${formatInt(selected.count)} 件` : null}
				onClear={() => setSelectedKey(null)}
			/>
		</ChartCard>
	);
}

/* ════ F10 · Dot Heat — 星期 × 时段热点 ════ */
export function HeatChart({
	data,
	animationKey,
	className,
}: {
	data: ChartsData;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const [selected, setSelected] = useState<{ weekday: number; hour: number } | null>(null);
	const max = data.heatMax;
	let peak = { weekday: 0, hour: 0 };
	for (let weekday = 0; weekday < 7; weekday++) {
		for (let hour = 0; hour < 12; hour++) {
			if (data.heat[weekday][hour] > data.heat[peak.weekday][peak.hour]) peak = { weekday, hour };
		}
	}
	const x0 = 68;
	const y0 = 42;
	const dx = 29;
	const dy = 30;
	const selectedValue = selected ? data.heat[selected.weekday][selected.hour] : null;

	return (
		<ChartCard
			title="工作日上午 11 点与下午 4 点是事件高峰"
			subtitle={`点面积 = 事件量 · 空白小点 = 静默时段 · 虚线环 = 峰值 ${max} · ${data.rangeLabel}`}
			code="F10"
			source="DOT HEAT · 网格事件时段分布 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 440 292"
					className="h-[292px] w-full"
					role="img"
					aria-label="星期与时段事件量散点热力图"
					onMouseLeave={tip.hide}
				>
					{WEEKDAYS.map((day, weekday) => (
						<text
							key={day}
							x={x0 - 14}
							y={y0 + weekday * dy + 3}
							textAnchor="end"
							fontSize={10}
							fontWeight={600}
							style={{ fill: "var(--ink-soft)" }}
						>
							{day}
						</text>
					))}
					{HOURS.map((hour, index) =>
						index % 2 === 0 ? (
							<text
								key={hour}
								x={x0 + index * dx}
								y={y0 + 6 * dy + 28}
								textAnchor="middle"
								fontSize={10}
								style={{ fill: "var(--ink-soft)" }}
							>
								{hour}
							</text>
						) : null,
					)}
					{data.heat.map((row, weekday) =>
						row.map((value, hour) => {
							const cx = x0 + hour * dx;
							const cy = y0 + weekday * dy;
							const isPeak = weekday === peak.weekday && hour === peak.hour;
							const isSelected = selected?.weekday === weekday && selected?.hour === hour;
							const dim = Boolean(selected) && !isSelected;
							const ratio = value / max;
							const radius = value === 0 ? 0.9 : 1.4 + Math.sqrt(ratio) * 7;
							return (
								<g key={`${cx}-${cy}`}>
									<circle
										cx={cx}
										cy={cy}
										r={radius}
										className={value === 0 ? "lf-fade" : "lf-pop"}
										style={{
											fill: value === 0 ? "var(--border)" : "var(--hue-blue)",
											opacity: dim ? 0.35 : value === 0 ? 1 : ratio > 0.66 ? 1 : ratio > 0.33 ? 0.68 : 0.42,
											animationDelay: `${weekday * 0.04 + hour * 0.012}s`,
										}}
									/>
									{isPeak && !isSelected ? (
										<circle
											cx={cx}
											cy={cy}
											r={radius + 3.5}
											fill="none"
											style={{ stroke: "var(--ink)" }}
											strokeWidth={1}
											strokeDasharray="2 3"
											className="lf-fade"
										/>
									) : null}
									{isSelected ? (
										<circle
											cx={cx}
											cy={cy}
											r={radius + 4}
											fill="none"
											style={{ stroke: "var(--hue-blue)" }}
											strokeWidth={1.4}
										/>
									) : null}
									<circle
										cx={cx}
										cy={cy}
										r={Math.max(radius + 4, 10)}
										fill="transparent"
										role="button"
										tabIndex={0}
										aria-label={`查看 ${WEEKDAYS[weekday]} ${HOURS[hour]} 时段`}
										style={{ cursor: "pointer" }}
										onKeyDown={keyboardActivate(() =>
											setSelected((previous) =>
												previous?.weekday === weekday && previous?.hour === hour ? null : { weekday, hour },
											),
										)}
										onMouseMove={(event) =>
											tip.show(event, `${WEEKDAYS[weekday]} ${HOURS[hour]}`, [
												{ color: "var(--hue-blue)", label: "事件量", value: `${value} 件` },
												{
													color: "var(--hue-teal)",
													label: "占时段总量",
													value: `${((value / Math.max(data.heatTotal, 1)) * 100).toFixed(1)}%`,
												},
											])
										}
										onMouseLeave={tip.hide}
										onClick={() =>
											setSelected((previous) =>
												previous?.weekday === weekday && previous?.hour === hour ? null : { weekday, hour },
											)
										}
									/>
								</g>
							);
						}),
					)}
					<text
						x={220}
						y={278}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.08em"
						style={{ fill: "var(--ink-soft)" }}
					>
						点面积 = 事件量 · 虚线环 = 峰值 · 点击锁定时段
					</text>
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<ChartHint
				hint="悬停查看时段明细，点击锁定某个格子；再次点击取消"
				selected={
					selected && selectedValue != null
						? `${WEEKDAYS[selected.weekday]} ${HOURS[selected.hour]} · ${selectedValue} 件`
						: null
				}
				onClear={() => setSelected(null)}
			/>
		</ChartCard>
	);
}

/* ════ F8 · Plumb Scatter — 办结率 × 满意度 ════ */
export function ScatterChart({
	data,
	activeStreet,
	onSelectStreet,
	animationKey,
	className,
}: {
	data: ChartsData;
	activeStreet: StreetCode | null;
	onSelectStreet: (code: StreetCode | null) => void;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const points = data.scatter;
	const xMin = 80;
	const xMax = 100;
	const yMin = 78;
	const yMax = 100;
	const left = 56;
	const right = 426;
	const base = 226;
	const top = 38;
	const xOf = (value: number) => left + ((value - xMin) / (xMax - xMin)) * (right - left);
	const yOf = (value: number) => base - ((value - yMin) / (yMax - yMin)) * (base - top);
	const selectedPoint = points.find((point) => point.code === activeStreet) ?? null;

	return (
		<ChartCard
			title="办结率越高，群众满意度整体也越高"
			subtitle={`每个点垂一根发丝铅垂线到地板 · x = 按期办结率 / y = 群众满意度 · 点击圆点切换街镇 · ${data.rangeLabel}`}
			code="F8"
			source="PLUMB SCATTER · 街镇绩效面板 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 440 292"
					className="h-[292px] w-full"
					role="img"
					aria-label="街镇按期办结率与群众满意度散点图"
					onMouseLeave={tip.hide}
				>
					{[80, 85, 90, 95, 100].map((value) => {
						const x = xOf(value);
						return (
							<line
								key={`xtick-${value}`}
								x1={x}
								y1={base}
								x2={x}
								y2={base - (value === 80 || value === 100 ? 8 : 4)}
								className="lf-fade"
								style={{ stroke: "var(--border)", animationDelay: `${(value - 80) * 0.01}s` }}
								strokeWidth={0.7}
							/>
						);
					})}
					<line
						x1={left - 6}
						y1={base}
						x2={right + 6}
						y2={base}
						style={{ stroke: "var(--border)" }}
						strokeWidth={0.9}
					/>
					{[80, 90, 100].map((value) => {
						const y = yOf(value);
						return (
							<g key={`y-${value}`} className="lf-fade">
								<line
									x1={left}
									y1={y}
									x2={right}
									y2={y}
									style={{ stroke: "var(--border)" }}
									strokeWidth={0.6}
									strokeDasharray={value === 80 ? undefined : "2 4"}
								/>
								<text x={left - 8} y={y + 3} textAnchor="end" fontSize={9.5} style={{ fill: "var(--ink-soft)" }}>
									{value}
								</text>
							</g>
						);
					})}
					{points.map((point, index) => {
						const x = xOf(point.rate);
						const y = yOf(point.satisfaction);
						const active = point.code === activeStreet;
						const dim = Boolean(activeStreet) && !active;
						const color = active ? "var(--hue-blue)" : "var(--ink-soft)";
						return (
							<g
								key={point.code}
								className="lf-fade"
								style={{ animationDelay: `${0.18 + index * 0.06}s`, opacity: dim ? 0.35 : 1 }}
							>
								<line
									x1={x}
									y1={base}
									x2={x}
									y2={y}
									className="lf-fade"
									style={{
										stroke: active ? "var(--hue-blue)" : "var(--border)",
										opacity: active ? 0.75 : 0.8,
										animationDelay: `${0.22 + index * 0.06}s`,
									}}
									strokeWidth={0.65}
								/>
								<circle
									cx={x}
									cy={y}
									r={active ? 5.6 : 4.1}
									className="lf-pop"
									style={{
										fill: color,
										stroke: "var(--card)",
										strokeWidth: 1.4,
										animationDelay: `${0.25 + index * 0.06}s`,
									}}
								/>
								<text
									x={x}
									y={y < top + 18 ? y + 16 : y - 9}
									textAnchor="middle"
									fontSize={10}
									fontWeight={active ? 700 : 600}
									style={{
										fill: active ? "var(--hue-blue)" : "var(--ink-soft)",
										paintOrder: "stroke",
										stroke: "var(--card)",
										strokeWidth: 3,
									}}
								>
									{STREETS.find((street) => street.code === point.code)?.short ?? point.name}
								</text>
								<circle
									cx={x}
									cy={y}
									r={14}
									fill="transparent"
									role="button"
									tabIndex={0}
									aria-label={`查看并筛选 ${point.name}`}
									style={{ cursor: "pointer" }}
									onKeyDown={keyboardActivate(() => onSelectStreet(active ? null : point.code))}
									onMouseMove={(event) =>
										tip.show(event, point.name, [
											{ color: "var(--hue-blue)", label: "按期办结率", value: `${point.rate}%` },
											{ color: "var(--hue-teal)", label: "群众满意度", value: `${point.satisfaction}` },
											{ color: "var(--hue-amber)", label: "事件量", value: `${formatInt(point.total)} 件` },
										])
									}
									onMouseLeave={tip.hide}
									onClick={() => onSelectStreet(active ? null : point.code)}
								/>
							</g>
						);
					})}
					<text x={left} y={base + 17} fontSize={10} style={{ fill: "var(--ink-soft)" }}>
						80
					</text>
					<text x={xOf(90)} y={base + 17} textAnchor="middle" fontSize={10} style={{ fill: "var(--ink-soft)" }}>
						90
					</text>
					<text x={right} y={base + 17} textAnchor="end" fontSize={10} style={{ fill: "var(--ink-soft)" }}>
						100 办结率 %
					</text>
					<text
						x={16}
						y={(top + base) / 2}
						transform={`rotate(-90 16 ${(top + base) / 2})`}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.06em"
						style={{ fill: "var(--ink-soft)" }}
					>
						群众满意度
					</text>
					<text
						x={440}
						y={278}
						textAnchor="end"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.08em"
						style={{ fill: "var(--ink-soft)" }}
					>
						每个圆点悬一根铅垂线 · 点击切换街镇联动
					</text>
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<ChartHint
				hint="点击圆点可切换街镇筛选；再次点击取消"
				selected={
					selectedPoint
						? `${selectedPoint.name} · 办结率 ${selectedPoint.rate}% · 满意度 ${selectedPoint.satisfaction}`
						: null
				}
				onClear={() => onSelectStreet(null)}
			/>
		</ChartCard>
	);
}

/* ════ F9 · Rung Waterfall — 事件到归档的流失分解 ════ */
export function WaterfallChart({
	data,
	animationKey,
	className,
}: {
	data: ChartsData;
	animationKey: string;
	className?: string;
}) {
	const tip = useChartTip();
	const [localReplay, setLocalReplay] = useState(0);
	const [selectedKey, setSelectedKey] = useState<string | null>(null);
	const { stages, unit } = data.waterfall;
	const selectedStage = stages.find((stage) => stage.key === selectedKey) ?? null;
	const base = 220;
	const maxUnits = Math.max(1, Math.round(stages[0].value / unit));
	const step = 154 / maxUnits;
	const x0 = 92;
	const columnGap = 138;
	const halfWidth = 20;
	const yOf = (level: number) => base - level * step;

	let running = maxUnits;
	const rows = stages.map((stage) => {
		if (stage.kind === "total") {
			return { stage, from: 0, to: running, count: running, endLevel: running, kind: stage.kind };
		}
		if (stage.kind === "minus") {
			const count = Math.max(1, Math.round(Math.abs(stage.value) / unit));
			const from = running;
			const to = Math.max(0, from - count);
			running = to;
			return { stage, from, to, count, endLevel: to, kind: stage.kind };
		}
		return { stage, from: 0, to: running, count: running, endLevel: running, kind: stage.kind };
	});

	return (
		<ChartCard
			title="上报到归档：约四分之一事件在途中被退回或超时"
			subtitle={`一格 = ${unit} 件 · 实线格 = 正向 / 虚线格 = 扣减 · 台阶虚线承接前后阶段 · ${data.rangeLabel}`}
			code="F9"
			source="RUNG WATERFALL · 网格事件闭环 · 模拟数据"
			onReplay={() => setLocalReplay((value) => value + 1)}
			className={className}
		>
			<div ref={tip.ref} className="relative">
				<svg
					key={`${animationKey}-${localReplay}`}
					viewBox="0 0 900 270"
					className="h-[270px] w-full"
					role="img"
					aria-label="事件从上报到归档的瀑布分解图"
					onMouseLeave={tip.hide}
				>
					{rows.map((row, index) => {
						const x = x0 + index * columnGap;
						const isSelected = row.stage.key === selectedKey;
						const color =
							row.kind === "minus" ? "var(--hue-amber)" : row.kind === "final" ? "var(--hue-teal)" : "var(--hue-blue)";
						const rungs = Array.from({ length: row.count }, (_, k) => {
							const level = row.kind === "minus" ? row.from - k : k;
							return { level, width: halfWidth - 1.4 + ((k * 29 + index * 11) % 5) * 0.7 };
						});
						return (
							<g key={row.stage.key}>
								{isSelected ? (
									<rect
										x={x - 48}
										y={24}
										width={96}
										height={base - 8}
										rx={8}
										style={{ fill: "var(--hue-blue-soft)" }}
										className="lf-fade"
									/>
								) : null}
								{rungs.map((rung, k) => {
									const y = yOf(rung.level);
									const negative = row.kind === "minus";
									return (
										<line
											key={`${row.stage.key}-${rung.level}`}
											x1={x - rung.width}
											y1={y}
											x2={x + rung.width}
											y2={y}
											className="lf-fade"
											strokeDasharray={negative ? "3 3" : undefined}
											strokeWidth={1}
											style={{
												stroke: color,
												opacity: negative ? 0.8 : 0.65 + ((k + index) % 4) * 0.08,
												animationDelay: `${index * 0.1 + k * 0.012}s`,
											}}
										/>
									);
								})}
								{index < rows.length - 1 ? (
									<line
										x1={x + halfWidth + 4}
										y1={yOf(row.endLevel)}
										x2={x + columnGap - halfWidth - 4}
										y2={yOf(row.endLevel)}
										className="lf-fade"
										style={{ stroke: "var(--border)", animationDelay: `${0.25 + index * 0.1}s` }}
										strokeWidth={0.8}
										strokeDasharray="2 4"
									/>
								) : null}
								<text
									x={x}
									y={yOf(Math.max(row.from, row.to)) - 11}
									textAnchor="middle"
									fontSize={11}
									fontWeight={800}
									style={{ fill: color, paintOrder: "stroke", stroke: "var(--card)", strokeWidth: 3 }}
								>
									{row.kind === "minus" ? `−${formatInt(Math.abs(row.stage.value))}` : formatInt(row.stage.value)}
								</text>
								<text
									x={x}
									y={base + 19}
									textAnchor="middle"
									fontSize={10.5}
									fontWeight={isSelected ? 700 : 600}
									style={{ fill: isSelected ? "var(--hue-blue)" : "var(--ink-soft)" }}
								>
									{row.stage.label}
								</text>
								<rect
									x={x - 52}
									y={18}
									width={104}
									height={base - 2}
									fill="transparent"
									role="button"
									tabIndex={0}
									aria-label={`查看 ${row.stage.label} 阶段`}
									style={{ cursor: "pointer" }}
									onKeyDown={keyboardActivate(() =>
										setSelectedKey((previous) => (previous === row.stage.key ? null : row.stage.key)),
									)}
									onMouseMove={(event) =>
										tip.show(event, row.stage.label, [
											{
												color,
												label: "数量",
												value: `${row.kind === "minus" ? "−" : ""}${formatInt(Math.abs(row.stage.value))} 件`,
											},
											{
												color,
												label: "占上报",
												value: `${((Math.abs(row.stage.value) / Math.max(stages[0].value, 1)) * 100).toFixed(1)}%`,
											},
										])
									}
									onMouseLeave={tip.hide}
									onClick={() => setSelectedKey((previous) => (previous === row.stage.key ? null : row.stage.key))}
								/>
							</g>
						);
					})}
					<line x1={24} y1={base + 3} x2={876} y2={base + 3} style={{ stroke: "var(--border)" }} strokeWidth={0.9} />
					<text
						x={450}
						y={259}
						textAnchor="middle"
						fontSize={10}
						fontWeight={600}
						letterSpacing="0.08em"
						style={{ fill: "var(--ink-soft)" }}
					>
						实线格累加 / 虚线格扣减 · 点击任意阶段查看流失说明
					</text>
				</svg>
				<ChartTip tip={tip.tip} />
			</div>
			<ChartHint
				hint="点击任意阶段，锁定查看该环节的流失说明；再次点击取消"
				selected={
					selectedStage
						? `${selectedStage.label} · ${selectedStage.kind === "minus" ? "−" : ""}${formatInt(Math.abs(selectedStage.value))} 件 · ${selectedStage.note}`
						: null
				}
				onClear={() => setSelectedKey(null)}
			/>
		</ChartCard>
	);
}
