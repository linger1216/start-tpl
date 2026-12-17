import type { SyncRun } from "#/lib/api/data-system";
import { cn } from "#/lib/utils";

function progressOf(run: SyncRun): { done: number; total: number; percent: number } {
	const total = Math.max(run.fetchedRows ?? 0, 0);
	const done = Math.min(Math.max(run.processedRows ?? 0, 0), total);
	return { done, total, percent: total > 0 ? Math.min(100, Math.floor((done / total) * 100)) : 0 };
}

/** 一条同步任务的进度条:行数与百分比。 */
export function SyncRunProgress({ run, className }: { run: SyncRun; className?: string }) {
	const { done, total, percent } = progressOf(run);
	const waiting = run.runStatus === "pending" || total === 0;
	const label =
		run.runStatus === "pending"
			? "排队中"
			: total === 0
				? "正在取数…"
				: `已处理 ${done.toLocaleString()} / ${total.toLocaleString()} 行`;

	return (
		<div className={cn("space-y-1.5", className)}>
			<div className="flex items-baseline justify-between gap-3 text-xs">
				<span className="text-foreground">{label}</span>
				<span className="tabular-nums text-muted-foreground">{waiting ? "等待开始" : `${percent}%`}</span>
			</div>
			<div
				role="progressbar"
				aria-label="同步进度"
				aria-valuemin={0}
				aria-valuemax={100}
				aria-valuenow={percent}
				aria-valuetext={label}
				className="h-1 overflow-hidden rounded-full bg-muted"
			>
				<div
					className="h-full rounded-full bg-primary transition-[width] duration-300 ease-brand"
					style={{ width: `${percent}%` }}
				/>
			</div>
		</div>
	);
}
