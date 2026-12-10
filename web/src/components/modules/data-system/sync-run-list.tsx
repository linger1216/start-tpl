import { Tag } from "#/components/ui/tag";
import type { SyncRun } from "#/lib/api/data-system";
import { formatLocalMinute } from "#/lib/time";

const SYNC_STATUS_LABELS: Record<string, string> = {
	pending: "排队中",
	running: "同步中",
	success: "同步成功",
	failed: "同步失败",
};

/** 同步状态标签:清单、详情与日志页共用。 */
export function SyncStatusTag({ status }: { status: string }) {
	return (
		<Tag
			variant="outline"
			className={`px-1.5 text-xs ${
				status === "success" ? "text-hue-teal-fg" : status === "failed" ? "text-destructive" : "text-muted-foreground"
			}`}
		>
			{SYNC_STATUS_LABELS[status] ?? status}
		</Tag>
	);
}

export const TRIGGER_LABELS: Record<string, string> = {
	hook: "接口推送",
	schedule: "定时",
	manual: "手动",
	import: "导入",
};

/** 一条同步记录的结果文案:列表和详情里的紧凑胶囊共用。 */
export function syncRunSummary(run: SyncRun): string {
	if (run.error) return run.error;
	if (run.runStatus === "success" && !run.dataChanged) return `取 ${run.fetchedRows} 行 · 数据无变化`;
	return `取 ${run.fetchedRows} 行 · 更新 ${run.updatedSubjects} 份档案${run.createdSubjects ? ` · 新建 ${run.createdSubjects} 份` : ""} / ${run.updatedFields} 个字段${run.skippedFields ? ` · 跳过 ${run.skippedFields} 个字段(类型不符或取值冲突)` : ""}`;
}

/** 同步记录行:弹窗里的分页列表。 */
export function SyncRunList({ runs }: { runs: SyncRun[] }) {
	return (
		<div className="grid gap-1">
			{runs.map((run) => (
				<div
					key={run.id}
					className="grid grid-cols-[5rem_5rem_minmax(0,1fr)_7.5rem] items-center gap-2 border-t border-border/60 py-1 text-xs first:border-t-0"
				>
					<span className="truncate text-muted-foreground" title={TRIGGER_LABELS[run.triggerKind] ?? run.triggerKind}>
						{TRIGGER_LABELS[run.triggerKind] ?? run.triggerKind}
					</span>
					<SyncStatusTag status={run.runStatus} />
					<span
						className={run.error ? "truncate text-destructive" : "truncate text-muted-foreground"}
						title={run.error}
					>
						{syncRunSummary(run)}
					</span>
					<span className="text-right whitespace-nowrap text-muted-foreground">
						{run.startedAt ? formatLocalMinute(run.startedAt) : "—"}
					</span>
				</div>
			))}
		</div>
	);
}
