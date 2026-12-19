// Lucian UX/UI Prompt #030 · MIT License (c) 2026 Seokwooo · https://lucianlabs.dev/uxui-prompt/#030
import { CalendarIcon } from "lucide-react";
import { type KeyboardEvent, useEffect, useRef, useState } from "react";

import { DATE_TRIGGER_CLASS } from "#/components/ui/date-trigger";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { formatLocalDate } from "#/lib/time";
import { cn } from "#/lib/utils";

const WEEKDAYS = ["日", "月", "二", "三", "四", "五", "六"];

export interface DateRangeValue {
	from?: string; // yyyy-MM-dd
	to?: string; // yyyy-MM-dd
}

type View = { year: number; month: number };

function startOfDay(date: Date) {
	return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

function parseDate(value?: string): Date | undefined {
	if (!value) return undefined;
	const date = new Date(`${value}T00:00:00`);
	return Number.isNaN(date.getTime()) ? undefined : startOfDay(date);
}

function keyOfDate(date: Date) {
	return date.getFullYear() * 10000 + date.getMonth() * 100 + date.getDate();
}

function parseKey(value?: string) {
	const date = parseDate(value);
	return date ? keyOfDate(date) : null;
}

function dateOfKey(key: number) {
	return new Date(Math.floor(key / 10000), Math.floor(key / 100) % 100, key % 100);
}

function labelOfKey(key: number) {
	const date = dateOfKey(key);
	return `${date.getMonth() + 1} 月 ${date.getDate()} 日 (${WEEKDAYS[date.getDay()]})`;
}

function cellsOfView(view: View) {
	const firstDay = new Date(view.year, view.month, 1).getDay();
	const daysInMonth = new Date(view.year, view.month + 1, 0).getDate();
	const cells: Array<{ key: string; date?: Date; day?: number }> = [];
	for (let i = 0; i < 42; i++) {
		const day = i - firstDay + 1;
		if (day >= 1 && day <= daysInMonth) {
			const date = new Date(view.year, view.month, day);
			cells.push({ key: `d-${view.year}-${view.month}-${day}`, date, day });
		} else {
			cells.push({ key: `e-${view.year}-${view.month}-${i}` });
		}
	}
	return cells;
}

/**
 * 日期范围选择器 —— 照 Lucian #030 复刻:
 * 上方「开始 / 结束」两个摘要块,中间单月日历(切换月份横向滑动),下方摘要 + 应用;
 * 悬停日期时区间色带跟着光标拉长,选定后两端圆点带弹簧弹入。去掉入住/退房/晚等业务文案,
 * 不限制过去日期。浮层仍走 Popover;确认后通过 `onChange` 回传本地 `YYYY-MM-DD`。
 */
export function DateRangePicker({
	value,
	onChange,
	placeholder = "选择时间范围",
	className,
}: {
	value: DateRangeValue;
	onChange: (v: DateRangeValue) => void;
	placeholder?: string;
	className?: string;
}) {
	const [open, setOpen] = useState(false);
	const today = startOfDay(new Date());
	const todayKey = keyOfDate(today);
	const initialStart = parseKey(value.from);
	const initialEnd = parseKey(value.to);
	const initialBase = initialStart ? dateOfKey(initialStart) : initialEnd ? dateOfKey(initialEnd) : today;

	const [start, setStart] = useState<number | null>(initialStart);
	const [end, setEnd] = useState<number | null>(initialEnd);
	const [hover, setHover] = useState<number | null>(null);
	const [focusKey, setFocusKey] = useState<number | null>(null);
	const [pendingFocus, setPendingFocus] = useState<number | null>(null);
	const [view, setView] = useState<View>({ year: initialBase.getFullYear(), month: initialBase.getMonth() });
	const [prevView, setPrevView] = useState<View | null>(null);
	const [slideDir, setSlideDir] = useState<-1 | 0 | 1>(0);
	const gridRef = useRef<HTMLDivElement>(null);

	function resetFromValue() {
		const nextStart = parseKey(value.from);
		const nextEnd = parseKey(value.to);
		const base = nextStart ? dateOfKey(nextStart) : nextEnd ? dateOfKey(nextEnd) : today;
		setStart(nextStart);
		setEnd(nextEnd);
		setHover(null);
		setFocusKey(null);
		setPendingFocus(null);
		setPrevView(null);
		setSlideDir(0);
		setView({ year: base.getFullYear(), month: base.getMonth() });
	}

	function handleOpenChange(next: boolean) {
		if (next) resetFromValue();
		setOpen(next);
	}

	useEffect(() => {
		if (!prevView) return;
		const timer = window.setTimeout(() => {
			setPrevView(null);
			setSlideDir(0);
		}, 460);
		return () => window.clearTimeout(timer);
	}, [prevView]);

	useEffect(() => {
		if (!open || pendingFocus === null) return;
		const target = pendingFocus;
		setPendingFocus(null);
		const button = gridRef.current?.querySelector<HTMLButtonElement>(`[data-k="${target}"]`);
		button?.focus({ preventScroll: true });
	}, [open, pendingFocus, view.year, view.month]);

	function changeView(next: View, dir: -1 | 1) {
		setPrevView(view);
		setSlideDir(dir);
		setView(next);
	}

	function shiftMonth(dir: -1 | 1) {
		const next = new Date(view.year, view.month + dir, 1);
		changeView({ year: next.getFullYear(), month: next.getMonth() }, dir);
	}

	function pick(key: number) {
		if (start === null || end !== null) {
			setStart(key);
			setEnd(null);
		} else if (key === start) {
			setEnd(null);
		} else {
			setStart(Math.min(key, start));
			setEnd(Math.max(key, start));
		}
		setHover(null);
		setFocusKey(key);
		setPendingFocus(key);
	}

	function handleDayKeyDown(event: KeyboardEvent<HTMLButtonElement>, key: number) {
		const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key];
		if (!step) return;
		event.preventDefault();
		const date = dateOfKey(key);
		date.setDate(date.getDate() + step);
		const nextKey = keyOfDate(date);
		setFocusKey(nextKey);
		setPendingFocus(nextKey);
		if (start !== null && end === null) setHover(nextKey);
		if (date.getMonth() !== view.month || date.getFullYear() !== view.year) {
			const dir = date > dateOfKey(key) ? 1 : -1;
			changeView({ year: date.getFullYear(), month: date.getMonth() }, dir);
		}
	}

	function applyRange() {
		if (start === null || end === null) return;
		onChange({ from: formatLocalDate(dateOfKey(start)), to: formatLocalDate(dateOfKey(end)) });
		setOpen(false);
	}

	function clearRange() {
		onChange({});
		setOpen(false);
	}

	// 预览带:start 已选、end 未选时把 hover 当作另一端;两端顺序可反。
	let lo = start;
	let hi = end !== null ? end : start !== null && hover !== null ? hover : null;
	if (lo !== null && hi !== null && hi < lo) {
		[lo, hi] = [hi, lo];
	}

	const cells = cellsOfView(view);
	const prevCells = prevView ? cellsOfView(prevView) : [];
	const focusableKey = (() => {
		const valid = (k: number | null) => {
			if (k === null) return false;
			const d = dateOfKey(k);
			return d.getFullYear() === view.year && d.getMonth() === view.month;
		};
		if (valid(focusKey)) return focusKey as number;
		if (valid(start)) return start as number;
		return keyOfDate(new Date(view.year, view.month, 1));
	})();
	const bothPicked = start !== null && end !== null;
	const days = bothPicked ? Math.round((dateOfKey(end).getTime() - dateOfKey(start).getTime()) / 86400000) : 0;
	const viewTitle = `${view.year} 年 ${view.month + 1}月`;
	const prevTitle = prevView ? `${prevView.year} 年 ${prevView.month + 1}月` : "";

	return (
		<Popover open={open} onOpenChange={handleOpenChange}>
			<PopoverTrigger data-slot="date-trigger" className={cn(DATE_TRIGGER_CLASS, "w-full min-w-0", className)}>
				<span className={cn("truncate", !value.from && "text-muted-foreground")}>
					{value.from ? (
						<>
							{value.from}
							<span className="text-muted-foreground"> ~ </span>
							{value.to ?? "…"}
						</>
					) : (
						placeholder
					)}
				</span>
				<CalendarIcon className="size-4 shrink-0 text-muted-foreground" />
			</PopoverTrigger>

			<PopoverContent
				align="start"
				sideOffset={6}
				className="ux u030 w-auto max-w-none border-0 bg-transparent p-0 shadow-none ring-0"
			>
				<div className="u030-pills">
					<div className={cn("u030-pill", (!start || end) && "on")}>
						<small>开始</small>
						<b className={cn(!start && "ph")}>{start ? labelOfKey(start) : "选择日期"}</b>
					</div>
					<div className={cn("u030-pill", Boolean(start && !end) && "on")}>
						<small>结束</small>
						<b className={cn(!end && "ph")}>{end ? labelOfKey(end) : "选择日期"}</b>
					</div>
				</div>

				<div className="u030-top">
					<div className="u030-m" aria-live="polite">
						{prevView ? (
							<span key={`prev-${prevTitle}`} className={slideDir > 0 ? "is-l" : "is-r"}>
								{prevTitle}
							</span>
						) : null}
						<span key={viewTitle} className={slideDir === 0 ? undefined : slideDir > 0 ? "is-l" : "is-r"}>
							{viewTitle}
						</span>
					</div>
					<div className="u030-nav">
						<button type="button" aria-label="上个月" onClick={() => shiftMonth(-1)}>
							<svg viewBox="0 0 16 16" aria-hidden="true">
								<path d="M10 3.5L5.5 8l4.5 4.5" />
							</svg>
						</button>
						<button type="button" aria-label="下个月" onClick={() => shiftMonth(1)}>
							<svg viewBox="0 0 16 16" aria-hidden="true">
								<path d="M6 3.5L10.5 8 6 12.5" />
							</svg>
						</button>
					</div>
				</div>

				<div className="u030-wk" aria-hidden="true">
					{WEEKDAYS.map((weekday) => (
						<span key={weekday}>{weekday}</span>
					))}
				</div>

				<div className="u030-view">
					{prevView ? (
						<div
							key={`prev-grid-${prevView.year}-${prevView.month}`}
							className={cn("u030-grid", slideDir > 0 ? "out-l" : "out-r")}
							aria-hidden="true"
						>
							{prevCells.map((cell) => {
								if (!cell.date || !cell.day) return <span key={cell.key} className="u030-cell" />;
								const k = keyOfDate(cell.date);
								const isS = lo !== null && k === (hi === null ? start : lo);
								const isE = hi !== null && k === hi;
								const isIn = hi !== null && lo !== null && k >= lo && k <= hi;
								return (
									<span key={cell.key} className={cn("u030-cell", isS && "s", isE && "e", isIn && "in")}>
										<span className={cn("u030-d", k === todayKey && "today")}>{cell.day}</span>
									</span>
								);
							})}
						</div>
					) : null}

					<div
						key={`grid-${view.year}-${view.month}`}
						ref={gridRef}
						className={cn("u030-grid", slideDir > 0 ? "in-l" : slideDir < 0 ? "in-r" : undefined)}
						role="grid"
						aria-label="日期"
						onPointerLeave={() => {
							if (hover !== null) setHover(null);
						}}
					>
						{cells.map((cell) => {
							if (!cell.date || !cell.day) return <span key={cell.key} role="gridcell" />;
							const k = keyOfDate(cell.date);
							const isS = lo !== null && k === (hi === null ? start : lo);
							const isE = hi !== null && k === hi;
							const isIn = hi !== null && lo !== null && k >= lo && k <= hi;
							const isToday = k === todayKey;
							return (
								<div
									key={cell.key}
									className={cn("u030-cell", isS && "s", isE && "e", isIn && "in")}
									role="gridcell"
									aria-selected={k === start || k === end}
								>
									<button
										type="button"
										className={cn("u030-d", isToday && "today")}
										data-k={k}
										tabIndex={k === focusableKey ? 0 : -1}
										aria-label={labelOfKey(k)}
										aria-current={isToday ? "date" : undefined}
										onClick={() => pick(k)}
										onPointerEnter={() => {
											if (start !== null && end === null) setHover(k);
										}}
										onKeyDown={(event) => handleDayKeyDown(event, k)}
									>
										{cell.day}
									</button>
								</div>
							);
						})}
					</div>
				</div>

				<div className="u030-foot">
					<span className="u030-sum" aria-live="polite">
						{bothPicked ? (
							<>
								<b>{days} 天</b> · {dateOfKey(start).getMonth() + 1}.{dateOfKey(start).getDate()} –{" "}
								{dateOfKey(end).getMonth() + 1}.{dateOfKey(end).getDate()}
							</>
						) : start ? (
							"请选择结束日期"
						) : (
							"请选择开始日期"
						)}
					</span>
					<div className="u030-actions">
						{value.from || value.to ? (
							<button type="button" className="u030-clear" onClick={clearRange}>
								清除
							</button>
						) : null}
						<button type="button" className="u030-ok" aria-disabled={!bothPicked} onClick={applyRange}>
							应用
						</button>
					</div>
				</div>
			</PopoverContent>
		</Popover>
	);
}
