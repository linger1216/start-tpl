import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Card } from "#/components/ui/card";
import { Skeleton } from "#/components/ui/skeleton";
import { cn } from "#/lib/utils";

export type CatalogMetric = {
	label: string;
	value: ReactNode;
	/** 悬浮查看完整值（长名称/状态被截断时用） */
	title?: string;
};

/**
 * 数据系统目录卡片 —— 与主体类型卡片同一套骨架：标题 + 图标 → 标签与打开动作 →
 * 两行摘要 → 三项指标 → 页脚。整卡可点，内部动作按钮盖在遮罩之上。
 */
export function CatalogCard({
	title,
	icon: Icon,
	badges,
	summary,
	metrics,
	footer,
	actions,
	onOpen,
	openLabel = "查看详情",
	ariaLabel,
	className,
}: {
	title: string;
	icon: LucideIcon;
	badges?: ReactNode;
	summary: ReactNode;
	metrics: CatalogMetric[];
	footer?: ReactNode;
	actions?: ReactNode;
	onOpen?: () => void;
	openLabel?: string;
	ariaLabel?: string;
	className?: string;
}) {
	return (
		<Card
			interactive
			className={cn("group relative flex h-full min-h-64 min-w-0 flex-col gap-0 bg-card p-4", className)}
		>
			{onOpen ? (
				<button
					type="button"
					aria-label={ariaLabel ?? `打开「${title}」详情`}
					onClick={onOpen}
					className="absolute inset-0 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-inset"
				/>
			) : null}
			<div className="flex min-w-0 items-start justify-between gap-3">
				<h2 className="min-w-0 flex-1 line-clamp-2 text-lg leading-snug font-semibold text-foreground">{title}</h2>
				<span className="grid size-6 shrink-0 place-items-center rounded-md bg-brand-soft text-primary">
					<Icon className="size-3.5" aria-hidden />
				</span>
			</div>
			<div className="mt-2 flex min-h-7 flex-wrap items-center justify-between gap-2">
				<div className="flex min-w-0 flex-wrap items-center gap-1.5">{badges}</div>
				{onOpen ? (
					<div className="relative z-10 flex shrink-0 items-center gap-2">
						<ActionButton onClick={onOpen}>{openLabel}</ActionButton>
					</div>
				) : null}
			</div>
			<div className="mt-1.5 line-clamp-2 min-h-9 text-xs leading-relaxed text-muted-foreground">{summary}</div>
			<dl className="mt-3 grid grid-cols-3 gap-2 rounded-md border border-border/60 bg-muted/40 px-2.5 py-1.5">
				{metrics.slice(0, 3).map((metric) => (
					<div key={metric.label} className="min-w-0">
						<dt className="m-0 truncate text-xs leading-4 text-muted-foreground">{metric.label}</dt>
						<dd
							title={metric.title}
							className="m-0 truncate text-sm leading-5 font-semibold text-foreground tabular-nums"
						>
							{metric.value}
						</dd>
					</div>
				))}
			</dl>
			<div className="mt-auto flex min-w-0 items-center gap-2 border-t border-border/60 pt-2 text-xs text-muted-foreground">
				<span className="min-w-0 flex-1 truncate">{footer}</span>
				{actions ? <div className="relative z-10 flex shrink-0 items-center gap-1.5">{actions}</div> : null}
			</div>
		</Card>
	);
}

const CARD_SKELETON_KEYS = ["sk-1", "sk-2", "sk-3", "sk-4", "sk-5", "sk-6", "sk-7", "sk-8"] as const;

/** 卡片栅格的首屏骨架，与 CatalogCard 同高同布局。 */
export function CatalogCardSkeletons() {
	return (
		<div aria-hidden="true" className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
			{CARD_SKELETON_KEYS.map((key) => (
				<Card key={key} className="flex min-h-64 flex-col gap-3 p-4">
					<div className="flex items-start justify-between gap-3">
						<Skeleton className="h-5 w-2/3" />
						<Skeleton className="size-6 rounded-md" />
					</div>
					<div className="flex items-center gap-2">
						<Skeleton className="h-4 w-16" />
						<Skeleton className="h-4 w-20" />
					</div>
					<Skeleton className="h-4 w-full" />
					<Skeleton className="h-4 w-4/5" />
					<div className="mt-auto flex gap-2 border-t border-border/60 pt-3">
						<Skeleton className="h-4 w-16" />
						<Skeleton className="ml-auto h-4 w-24" />
					</div>
				</Card>
			))}
		</div>
	);
}
