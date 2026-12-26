import { ClipboardList } from "lucide-react";
import { useMemo, useState } from "react";

import { QualityStatusTag } from "#/components/modules/quality/status";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { SkeletonList } from "#/components/ui/skeleton";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import type { QualityCatalog } from "#/lib/api/quality";
import { createAppColumnHelper, matchKeyword } from "#/lib/table";

type CheckRow = {
	id: string;
	category: string;
	categoryName: string;
	title: string;
	checks: string;
	standard: string;
	latestStatus: "passed" | "failed" | "unverified" | "";
	latestReason: string;
};

const column = createAppColumnHelper<CheckRow>();

export function QualityChecksTab({
	catalog,
	categoryFilter,
	loading,
	failed,
}: {
	catalog?: QualityCatalog;
	categoryFilter: string | null;
	loading: boolean;
	failed: boolean;
}) {
	const [search, setSearch] = useState("");
	const categories = catalog?.categories ?? [];

	const rows = useMemo<CheckRow[]>(
		() =>
			categories.flatMap((category) =>
				category.cases.map((item) => ({
					id: item.id,
					category: category.category,
					categoryName: category.name,
					title: item.title,
					checks: item.checks,
					standard: item.standard,
					latestStatus: item.latestStatus,
					latestReason: item.latestReason,
				})),
			),
		[categories],
	);
	const filtered = useMemo(
		() =>
			rows.filter(
				(row) =>
					(categoryFilter === null || row.category === categoryFilter) &&
					matchKeyword([row.categoryName, row.title, row.id, row.checks, row.standard], search),
			),
		[rows, categoryFilter, search],
	);

	const columns = useMemo(
		() =>
			column.columns([
				column.accessor("latestStatus", {
					header: "最近状态",
					size: 100,
					cell: (ctx) => <QualityStatusTag status={ctx.getValue()} />,
				}),
				column.accessor("categoryName", { header: "类别", size: 90 }),
				column.accessor("title", {
					header: "检查项",
					size: 210,
					cell: (ctx) => (
						<div className="min-w-0">
							<div className="truncate font-medium">{ctx.getValue()}</div>
							<div className="truncate font-mono text-xs text-muted-foreground">{ctx.row.original.id}</div>
						</div>
					),
				}),
				column.accessor("checks", {
					header: "检查什么",
					size: 300,
					cell: (ctx) => <span className="line-clamp-2 text-xs leading-5">{ctx.getValue()}</span>,
				}),
				column.accessor("standard", {
					header: "达标标准",
					size: 300,
					cell: (ctx) => <span className="line-clamp-2 text-xs leading-5">{ctx.getValue()}</span>,
				}),
				column.accessor("latestReason", {
					header: "最近结果",
					size: 180,
					cell: (ctx) =>
						ctx.getValue() ? (
							<span className="line-clamp-2 text-xs text-muted-foreground" title={ctx.getValue()}>
								{ctx.getValue()}
							</span>
						) : (
							<span className="text-xs text-muted-foreground">—</span>
						),
				}),
			]),
		[],
	);

	const { table, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "quality.catalog.checks",
	});

	return (
		<>
			<LedgerToolbar
				search={search}
				onSearchChange={(value) => {
					setSearch(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索检查项、检查内容或标准"
				actions={<span className="text-xs text-muted-foreground tabular-nums">共 {filtered.length} 条检查项</span>}
			/>
			{loading ? (
				<SkeletonList rows={6} avatar={false} />
			) : (
				<LedgerCard
					title="质量检查项"
					Icon={ClipboardList}
					count={filtered.length}
					busy={false}
					emptyText={failed ? "读取失败，请重试" : "暂无匹配的检查项"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			)}
		</>
	);
}
