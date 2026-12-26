import { useQuery, useQueryClient } from "@tanstack/react-query";
import { History } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { QualityReportView } from "#/components/modules/quality/report-view";
import { formatDuration, formatRunScope, QualityRunStatusTag } from "#/components/modules/quality/status";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { actionsColumn, timeColumn } from "#/components/modules/shared/table-kit";
import { Button } from "#/components/ui/button";
import { DIALOG_FIT, Dialog, DialogBody, DialogContent, DialogHeader, DialogTitle } from "#/components/ui/dialog";
import { SkeletonList } from "#/components/ui/skeleton";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { type QualityRunItem, qualityApi } from "#/lib/api/quality";
import { createAppColumnHelper, matchKeyword } from "#/lib/table";

type RunRow = QualityRunItem;

const column = createAppColumnHelper<RunRow>();

export function QualityRunsTab({
	activeRunId,
	onOpenRun,
}: {
	activeRunId: string | null;
	onOpenRun: (id: string | null) => void;
}) {
	const queryClient = useQueryClient();
	const [search, setSearch] = useState("");
	const runsQuery = useQuery(qualityApi.runs.queryOptions({ page: 1, pageSize: 100 }));
	const detailQuery = useQuery(qualityApi.run.queryOptions(activeRunId ?? ""));
	const rows = runsQuery.data?.rows ?? [];

	const detailId = detailQuery.data?.id;
	const detailStatus = detailQuery.data?.runStatus;
	useEffect(() => {
		if (!detailId || detailStatus === "running") return;
		void queryClient.invalidateQueries({ queryKey: ["quality", "catalog"] });
		void queryClient.invalidateQueries({ queryKey: ["quality", "runs"] });
	}, [detailId, detailStatus, queryClient]);

	const filtered = useMemo(
		() =>
			rows.filter((row) =>
				matchKeyword([row.id, row.triggerScope, formatRunScope(row.triggerScope), row.runStatus], search),
			),
		[rows, search],
	);

	const columns = useMemo(
		() =>
			column.columns([
				column.accessor("runStatus", {
					header: "状态",
					size: 100,
					cell: (ctx) => <QualityRunStatusTag status={ctx.getValue()} />,
				}),
				column.accessor("triggerScope", {
					header: "运行范围",
					size: 220,
					cell: (ctx) => (
						<span className="line-clamp-1 text-xs" title={formatRunScope(ctx.getValue())}>
							{formatRunScope(ctx.getValue())}
						</span>
					),
				}),
				column.display({
					id: "result",
					header: "结果 / 进度",
					size: 230,
					cell: ({ row }) =>
						row.original.runStatus === "running" ? (
							<div className="min-w-0">
								<div className="text-xs tabular-nums">
									{row.original.progressDone ?? 0}/{row.original.progressTotal || "-"}
									{row.original.currentCaseTitle ? ` · ${row.original.currentCaseTitle}` : " · 准备中"}
								</div>
								{row.original.progressDetail ? (
									<div className="truncate text-xs text-muted-foreground">{row.original.progressDetail}</div>
								) : null}
							</div>
						) : row.original.testTotalCount > 0 ? (
							<div className="min-w-0">
								<div className="text-xs tabular-nums">
									{row.original.testPassedCount} / {row.original.testFailedCount} / {row.original.testUnverifiedCount}
								</div>
								<div className="text-xs text-muted-foreground">
									测试用例（共 {row.original.testTotalCount} 条）· 检查项 {row.original.passedCount}/
									{row.original.failedCount}/{row.original.unverifiedCount}
								</div>
							</div>
						) : (
							<div className="min-w-0">
								<div className="text-xs tabular-nums">
									{row.original.passedCount} / {row.original.failedCount} / {row.original.unverifiedCount}
								</div>
								<div className="text-xs text-muted-foreground">质量检查项</div>
							</div>
						),
				}),
				column.display({
					id: "duration",
					header: "耗时",
					size: 90,
					cell: ({ row }) => <span className="text-xs tabular-nums">{formatDuration(row.original.durationMs)}</span>,
				}),
				timeColumn<RunRow>("startedAt", { header: "开始时间", size: 150 }),
				actionsColumn<RunRow>({
					size: 90,
					viewLabel: "报告",
					onView: (row) => onOpenRun(row.id),
				}),
			]),
		[onOpenRun],
	);

	const { table, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "quality.runs",
	});

	const detail = detailQuery.data;
	const detailLoading = activeRunId !== null && detailQuery.isPending;

	return (
		<>
			<LedgerToolbar
				search={search}
				onSearchChange={(value) => {
					setSearch(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索范围或状态"
			/>
			{runsQuery.isPending ? (
				<SkeletonList rows={6} avatar={false} />
			) : (
				<LedgerCard
					title="运行记录"
					Icon={History}
					count={filtered.length}
					busy={runsQuery.isFetching}
					emptyText={runsQuery.isError ? "读取失败，请重试" : "还没有运行记录，点击右上角「运行测试」"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			)}
			<Dialog
				open={activeRunId !== null}
				onOpenChange={(open) => {
					if (!open) onOpenRun(null);
				}}
			>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-4xl`}>
					<DialogHeader>
						<DialogTitle>测试报告</DialogTitle>
						{detail ? (
							<p className="text-xs text-muted-foreground">
								{formatRunScope(detail.triggerScope)} · {formatDuration(detail.durationMs)}
							</p>
						) : null}
					</DialogHeader>
					<DialogBody>
						<QualityReportView run={detail} loading={detailLoading} />
					</DialogBody>
					<div className="flex justify-end border-t border-border pt-3">
						<Button variant="outline" size="sm" onClick={() => onOpenRun(null)}>
							关闭
						</Button>
					</div>
				</DialogContent>
			</Dialog>
		</>
	);
}
