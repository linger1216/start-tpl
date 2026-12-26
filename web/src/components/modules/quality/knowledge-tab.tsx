import { useQuery } from "@tanstack/react-query";
import { Lightbulb } from "lucide-react";
import { useMemo, useState } from "react";

import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { actionsColumn } from "#/components/modules/shared/table-kit";
import { Button } from "#/components/ui/button";
import { DIALOG_FIT, Dialog, DialogBody, DialogContent, DialogHeader, DialogTitle } from "#/components/ui/dialog";
import { SkeletonList } from "#/components/ui/skeleton";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { type QualityKnowledgeItem, qualityApi } from "#/lib/api/quality";
import { createAppColumnHelper, matchKeyword } from "#/lib/table";

type KnowledgeRow = QualityKnowledgeItem & { id: string };

const column = createAppColumnHelper<KnowledgeRow>();

export function QualityKnowledgeTab() {
	const [search, setSearch] = useState("");
	const [viewing, setViewing] = useState<KnowledgeRow | null>(null);
	const knowledgeQuery = useQuery(qualityApi.knowledge.queryOptions());
	const rows = useMemo<KnowledgeRow[]>(
		() => (knowledgeQuery.data ?? []).map((item) => ({ ...item, id: item.file })),
		[knowledgeQuery.data],
	);
	const filtered = useMemo(
		() => rows.filter((row) => matchKeyword([row.title, row.case, row.file, row.content], search)),
		[rows, search],
	);

	const columns = useMemo(
		() =>
			column.columns([
				column.accessor("title", { header: "经验", size: 280 }),
				column.accessor("case", {
					header: "关联合例",
					size: 160,
					cell: (ctx) => <span className="font-mono text-xs">{ctx.getValue()}</span>,
				}),
				column.accessor("file", {
					header: "文件",
					size: 260,
					cell: (ctx) => <span className="font-mono text-xs text-muted-foreground">{ctx.getValue()}</span>,
				}),
				actionsColumn<KnowledgeRow>({
					size: 90,
					viewLabel: "查看",
					onView: setViewing,
				}),
			]),
		[],
	);

	const { table, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "quality.knowledge",
	});

	return (
		<>
			<LedgerToolbar
				search={search}
				onSearchChange={(value) => {
					setSearch(value);
					table.setPageIndex(0);
				}}
				searchPlaceholder="搜索经验标题、用例或正文"
			/>
			{knowledgeQuery.isPending ? (
				<SkeletonList rows={4} avatar={false} />
			) : (
				<LedgerCard
					title="修复经验"
					Icon={Lightbulb}
					count={filtered.length}
					busy={knowledgeQuery.isFetching}
					emptyText={
						knowledgeQuery.isError
							? "读取失败，请重试"
							: "暂无修复经验；修复失败项后按 quality/knowledge/README.md 追加一条"
					}
					table={table}
					onColumnSizingChange={persistColumnSizing}
				/>
			)}
			<Dialog
				open={viewing !== null}
				onOpenChange={(open) => {
					if (!open) setViewing(null);
				}}
			>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
					<DialogHeader>
						<DialogTitle>{viewing?.title}</DialogTitle>
						{viewing ? (
							<p className="font-mono text-xs text-muted-foreground">
								{viewing.case} · quality/knowledge/{viewing.file}
							</p>
						) : null}
					</DialogHeader>
					<DialogBody>
						<pre className="font-mono text-xs leading-6 whitespace-pre-wrap">{viewing?.content ?? ""}</pre>
					</DialogBody>
					<div className="flex justify-end border-t border-border pt-3">
						<Button variant="outline" size="sm" onClick={() => setViewing(null)}>
							关闭
						</Button>
					</div>
				</DialogContent>
			</Dialog>
		</>
	);
}
