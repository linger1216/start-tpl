import { Spinner } from "#/components/ui/spinner";
import type { SyncRun } from "#/lib/api/data-system";
import { cn } from "#/lib/utils";

function progressOf(run: SyncRun): { done: number; total: number; percent: number } {
	const total = Math.max(run.fetchedRows ?? 0, 0);
	const done = Math.min(Math.max(run.processedRows ?? 0, 0), total);
	return { done, total, percent: total > 0 ? Math.min(100, Math.floor((done / total) * 100)) : 0 };
}

/** 一条在建任务的进度条:行数、百分比、已建档数量。 */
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
				aria-label="建档进度"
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
			<p className="text-xs text-muted-foreground tabular-nums">
				已建档 {run.createdSubjects.toLocaleString()} 份
				{run.updatedSubjects ? ` · 更新 ${run.updatedSubjects.toLocaleString()} 份` : ""}
				{run.skippedFields ? ` · 跳过 ${run.skippedFields.toLocaleString()} 个字段` : ""}
			</p>
		</div>
	);
}

/**
 * 档案详情页的「建档中」提示。来源与主体类型通过映射关联,
 * 所以这里只关心还在排队的同步任务,不要求用户回数据源页看。
 */
export function SyncProgressNotice({ runs }: { runs: SyncRun[] }) {
	if (runs.length === 0) return null;
	const done = runs.reduce((sum, run) => sum + progressOf(run).done, 0);
	const total = runs.reduce((sum, run) => sum + progressOf(run).total, 0);
	const percent = total > 0 ? Math.min(100, Math.floor((done / total) * 100)) : 0;
	const preparing = total === 0;
	const first = runs[0];

	return (
		<section className="rounded-xl border border-border bg-card p-4" aria-label="建档进度">
			<div className="flex flex-wrap items-center gap-x-3 gap-y-1">
				<Spinner className="size-3.5 text-primary" />
				<span className="text-sm font-medium">正在建档</span>
				<span className="text-xs text-muted-foreground">数据还在写入，刷新后会继续增加。</span>
				<span className="ml-auto text-xs text-muted-foreground tabular-nums">
					{preparing ? "准备数据…" : `${done.toLocaleString()} / ${total.toLocaleString()} 行 · ${percent}%`}
				</span>
			</div>
			<div
				role="progressbar"
				aria-label="建档进度"
				aria-valuemin={0}
				aria-valuemax={100}
				aria-valuenow={percent}
				aria-valuetext={preparing ? "正在准备数据" : `已处理 ${done.toLocaleString()} / ${total.toLocaleString()} 行`}
				className="mt-2.5 h-1 overflow-hidden rounded-full bg-muted"
			>
				<div
					className="h-full rounded-full bg-primary transition-[width] duration-300 ease-brand"
					style={{ width: `${percent}%` }}
				/>
			</div>
			{runs.length === 1 ? (
				<p className="mt-2 text-xs text-muted-foreground">
					{first.sourceName ? `${first.sourceName} · ` : ""}已建档 {first.createdSubjects.toLocaleString()} 份
					{first.updatedSubjects ? ` · 更新 ${first.updatedSubjects.toLocaleString()} 份` : ""}
				</p>
			) : (
				<ul className="mt-2 grid gap-1 text-xs text-muted-foreground">
					{runs.map((run) => {
						const item = progressOf(run);
						return (
							<li key={run.id} className="flex items-center justify-between gap-3">
								<span className="truncate">{run.sourceName || "数据源"}</span>
								<span className="shrink-0 tabular-nums">
									{item.done.toLocaleString()} / {item.total.toLocaleString()} · {item.percent}%
								</span>
							</li>
						);
					})}
				</ul>
			)}
		</section>
	);
}
