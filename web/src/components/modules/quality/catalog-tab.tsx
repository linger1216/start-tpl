import { ClipboardList } from "lucide-react";
import { useMemo, useState } from "react";

import { QualityStatusTag } from "#/components/modules/quality/status";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import type { QualityCatalog } from "#/lib/api/quality";
import { createAppColumnHelper, matchKeyword } from "#/lib/table";

const SOURCE_LABELS: Record<string, string> = {
	go: "Go 测试",
	web: "前端单测",
	e2e: "E2E",
};

type TestRow = {
	id: string;
	category: string;
	categoryName: string;
	title: string;
	subtitle: string;
	sourceLabel: string;
	latestStatus: "passed" | "failed" | "unverified" | "";
	name: string;
	file: string;
	runCount: number;
	failCount: number;
};

const column = createAppColumnHelper<TestRow>();

export function QualityCatalogTab({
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
	const inventory = catalog?.inventory ?? [];

	const rows = useMemo<TestRow[]>(() => {
		const categoryNames = new Map(categories.map((category) => [category.category, category.name]));
		const categoryOrder = new Map(categories.map((category, index) => [category.category, index]));
		return inventory
			.map((item) => ({
				id: item.id,
				category: item.category,
				categoryName: categoryNames.get(item.category) ?? item.category,
				title: item.title,
				subtitle: item.name && item.name !== item.title ? `${item.name} · ${item.file}` : item.file,
				sourceLabel: SOURCE_LABELS[item.source] ?? item.source,
				latestStatus: item.latestStatus,
				name: item.name,
				file: item.file,
				runCount: item.runCount ?? 0,
				failCount: item.failCount ?? 0,
			}))
			.sort((left, right) => {
				const leftOrder = categoryOrder.get(left.category) ?? Number.MAX_SAFE_INTEGER;
				const rightOrder = categoryOrder.get(right.category) ?? Number.MAX_SAFE_INTEGER;
				if (leftOrder !== rightOrder) return leftOrder - rightOrder;
				return left.title.localeCompare(right.title, "zh-Hans-CN");
			});
	}, [categories, inventory]);

	const filtered = useMemo(
		() =>
			rows.filter(
				(row) =>
					(categoryFilter === null || row.category === categoryFilter) &&
					matchKeyword(
						[row.categoryName, row.title, row.subtitle, row.name, row.file, row.id, row.sourceLabel],
						search,
					),
			),
		[rows, categoryFilter, search],
	);

	const columns = useMemo(
		() =>
			column.columns([
				column.accessor("latestStatus", {
					header: "状态",
					size: 100,
					cell: (ctx) => <QualityStatusTag status={ctx.getValue()} />,
				}),
				column.accessor("categoryName", { header: "类别", size: 90 }),
				column.accessor("sourceLabel", {
					header: "来源",
					size: 100,
					cell: (ctx) => (
						<Tag variant="outline" className="text-xs">
							{ctx.getValue()}
						</Tag>
					),
				}),
				column.accessor("title", {
					header: "测试用例",
					size: 440,
					cell: (ctx) => (
						<div className="min-w-0">
							<div className="text-sm font-medium break-words">{ctx.getValue()}</div>
							<div className="line-clamp-2 text-xs leading-5 text-muted-foreground" title={ctx.row.original.subtitle}>
								{ctx.row.original.subtitle}
							</div>
						</div>
					),
				}),
				column.accessor("runCount", {
					header: "运行次数",
					size: 90,
					cell: (ctx) => <span className="text-xs tabular-nums">{ctx.getValue()}</span>,
				}),
				column.accessor("failCount", {
					header: "失败次数",
					size: 90,
					cell: (ctx) => (
						<span className={ctx.getValue() > 0 ? "text-xs tabular-nums text-destructive" : "text-xs tabular-nums"}>
							{ctx.getValue()}
						</span>
					),
				}),
				column.accessor("id", {
					header: "用例 ID",
					size: 240,
					cell: (ctx) => (
						<span className="font-mono text-xs text-muted-foreground break-all" title={ctx.getValue()}>
							{ctx.getValue()}
						</span>
					),
				}),
			]),
		[],
	);

	const { table, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "quality.catalog.tests",
	});

	return (
		<>
			<LedgerToolbar
				search={search}
				onSearchChange={(value) => {
					setSearch(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索测试目的、文件、用例 ID 或原始名称"
				actions={<span className="text-xs text-muted-foreground tabular-nums">共 {filtered.length} 条测试用例</span>}
			/>
			{loading ? (
				<SkeletonList rows={8} avatar={false} />
			) : (
				<LedgerCard
					title="测试用例"
					Icon={ClipboardList}
					count={filtered.length}
					busy={false}
					emptyText={failed ? "读取失败，请重试" : "暂无匹配的测试用例"}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			)}
		</>
	);
}
