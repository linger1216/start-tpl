import type { LucideIcon } from "lucide-react";
import { type CSSProperties, type ReactNode, useEffect, useRef, useState } from "react";

import { cn } from "#/lib/utils";

export type StatItem = {
	key: string;
	label: string;
	value: number | string;
	description?: string;
	Icon: LucideIcon;
	/** 图标底色 + 文字色,如 "bg-secondary text-foreground" */
	tone: string;
	/** 单位后缀,如 "家"、"次"、"条" */
	unit?: string;
};

/**
 * 顶部指标条 —— 一格一个指标,静置是 1px 描边 + 纸白底,不做悬停变化(它不可点)。
 *
 * 布局**只有一种**:一行铺开(`flex`,格与格 8px 间距),适合作页面顶部指标条。
 *
 * 数值进入视野时按 #426 逐位滚动(1.3s,每位 70ms);数值是 number 才滚,
 * 字符串值保持静态。悬停某个数值可重播(冷却 900ms)。
 *
 * `tone` 是**类名字符串**(不是色相名):调用方传 `"bg-hue-violet-soft text-hue-violet-fg"`
 * 这类组合,组件层不解释颜色语义 —— 同一张表里不同口径可以配不同色相。
 */
export function StatCards({ items, className }: { items: StatItem[]; className?: string }) {
	return (
		<div className={cn("stagger flex min-w-0 flex-row flex-wrap gap-2", className)}>
			{items.map(({ key, label, value, description, Icon, tone, unit }) => (
				<StatCell key={key} label={label} value={value} unit={unit} description={description} Icon={Icon} tone={tone} />
			))}
		</div>
	);
}

function StatCell({
	label,
	value,
	unit,
	description,
	Icon,
	tone,
}: {
	label: ReactNode;
	value: number | string;
	unit?: string;
	description?: string;
	Icon: LucideIcon;
	tone: string;
}) {
	const cardRef = useRef<HTMLDivElement>(null);
	const [inView, setInView] = useState(false);
	const [cycle, setCycle] = useState(0);
	const latestReplay = useRef(0);
	const numeric = typeof value === "number";
	const formatted = numeric ? value.toLocaleString() : value;

	useEffect(() => {
		const card = cardRef.current;
		if (!card) return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting)) {
					setInView(true);
					observer.disconnect();
				}
			},
			{ threshold: 0.5 },
		);
		observer.observe(card);
		return () => observer.disconnect();
	}, []);

	function replay() {
		if (!numeric || !inView) return;
		const now = Date.now();
		if (now - latestReplay.current < 900) return;
		latestReplay.current = now;
		setCycle((c) => c + 1);
	}

	return (
		<div
			ref={cardRef}
			className={cn(
				"ux u426-card flex min-w-[10rem] flex-1 items-center gap-3 rounded-card border border-border bg-card px-3 py-2.5",
				inView && "is-in",
			)}
		>
			<div className={cn("flex size-9 shrink-0 items-center justify-center rounded-md", tone)}>
				<Icon className="size-4" />
			</div>
			<div className="flex min-w-0 flex-1 flex-col gap-px">
				<div className="flex items-baseline gap-1">
					{numeric && inView ? (
						// biome-ignore lint/a11y/noStaticElementInteractions: 悬停只重播数字滚动,数值本身不可点
						<span
							className="font-heading text-[26px] leading-none font-semibold tracking-[-0.01em] tabular-nums text-foreground"
							onMouseEnter={replay}
						>
							<span className="sr-only">{formatted}</span>
							<Odometer key={cycle} text={formatted} />
						</span>
					) : (
						<span className="font-heading text-[26px] leading-none font-semibold tracking-[-0.01em] tabular-nums text-foreground">
							{formatted}
						</span>
					)}
					{unit ? <span className="text-xs text-muted-foreground">{unit}</span> : null}
				</div>
				<span className="line-clamp-3 text-xs leading-snug text-muted-foreground">
					{label}
					{description ? <span className="opacity-70"> · {description}</span> : null}
				</span>
			</div>
		</div>
	);
}

const ROLL_DIGITS = Array.from({ length: 20 }, (_, digit) => digit);

/** 数字列:每位 0–9 重复两次,滚动到 10 + 目标位;reduced-motion 由 CSS 落到终态 */
function Odometer({ text }: { text: string }) {
	const cells: Array<{ key: string; char: string; delay: number }> = [];
	const seen = new Map<string, number>();
	for (const [index, char] of Array.from(text).entries()) {
		const count = (seen.get(char) ?? 0) + 1;
		seen.set(char, count);
		cells.push({ key: `${char}-${count}`, char, delay: index });
	}
	return (
		<span aria-hidden="true" className="u426-num">
			{cells.map(({ key, char, delay }) => {
				if (char < "0" || char > "9") {
					return (
						<span key={`${key}-sep`} className="u426-sep">
							{char}
						</span>
					);
				}
				return (
					<span key={`${key}-col`} className="u426-col">
						<span className="u426-strip" style={{ "--pos": 10 + Number(char), "--k": delay } as CSSProperties}>
							{ROLL_DIGITS.map((digit) => (
								<span key={`digit-${digit}`}>{digit % 10}</span>
							))}
						</span>
					</span>
				);
			})}
		</span>
	);
}
