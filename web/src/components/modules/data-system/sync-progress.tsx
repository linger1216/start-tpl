import type { CSSProperties } from "react";
import type { SyncRun } from "#/lib/api/data-system";
import { cn } from "#/lib/utils";

export function progressOf(run: SyncRun): { done: number; total: number; percent: number } {
	const total = Math.max(run.fetchedRows ?? 0, 0);
	const done = Math.min(Math.max(run.processedRows ?? 0, 0), total);
	return { done, total, percent: total > 0 ? Math.min(100, Math.floor((done / total) * 100)) : 0 };
}

/** 一条同步任务的进度条:排队/取数时用不定段,拿到总行数后转为确定进度。 */
export function SyncRunProgress({ run, className }: { run: SyncRun; className?: string }) {
	const { done, total, percent } = progressOf(run);
	const queued = run.runStatus === "pending";
	const determinate = !queued && total > 0;
	const label = queued
		? "排队中"
		: total === 0
			? "正在取数…"
			: `已处理 ${done.toLocaleString()} / ${total.toLocaleString()} 行`;
	const style = { "--p": percent / 100 } as CSSProperties;

	return (
		<div className={cn("ux u083 space-y-1.5", determinate && "is-det", className)}>
			<div
				role="progressbar"
				aria-label="同步进度"
				aria-valuemin={0}
				aria-valuemax={100}
				aria-valuenow={determinate ? percent : undefined}
				aria-valuetext={label}
				className="u083-trk"
			>
				<span className="u083-seg a" aria-hidden="true" />
				<span className="u083-seg b" aria-hidden="true" />
				<span className="u083-fill" style={style} aria-hidden="true" />
			</div>
			<div className="u083-meta">
				<span>{label}</span>
				<span>{queued ? "等待开始" : total === 0 ? "取数中" : `${percent}%`}</span>
			</div>
		</div>
	);
}
