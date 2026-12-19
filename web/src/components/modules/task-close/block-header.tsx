import type { ReactNode } from "react";
import { cn } from "#/lib/utils";

/**
 * 区块标题:标题(+ 可选计数)+ 右侧动作;无装饰底线,层级交给字重与留白。
 * 计数是小号等宽弱化,与标题基线对齐。
 */
export function BlockHeader({
	title,
	count,
	actions,
	id,
}: {
	title: ReactNode;
	count?: number;
	actions?: ReactNode;
	id?: string;
}) {
	return (
		<header className="flex items-center justify-between gap-2">
			<h2
				id={id}
				className="inline-flex shrink-0 items-baseline gap-1.5 whitespace-nowrap font-heading text-[15px] leading-snug font-semibold text-foreground"
			>
				{title}
				{count === undefined ? null : (
					<span className="text-xs font-medium tabular-nums text-muted-foreground">{count}</span>
				)}
			</h2>
			{actions}
		</header>
	);
}

/**
 * 右侧检查器里的一块 —— 顶部细线分隔(第一块除外)+ 统一内边距。
 * 参与人 / 任务提醒 / 动作记录 / 动态四块的**外壳**都是这一段,之前各写一遍。
 */
export function InspectorSection({ children, className }: { children: ReactNode; className?: string }) {
	return (
		<section className={cn("grid gap-2 rounded-card border border-border bg-card p-5", className)}>{children}</section>
	);
}
