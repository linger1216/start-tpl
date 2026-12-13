import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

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
 * `tone` 是**类名字符串**(不是色相名):调用方传 `"bg-hue-violet-soft text-hue-violet-fg"`
 * 这类组合,组件层不解释颜色语义 —— 同一张表里不同口径可以配不同色相。
 */
export function StatCards({ items, className }: { items: StatItem[]; className?: string }) {
	return (
		<div className={cn("stagger flex flex-row flex-wrap gap-2", className)}>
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
	return (
		<div
			className={cn("flex min-w-[10rem] flex-1 items-center gap-3 rounded-xl border border-border bg-card px-3 py-2.5")}
		>
			<div className={cn("flex size-9 shrink-0 items-center justify-center rounded-md", tone)}>
				<Icon className="size-4" />
			</div>
			<div className="flex min-w-0 flex-1 flex-col gap-px">
				<div className="flex items-baseline gap-1">
					<span className="font-heading text-[26px] leading-none font-semibold tracking-[-0.01em] tabular-nums text-foreground">
						{typeof value === "number" ? value.toLocaleString() : value}
					</span>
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
