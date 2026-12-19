import { Check, ChevronDown, Search } from "lucide-react";
import { type CSSProperties, type ReactNode, useEffect, useId, useMemo, useRef, useState } from "react";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { Spinner } from "#/components/ui/spinner";
import { cn } from "#/lib/utils";

export type SearchSelectOption<T extends string = string> = {
	value: T;
	label: string;
};

/**
 * 过滤引擎(唯一实现):label 与 value 都参与匹配。
 */
function useOptionSearch<T extends string>(
	options: readonly SearchSelectOption<T>[],
	query: string,
): SearchSelectOption<T>[] {
	return useMemo(() => {
		const q = query.trim().toLowerCase();
		if (!q) return options as SearchSelectOption<T>[];
		return options.filter((o) => o.label.toLowerCase().includes(q) || o.value.toLowerCase().includes(q));
	}, [options, query]);
}

/**
 * 带搜索框的可搜索下拉(Combobox)—— 选项多到 `Select` 不好翻时用它。
 *
 * 浮层用 `ui/popover`(Base UI 的 Portal + Positioner),**不再手搓** portal + `getBoundingClientRect`
 * + 点击外部 / Esc / 滚动重定位:那些原语已经处理好(而且滚动时是跟随重定位,不是关掉)。
 *
 * 为什么和 `Select` 并存:`Select` 是"从一小组里选一个"(无搜索、键盘按首字母跳),
 * 这里是"从几百个里搜一个"。两者的交互与可达性要求不同,合并会把 `Select` 拖重。
 */
export function SearchSelect<T extends string = string>({
	value,
	onValueChange,
	options,
	label,
	placeholder = "请选择",
	emptyText = "无匹配选项",
	align = "start",
	disabled = false,
	loading = false,
	triggerIcon,
	description,
}: {
	value: T | undefined;
	onValueChange: (v: T) => void;
	options: SearchSelectOption<T>[];
	/** 读屏下触发器的名字 —— 没有它,名字只能落到占位文本(a11y 评审 2026-10) */
	label?: string;
	placeholder?: string;
	emptyText?: string;
	align?: "start" | "end";
	disabled?: boolean;
	loading?: boolean;
	/** 可选图标触发器，供紧凑空间使用。 */
	triggerIcon?: ReactNode;
	/** 选项上方的用途说明。 */
	description?: string;
}) {
	const [open, setOpen] = useState(false);
	const [query, setQuery] = useState("");
	const [highlight, setHighlight] = useState(0);
	const listRef = useRef<HTMLDivElement | null>(null);
	const [pill, setPill] = useState<{ y: number; h: number } | null>(null);
	const listboxId = useId();

	const filtered = useOptionSearch(options, query);
	const selected = options.find((o) => o.value === value);

	// #429:高亮底板跟随键盘/悬停项位移;portal 内容晚于父级 effect 挂载,等一帧再量
	useEffect(() => {
		if (!open) {
			setPill(null);
			return;
		}
		let cancelled = false;
		let frame = 0;
		let tries = 0;
		function measure() {
			if (cancelled) return;
			const list = listRef.current;
			if (!list) {
				if (tries++ < 10) frame = requestAnimationFrame(measure);
				return;
			}
			const row = list.querySelector<HTMLElement>(`[data-index="${highlight}"]`);
			if (!row) {
				setPill(null);
				return;
			}
			const next = { y: row.offsetTop, h: row.offsetHeight };
			setPill((prev) => (prev && prev.y === next.y && prev.h === next.h ? prev : next));
		}
		frame = requestAnimationFrame(measure);
		return () => {
			cancelled = true;
			cancelAnimationFrame(frame);
		};
	}, [open, highlight, filtered]);

	function pick(v: T) {
		onValueChange(v);
		setOpen(false);
		setQuery("");
		setHighlight(0);
	}

	function onInputKeyDown(e: React.KeyboardEvent) {
		if (filtered.length === 0) return;
		if (e.key === "ArrowDown") {
			e.preventDefault();
			setHighlight((h) => (h + 1) % filtered.length);
		} else if (e.key === "ArrowUp") {
			e.preventDefault();
			setHighlight((h) => (h - 1 + filtered.length) % filtered.length);
		} else if (e.key === "Enter") {
			e.preventDefault();
			const target = filtered[highlight];
			if (target) pick(target.value);
		} else if (e.key === "Home") {
			e.preventDefault();
			setHighlight(0);
		} else if (e.key === "End") {
			e.preventDefault();
			setHighlight(filtered.length - 1);
		}
	}

	return (
		<Popover
			open={open}
			onOpenChange={(next) => {
				if (disabled) return;
				setOpen(next);
				if (!next) {
					setQuery("");
					setHighlight(0);
				}
			}}
		>
			<PopoverTrigger
				data-slot="search-select-trigger"
				aria-label={label}
				aria-haspopup="listbox"
				aria-expanded={open}
				disabled={disabled}
				aria-disabled={disabled}
				title={triggerIcon ? label : undefined}
				className={cn(
					// `w-full`:表单里它和 `Select` / `Input` 并排,三者都得占满字段列,否则宽度不一(实测踩过)
					"flex h-8 items-center justify-between gap-2 rounded-md border border-input bg-card text-sm hover:border-border-strong whitespace-nowrap transition-colors outline-none focus-visible:border-primary/45",
					triggerIcon ? "w-8 shrink-0 justify-center" : "w-full px-3",
					disabled ? "cursor-not-allowed opacity-50" : "hover:border-ring/60 hover:text-foreground",
				)}
			>
				{triggerIcon ? (
					loading ? (
						<Spinner className="size-4" />
					) : (
						triggerIcon
					)
				) : (
					<>
						<span className={cn("truncate", !selected && "text-muted-foreground")}>
							{selected?.label ?? placeholder}
						</span>
						{loading ? (
							<Spinner className="size-4 shrink-0 text-muted-foreground" />
						) : (
							<ChevronDown
								className={cn(
									"size-4 shrink-0 text-muted-foreground transition-transform duration-150",
									open && "rotate-180",
								)}
							/>
						)}
					</>
				)}
			</PopoverTrigger>

			<PopoverContent
				align={align}
				className={cn(
					"ux u429 flex flex-col overflow-hidden p-0",
					triggerIcon ? "w-72 max-w-[calc(100vw-2rem)]" : "w-(--anchor-width)",
				)}
				style={{ maxHeight: 288 }}
			>
				{description && (
					<p className="border-b border-border px-3 py-2 text-xs leading-relaxed text-muted-foreground">
						{description}
					</p>
				)}
				<div className="relative shrink-0 border-b border-border p-1.5">
					<Search className="pointer-events-none absolute top-1/2 left-3.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
					<input
						// biome-ignore lint/a11y/noAutofocus: 打开浮层的目的就是搜索,不自动聚焦等于多一次点击
						autoFocus
						aria-label={label ? `搜索${label}` : "搜索选项"}
						aria-controls={listboxId}
						aria-activedescendant={filtered.length > 0 ? `${listboxId}-opt-${highlight}` : undefined}
						value={query}
						onChange={(e) => {
							setQuery(e.target.value);
							setHighlight(0);
						}}
						onKeyDown={onInputKeyDown}
						placeholder="搜索…"
						className="h-7 w-full rounded-md border border-input bg-background pr-2 pl-7 text-sm outline-none transition-colors focus-visible:border-primary/45 hover:border-border-strong"
					/>
				</div>

				<div
					ref={listRef}
					id={listboxId}
					role="listbox"
					aria-label={label ?? "选项"}
					className="relative min-h-0 flex-1 overflow-y-auto p-2.5 pt-1"
				>
					{filtered.length === 0 ? (
						<div className="px-2.5 py-2 text-xs text-muted-foreground">{emptyText}</div>
					) : (
						<>
							{pill ? (
								<span
									aria-hidden="true"
									className="u429-pill"
									style={
										{
											"--py": `${pill.y}px`,
											"--ph": `${pill.h}px`,
											"--po": 1,
										} as CSSProperties
									}
								/>
							) : null}
							{filtered.map((o, i) => {
								const active = o.value === value;
								const highlighted = i === highlight;
								return (
									<button
										key={o.value}
										id={`${listboxId}-opt-${i}`}
										data-index={i}
										type="button"
										role="option"
										aria-selected={active}
										onClick={() => pick(o.value)}
										onMouseEnter={() => setHighlight(i)}
										style={{ "--i": i } as CSSProperties}
										className={cn(
											"u429-row flex w-full items-center gap-1 rounded-md px-1.5 py-1.5 text-left text-sm text-foreground transition-colors",
											highlighted && "text-foreground",
											active && "font-medium",
										)}
									>
										<span className="flex-1 truncate">{o.label}</span>
										{active && <Check aria-hidden="true" className="u429-check size-3.5 shrink-0" />}
									</button>
								);
							})}
						</>
					)}
				</div>
			</PopoverContent>
		</Popover>
	);
}
