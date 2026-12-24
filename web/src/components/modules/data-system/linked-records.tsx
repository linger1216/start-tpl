import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ChevronDown, ExternalLink } from "lucide-react";
import { useState } from "react";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { dataApi, type SubjectRecord } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";
import { ArrayCellValue } from "./array-cell";

const PAGE_SIZE = 20;

/** 折叠时挑两三个有值的字段做摘要;字段顺序跟数据源配置一致。 */
function summaryFields(record: SubjectRecord) {
	return record.fields.filter((field) => (record.cells[field.key] ?? "").trim() !== "").slice(0, 3);
}

export function LinkedRecords({ subjectId }: { subjectId: string }) {
	const [page, setPage] = useState(1);
	const [expanded, setExpanded] = useState("");
	const records = useQuery(dataApi.subjectRecords.queryOptions(subjectId, page, PAGE_SIZE));
	const rows = records.data?.rows ?? [];
	const total = records.data?.total ?? 0;

	return (
		<section className="rounded-card border border-border bg-card p-5">
			<div className="mb-2 flex items-center justify-between gap-2">
				<div className="space-y-0.5">
					<div className="text-xs font-medium text-muted-foreground">关联记录</div>
					<p className="text-xs text-muted-foreground">
						每条都写明关联原因;「本档案原始记录」是建档时写进这份档案的那一行原始数据,不是与其他档案的关联。
					</p>
				</div>
				<Tag variant="secondary" className="shrink-0 tabular-nums text-xs">
					{total} 条
				</Tag>
			</div>
			{records.isPending ? <SkeletonList rows={3} /> : null}
			{records.isError ? <p className="text-sm text-destructive">{toApiError(records.error).message}</p> : null}
			{!records.isPending && !records.isError && rows.length === 0 ? (
				<p className="rounded-md border border-dashed border-border-strong px-3 py-2 text-xs text-muted-foreground">
					还没有关联记录 —— 在数据映射里选择「仅关联记录」后，应用映射会把原始数据关联到这里。
				</p>
			) : null}
			{rows.length ? (
				<ul className="divide-y divide-border rounded-md border border-border">
					{rows.map((record) => {
						const open = expanded === record.id;
						return (
							<li key={record.id}>
								<button
									type="button"
									aria-expanded={open}
									onClick={() => setExpanded(open ? "" : record.id)}
									className="flex w-full min-w-0 items-start gap-3 px-2.5 py-2 text-left outline-none transition-colors duration-150 ease-brand hover:bg-hover"
								>
									<ChevronDown
										className={cn(
											"mt-0.5 size-3.5 shrink-0 text-muted-foreground transition-transform duration-150",
											open && "rotate-180",
										)}
										aria-hidden="true"
									/>
									<span className="min-w-0 flex-1 space-y-1">
										<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
											<span className="font-medium">{record.sourceName || "未知来源"}</span>
											<span className="text-muted-foreground">{record.mappingName || "未知映射"}</span>
											{record.ownRecord ? (
												<Tag variant="outline" className="text-xs">
													本档案原始记录
												</Tag>
											) : null}
											{record.createdAt ? (
												<span className="text-muted-foreground">{formatLocalMinute(record.createdAt)}</span>
											) : null}
										</span>
										{record.reason ? (
											<span className="flex flex-wrap gap-x-2 text-xs text-muted-foreground">
												<span className="shrink-0">关联原因</span>
												<span className="min-w-0 break-words text-foreground">{record.reason}</span>
											</span>
										) : null}
										<span className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
											{summaryFields(record).map((field) => (
												<span key={field.key} className="min-w-0 max-w-64 truncate" title={record.cells[field.key]}>
													{field.label || field.key}：{record.cells[field.key]}
												</span>
											))}
										</span>
									</span>
								</button>
								{open ? (
									<div className="border-t border-border/60 bg-muted/30 px-3 py-2">
										<dl className="grid gap-x-6 gap-y-1 sm:grid-cols-2">
											{record.fields.map((field) => (
												<div key={field.key} className="flex min-w-0 items-baseline gap-2 text-xs">
													<dt className="w-24 shrink-0 truncate text-muted-foreground">{field.label || field.key}</dt>
													<dd className="min-w-0 flex-1">
														<ArrayCellValue value={record.cells[field.key] ?? ""} limit={Number.MAX_SAFE_INTEGER} />
													</dd>
												</div>
											))}
										</dl>
										<Link
											to="/data-system/raw"
											search={{ source: record.sourceId }}
											className="mt-2 inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-primary hover:underline"
										>
											<ExternalLink className="size-3" aria-hidden="true" />
											查看原始数据
										</Link>
									</div>
								) : null}
							</li>
						);
					})}
				</ul>
			) : null}
			{total > PAGE_SIZE ? (
				<PaginationControl
					page={page}
					pageSize={PAGE_SIZE}
					total={total}
					onPageChange={(next) => {
						setExpanded("");
						setPage(next);
					}}
				/>
			) : null}
		</section>
	);
}
