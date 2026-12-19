// Lucian UX/UI Prompt #431 · MIT License (c) 2026 Seokwooo · https://lucianlabs.dev/uxui-prompt/#431
import { CalendarIcon } from "lucide-react";
import { type CSSProperties, useEffect, useLayoutEffect, useRef, useState } from "react";

import { DATE_TRIGGER_CLASS } from "#/components/ui/date-trigger";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { formatLocalDate } from "#/lib/time";
import { cn } from "#/lib/utils";

const WEEKDAYS = ["日", "一", "二", "三", "四", "五", "六"];
const MONTHS = ["1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"];

function startOfDay(date: Date) {
	return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

function parseLocalDate(value?: string): Date | undefined {
	if (!value) return undefined;
	const date = new Date(`${value}T00:00:00`);
	return Number.isNaN(date.getTime()) ? undefined : startOfDay(date);
}

function dateKey(date: Date) {
	return date.getFullYear() * 10000 + date.getMonth() * 100 + date.getDate();
}

function formatAria(date: Date, today: Date) {
	const text = `${date.getFullYear()}年${MONTHS[date.getMonth()]}${date.getDate()}日，星期${WEEKDAYS[date.getDay()]}`;
	return dateKey(date) === dateKey(today) ? `${text}，今天` : text;
}

/**
 * 单日期选择器 —— 照 Lucian #431 复刻:
 * 圆角卡片内是「月份 + 左右圆钮」、星期行与 6×7 日期格;点日期时选中圆圈滑到新位置,
 * 切换月份时日历横向滑入;今天带圆点。过去日期不设限制(去除业务属性),所有日期都可选。
 *
 * 值仍统一是本地 `YYYY-MM-DD` 字符串(空串 = 未选),不做时区换算。
 */
export function DatePicker({
	value,
	onChange,
	placeholder = "选择日期",
	id,
	className,
	disabled,
	"aria-label": ariaLabel,
	"aria-invalid": ariaInvalid,
}: {
	/** 本地 `YYYY-MM-DD`;空串 = 未选 */
	value: string;
	onChange: (next: string) => void;
	placeholder?: string;
	id?: string;
	className?: string;
	disabled?: boolean;
	"aria-label"?: string;
	"aria-invalid"?: boolean;
}) {
	const [open, setOpen] = useState(false);
	const selected = parseLocalDate(value);
	const today = startOfDay(new Date());
	const base = selected ?? today;
	const [view, setView] = useState({ year: base.getFullYear(), month: base.getMonth() });
	const [slideDir, setSlideDir] = useState<-1 | 0 | 1>(0);
	const [live, setLive] = useState("");
	const [circle, setCircle] = useState({ x: 0, y: 0, on: false, jump: true });
	const gridRef = useRef<HTMLDivElement>(null);
	const jumpRef = useRef(true);
	const closeTimer = useRef<number | null>(null);
	const focusDayRef = useRef<number | null>(null);

	const buildCells = () => {
		const firstDay = new Date(view.year, view.month, 1).getDay();
		const daysInMonth = new Date(view.year, view.month + 1, 0).getDate();
		const items: Array<{ key: string; day?: number; date?: Date }> = [];
		for (let i = 0; i < 42; i++) {
			const day = i - firstDay + 1;
			if (day < 1 || day > daysInMonth) items.push({ key: `cell-${i}` });
			else items.push({ key: `${view.year}-${view.month}-${day}`, day, date: new Date(view.year, view.month, day) });
		}
		return items;
	};

	const cells = buildCells();
	const focusableDay = (() => {
		if (selected && selected.getFullYear() === view.year && selected.getMonth() === view.month) {
			return selected.getDate();
		}
		if (today.getFullYear() === view.year && today.getMonth() === view.month) return today.getDate();
		return 1;
	})();

	function resetForOpen() {
		const next = parseLocalDate(value) ?? today;
		setView({ year: next.getFullYear(), month: next.getMonth() });
		setSlideDir(0);
		setLive("");
		jumpRef.current = true;
	}

	function handleOpenChange(next: boolean) {
		if (next) resetForOpen();
		setOpen(next);
	}

	function shiftMonth(delta: -1 | 1) {
		const next = new Date(view.year, view.month + delta, 1);
		jumpRef.current = true;
		setSlideDir(delta);
		setView({ year: next.getFullYear(), month: next.getMonth() });
	}

	function commitDate(date: Date, opts: { focus?: boolean; close?: boolean } = {}) {
		onChange(formatLocalDate(date));
		setLive(formatAria(date, today));
		const nextView = { year: date.getFullYear(), month: date.getMonth() };
		if (nextView.year !== view.year || nextView.month !== view.month) {
			const dir = dateKey(date) > dateKey(new Date(view.year, view.month, 1)) ? 1 : -1;
			setSlideDir(dir);
			setView(nextView);
		}
		if (opts.focus) focusDayRef.current = date.getDate();
		if (opts.close) {
			if (closeTimer.current) window.clearTimeout(closeTimer.current);
			closeTimer.current = window.setTimeout(() => {
				setOpen(false);
				closeTimer.current = null;
			}, 360);
		}
	}

	function clearValue() {
		onChange("");
		setLive("已清除日期");
		setOpen(false);
	}

	function dayButtonClick(date: Date) {
		commitDate(date, { close: true });
	}

	function dayButtonKeyDown(event: React.KeyboardEvent<HTMLButtonElement>, date: Date) {
		const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key];
		let next: Date | null = null;
		if (step) {
			next = new Date(date.getFullYear(), date.getMonth(), date.getDate() + step);
		} else if (event.key === "PageUp" || event.key === "PageDown") {
			const months = event.key === "PageDown" ? 1 : -1;
			next = new Date(date.getFullYear(), date.getMonth() + months, date.getDate());
		}
		if (!next) return;
		event.preventDefault();
		event.stopPropagation();
		commitDate(next, { focus: true });
	}

	// 选中圆圈定位:同月切换只做过渡;换月/首次打开直接跳到目标位置(is-jump)。
	// 浮层是 portal,首帧布局时内容可能还没挂上;等下一帧再量按钮位置。
	useLayoutEffect(() => {
		if (!open) return;
		let second = 0;
		const jump = jumpRef.current;
		jumpRef.current = false;
		const measure = () => {
			const current = parseLocalDate(value);
			const inView = current && current.getFullYear() === view.year && current.getMonth() === view.month;
			const button = inView
				? gridRef.current?.querySelector<HTMLButtonElement>(`[data-day="${current.getDate()}"]`)
				: null;
			setCircle((previous) => ({
				x: button?.offsetLeft ?? previous.x,
				y: button?.offsetTop ?? previous.y,
				on: Boolean(button),
				jump,
			}));
			if (jump) {
				second = window.requestAnimationFrame(() => setCircle((previous) => ({ ...previous, jump: false })));
			}
		};
		const first = window.requestAnimationFrame(measure);
		return () => {
			window.cancelAnimationFrame(first);
			if (second) window.cancelAnimationFrame(second);
		};
	}, [open, value, view.year, view.month]);

	// 键盘移动跨月后把焦点放到目标日期上。
	useEffect(() => {
		if (!open || focusDayRef.current === null) return;
		const day = focusDayRef.current;
		focusDayRef.current = null;
		const button = gridRef.current?.querySelector<HTMLButtonElement>(`[data-day="${day}"]`);
		button?.focus({ preventScroll: true });
	}, [open, view.year, view.month, value]);

	useEffect(
		() => () => {
			if (closeTimer.current) window.clearTimeout(closeTimer.current);
		},
		[],
	);

	const slideClass = slideDir > 0 ? "is-l" : slideDir < 0 ? "is-r" : "";

	return (
		<Popover open={open} onOpenChange={handleOpenChange}>
			<PopoverTrigger
				data-slot="date-trigger"
				id={id}
				disabled={disabled}
				aria-label={ariaLabel}
				aria-invalid={ariaInvalid}
				className={cn(
					DATE_TRIGGER_CLASS,
					"disabled:cursor-not-allowed disabled:opacity-50 aria-invalid:border-destructive",
					className,
				)}
			>
				<span className={cn("truncate", !value && "text-muted-foreground")}>{value || placeholder}</span>
				<CalendarIcon className="size-4 shrink-0 text-muted-foreground" />
			</PopoverTrigger>
			<PopoverContent
				align="start"
				sideOffset={6}
				className="ux u431 w-auto max-w-none overflow-visible rounded-none border-0 bg-transparent p-0 shadow-none ring-0"
			>
				<div className="u431-c">
					<div className="u431-hd">
						<b aria-live="polite">
							{view.year}年{MONTHS[view.month]}
						</b>
						<button type="button" className="u431-nav" aria-label="上个月" onClick={() => shiftMonth(-1)}>
							<svg viewBox="0 0 24 24" aria-hidden="true">
								<path d="m14.5 6-6 6 6 6" />
							</svg>
						</button>
						<button type="button" className="u431-nav" aria-label="下个月" onClick={() => shiftMonth(1)}>
							<svg viewBox="0 0 24 24" aria-hidden="true">
								<path d="m9.5 6 6 6-6 6" />
							</svg>
						</button>
					</div>
					<div className="u431-wk" aria-hidden="true">
						{WEEKDAYS.map((weekday) => (
							<span key={weekday}>{weekday}</span>
						))}
					</div>
					<div className="u431-gw">
						<i
							className={cn("u431-sel", circle.jump && "is-jump")}
							aria-hidden="true"
							style={
								{
									"--sx": `${circle.x}px`,
									"--sy": `${circle.y}px`,
									"--ss": circle.on ? 1 : 0,
								} as CSSProperties
							}
						/>
						<div
							key={`${view.year}-${view.month}`}
							ref={gridRef}
							className={cn("u431-g", slideClass)}
							role="grid"
							aria-label="日期"
						>
							{cells.map((cell) =>
								cell.day && cell.date ? (
									<button
										key={cell.key}
										type="button"
										role="gridcell"
										className="u431-d"
										data-day={cell.day}
										tabIndex={cell.day === focusableDay ? 0 : -1}
										aria-selected={selected ? dateKey(cell.date) === dateKey(selected) : false}
										aria-current={dateKey(cell.date) === dateKey(today) ? "date" : undefined}
										aria-label={formatAria(cell.date, today)}
										onClick={() => dayButtonClick(cell.date as Date)}
										onKeyDown={(event) => dayButtonKeyDown(event, cell.date as Date)}
									>
										{cell.day}
									</button>
								) : (
									<span key={cell.key} role="gridcell" />
								),
							)}
						</div>
					</div>
					<div className="u431-ft">
						<button type="button" className="u431-link" onClick={() => commitDate(today, { close: true })}>
							今天
						</button>
						{value ? (
							<button type="button" className="u431-link" onClick={clearValue}>
								清除
							</button>
						) : null}
					</div>
				</div>
				<p className="u431-live" role="status">
					{live}
				</p>
			</PopoverContent>
		</Popover>
	);
}
