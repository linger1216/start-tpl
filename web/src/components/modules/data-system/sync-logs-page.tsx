import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ScrollText } from "lucide-react";
import { useState } from "react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { Alert } from "#/components/ui/alert";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { dataApi, type SyncRun } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { formatLocalMinute } from "#/lib/time";
import { SyncStatusTag, TRIGGER_LABELS } from "./sync-run-list";

const col = createAppColumnHelper<SyncRun>();

/**
 * 数据日志 —— 每次同步一行:谁触发、取了哪份数据、结果与错误。
 *
 * 报错最终都落在这里。治理/映射没配好导致同步失败,也能从这一页直接看到原因。
 */
export function DataSyncLogsPage() {
	const defaultPageSize = usePageSize();
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const runs = useQuery({
		...dataApi.syncRuns.list.queryOptions(undefined, pagination.pageIndex + 1, pagination.pageSize),
		placeholderData: keepPreviousData,
	});
	const sources = useQuery(dataApi.sources.all.queryOptions({}));
	const sourceNames = new Map((sources.data ?? []).map((source) => [source.id, source.name]));
	const rows = runs.data?.rows ?? [];
	const total = runs.data?.total ?? 0;

	const { table, persistColumnSizing } = useLedgerTable({
		columns: col.columns([
			col.display({
				id: "time",
				header: "时间",
				size: 140,
				cell: ({ row }) => (
					<span className="text-muted-foreground">
						{formatLocalMinute(row.original.finishedAt ?? row.original.startedAt)}
					</span>
				),
			}),
			col.display({
				id: "source",
				header: "数据源",
				size: 180,
				cell: ({ row }) => (
					<Link
						to="/data-system/sources"
						search={{ open: row.original.sourceId }}
						className="block truncate font-medium hover:text-primary hover:underline"
						title={sourceNames.get(row.original.sourceId) ?? row.original.sourceId}
					>
						{sourceNames.get(row.original.sourceId) ?? row.original.sourceId}
					</Link>
				),
			}),
			col.display({
				id: "trigger",
				header: "触发",
				size: 84,
				cell: ({ row }) => (
					<span className="text-muted-foreground">
						{TRIGGER_LABELS[row.original.triggerKind] ?? row.original.triggerKind}
					</span>
				),
			}),
			col.display({
				id: "status",
				header: "结果",
				size: 96,
				cell: ({ row }) => <SyncStatusTag status={row.original.runStatus} />,
			}),
			col.display({
				id: "rows",
				header: "取数",
				size: 160,
				cell: ({ row }) => <RunSummary run={row.original} />,
			}),
			col.display({
				id: "duration",
				header: "耗时",
				size: 80,
				cell: ({ row }) => (
					<span className="text-muted-foreground">
						{row.original.durationMs ? `${row.original.durationMs} ms` : "—"}
					</span>
				),
			}),
			col.display({
				id: "error",
				header: "错误",
				size: 320,
				cell: ({ row }) =>
					row.original.error ? (
						<span className="block max-w-96 truncate text-destructive" title={row.original.error}>
							{row.original.error}
						</span>
					) : (
						<span className="text-muted-foreground/60">—</span>
					),
			}),
		]),
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "data-sync-logs",
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	return (
		<PageFrame>
			<PageHeader
				title="数据日志"
				description="每次同步的触发方式、取数结果与错误。治理或映射没配好导致的失败也会记在这里。"
			/>
			<div className="space-y-3">
				{runs.isError ? <Alert variant="danger">{toApiError(runs.error).message}</Alert> : null}
				<LedgerCard
					title="同步记录"
					Icon={ScrollText}
					count={total}
					total={total}
					busy={runs.isFetching}
					showSkeleton={runs.isPending}
					emptyText={runs.isError ? "读取失败" : "还没有同步记录"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			</div>
		</PageFrame>
	);
}

function RunSummary({ run }: { run: SyncRun }) {
	if (run.runStatus === "pending") {
		return <span className="text-muted-foreground">排队中</span>;
	}
	if (run.runStatus === "running") {
		const total = Math.max(run.fetchedRows, 0);
		const done = Math.min(Math.max(run.processedRows, 0), total);
		if (total === 0) return <span className="text-muted-foreground">正在取数…</span>;
		const percent = Math.min(100, Math.floor((done / total) * 100));
		return (
			<span className="text-muted-foreground tabular-nums">
				已处理 {done.toLocaleString()} / {total.toLocaleString()} 行 · {percent}%
			</span>
		);
	}
	if (run.runStatus !== "success") {
		return <span className="text-muted-foreground">取 {run.fetchedRows} 行</span>;
	}
	if (!run.dataChanged) {
		return <span className="text-muted-foreground">取 {run.fetchedRows} 行 · 无变化</span>;
	}
	return (
		<span className="text-muted-foreground">
			取 {run.fetchedRows} 行 · 更新 {run.updatedSubjects} 份
			{run.createdSubjects ? ` · 新建 ${run.createdSubjects} 份` : ""} / {run.updatedFields} 个字段
			{run.skippedFields ? ` · 跳过 ${run.skippedFields} 个` : ""}
		</span>
	);
}
