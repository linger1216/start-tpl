import { Progress } from "#/components/ui/progress";
import type { SyncRun } from "#/lib/api/data-system";
import { cn } from "#/lib/utils";

export function progressOf(run: SyncRun): { done: number; total: number; percent: number } {
	const total = Math.max(run.fetchedRows ?? 0, 0);
	const done = Math.min(Math.max(run.processedRows ?? 0, 0), total);
	return { done, total, percent: total > 0 ? Math.min(100, Math.floor((done / total) * 100)) : 0 };
}

/** 一条同步任务的进度条:排队 / 取数中走统一不定进度,拿到总行数后平滑过渡到确定进度。 */
export function SyncRunProgress({ run, className }: { run: SyncRun; className?: string }) {
	const { done, total, percent } = progressOf(run);
	const queued = run.runStatus === "pending";
	const determinate = !queued && total > 0;
	const label = queued
		? "排队中"
		: total === 0
			? "正在取数…"
			: `已处理 ${done.toLocaleString()} / ${total.toLocaleString()} 行`;

	return (
		<div className={cn("space-y-1.5", className)}>
			<Progress value={determinate ? percent : null} ariaLabel="同步进度" />
			<div className="flex justify-between gap-3 text-xs tabular-nums text-muted-foreground">
				<span>{label}</span>
				<span>{queued ? "等待开始" : total === 0 ? "取数中" : `${percent}%`}</span>
			</div>
		</div>
	);
}
