import { useQuery } from "@tanstack/react-query";
import { ChevronDown } from "lucide-react";
import { useState } from "react";

import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "#/components/ui/collapsible";
import { DetailRow } from "#/components/ui/detail-row";
import { SkeletonList } from "#/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { Tag } from "#/components/ui/tag";
import { biApi, type DataSourceRow, type TableInfo } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import {
	BiShareTag,
	BiStatusTag,
	isInternalDataSourceType,
	isSourceRefInvalid,
	sourceRefSummary,
	sourceTypeLabel,
} from "../shared";

function referencedTypeDescription(sourceType: string): string {
	if (sourceType === "internal_raw") return "数据系统原始数据的内置数据集，字段来自原始数据源的字段定义。";
	if (sourceType === "internal_subject") return "数据系统主体档案的内置数据集，字段来自主体类型的字段配置。";
	return "引用数据系统的数据库连接，连接配置由数据系统维护。";
}

function SchemaTables({ tables }: { tables: TableInfo[] }) {
	return (
		<div className="rounded-md border border-border">
			{tables.map((table) => (
				<Collapsible key={table.name} className="border-b border-border last:border-b-0">
					<CollapsibleTrigger className="group flex w-full items-center gap-2 px-2.5 py-2 text-left outline-none focus-visible:outline-2 focus-visible:outline-primary">
						<ChevronDown
							className="size-3.5 shrink-0 text-muted-foreground transition-transform group-data-[panel-open]:rotate-180"
							aria-hidden="true"
						/>
						<span className="font-mono text-xs font-medium text-foreground">{table.name}</span>
						{table.comment ? <span className="truncate text-xs text-muted-foreground">{table.comment}</span> : null}
						<Tag variant="outline" className="ml-auto shrink-0 text-xs tabular-nums">
							{table.columns.length} 列
						</Tag>
					</CollapsibleTrigger>
					<CollapsibleContent>
						<div className="px-2.5 pb-2">
							{table.columns.length === 0 ? (
								<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
									该表没有可读取的列。
								</p>
							) : (
								<Table>
									<TableHeader>
										<TableRow>
											<TableHead scope="col">列名</TableHead>
											<TableHead scope="col">类型</TableHead>
											<TableHead scope="col">说明</TableHead>
										</TableRow>
									</TableHeader>
									<TableBody>
										{table.columns.map((column) => (
											<TableRow key={column.name}>
												<TableCell>
													<span className="font-mono text-xs text-foreground">{column.name}</span>
													{column.isPrimaryKey ? (
														<Tag variant="outline" className="ml-1.5 text-[11px]">
															主键
														</Tag>
													) : null}
												</TableCell>
												<TableCell>
													<span className="font-mono text-xs text-muted-foreground">{column.type}</span>
												</TableCell>
												<TableCell>
													<span className="text-xs text-muted-foreground">{column.comment || "—"}</span>
												</TableCell>
											</TableRow>
										))}
									</TableBody>
								</Table>
							)}
						</div>
					</CollapsibleContent>
				</Collapsible>
			))}
		</div>
	);
}

/** 数据源详情:连接信息 + 按需读取表结构(不自动请求,避免点开就探测业务库)。 */
export function BiDataSourceDetailDialog({
	row,
	open,
	canEdit,
	onOpenChange,
	onEdit,
}: {
	row: DataSourceRow | null;
	open: boolean;
	canEdit: boolean;
	onOpenChange: (next: boolean) => void;
	onEdit: (row: DataSourceRow) => void;
}) {
	const [schemaRequested, setSchemaRequested] = useState(false);
	const schemaQuery = useQuery({
		...biApi.dataSources.schema.queryOptions(row?.id ?? ""),
		enabled: schemaRequested && Boolean(row?.id),
	});

	if (!row) return null;

	const tables = schemaQuery.data?.tables ?? [];
	const schemaError = schemaQuery.isError ? toApiError(schemaQuery.error).message : null;
	const isInternal = isInternalDataSourceType(row.sourceType);
	const isReferenced = Boolean(row.refId) || isInternal;
	const refInvalid = isSourceRefInvalid(row.refName);
	const description = isReferenced
		? isInternal
			? "数据系统内置数据集：引用来源与可用字段。字段定义由数据系统统一维护。"
			: "引用型数据源：引用来源与表结构。连接信息由数据系统统一维护，已保存的密码不会回显。"
		: "数据源连接信息与表结构。已保存的密码不会回显。";

	function loadSchema() {
		if (!schemaRequested) {
			setSchemaRequested(true);
			return;
		}
		void schemaQuery.refetch();
	}

	return (
		<DetailDialog
			open={open}
			onOpenChange={onOpenChange}
			title={row.name}
			description={description}
			tag={
				<span className="flex flex-wrap items-center gap-1.5">
					<Tag variant="outline" className="text-xs">
						{sourceTypeLabel(row.sourceType)}
					</Tag>
					<BiStatusTag value={row.status} />
				</span>
			}
			meta={{ id: row.id, createdAt: row.createdAt, updatedAt: row.updatedAt }}
			onEdit={canEdit && row.canManage ? () => onEdit(row) : undefined}
		>
			<div>
				{isReferenced ? (
					<>
						<DetailRow label="引用来源">
							<span className={refInvalid ? "text-xs font-medium text-warn-fg" : "text-sm text-foreground"}>
								{sourceRefSummary(row.refName)}
							</span>
						</DetailRow>
						<DetailRow label="类型说明">
							<span className="text-xs text-muted-foreground">{referencedTypeDescription(row.sourceType)}</span>
						</DetailRow>
						{refInvalid ? (
							<Alert variant="warn" title="引用已失效" className="mb-2">
								引用的数据系统资源已删除或不可见，表结构与查询不可用；请删除后重新从数据系统导入。
							</Alert>
						) : null}
					</>
				) : (
					<>
						<DetailRow label="主机">{row.connection.host || "—"}</DetailRow>
						<DetailRow label="端口">
							<span className="tabular-nums">{row.connection.port}</span>
						</DetailRow>
						<DetailRow label="数据库">
							<span className="font-mono text-xs">{row.connection.database}</span>
						</DetailRow>
						<DetailRow label="用户名">
							<span className="font-mono text-xs">{row.connection.username}</span>
						</DetailRow>
						<DetailRow label="密码">
							<span className="text-xs text-muted-foreground">已保存(接口不回显)</span>
						</DetailRow>
					</>
				)}
				<DetailRow label="共享">
					<BiShareTag share={row.share} />
				</DetailRow>
				<DetailRow label="归属人">{row.createdByName || "—"}</DetailRow>
			</div>

			<section className="space-y-2">
				<div className="flex flex-wrap items-center justify-between gap-2">
					<h3 className="font-heading text-sm font-semibold text-foreground">{isInternal ? "字段结构" : "表结构"}</h3>
					<Button variant="outline" size="sm" loading={schemaQuery.isFetching} onClick={loadSchema}>
						{isInternal
							? schemaRequested
								? schemaError
									? "重试读取"
									: "重新读取字段"
								: "读取字段"
							: schemaRequested
								? schemaError
									? "重试读取"
									: "重新读取表结构"
								: "读取表结构"}
					</Button>
				</div>

				{!schemaRequested ? (
					<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
						{isInternal
							? "点击「读取字段」读取数据系统的内置数据集，展示可用字段（虚拟表 data_raw / data_subject）。"
							: isReferenced
								? "点击「读取表结构」通过数据系统实时连接读取业务库表名、列名、类型与主键信息。"
								: "点击「读取表结构」连接数据库,读取表名、列名、类型与主键信息。"}
					</p>
				) : schemaQuery.isPending ? (
					<SkeletonList rows={4} avatar={false} />
				) : schemaError ? (
					<Alert variant="danger" title={isInternal ? "读取字段失败" : "读取表结构失败"}>
						{schemaError}
						<span className="mt-1 block text-xs text-muted-foreground">
							{isInternal
								? "请确认引用的数据系统数据源或主体类型仍然存在且字段可用后重试。"
								: isReferenced
									? "请确认引用的数据系统连接仍然存在且数据库可访问后重试。"
									: "请确认数据源凭据正确、数据库可访问,且账号有读取元数据的权限后重试。"}
						</span>
					</Alert>
				) : tables.length === 0 ? (
					<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
						{isInternal ? "该数据集没有可用字段。" : "该数据库中暂无可读取的表。"}
					</p>
				) : (
					<>
						<p className="text-xs text-muted-foreground">
							{isInternal
								? `共 ${tables.length} 个虚拟数据集，点击展开字段信息。`
								: `共 ${tables.length} 张表,点击表名展开列信息。`}
						</p>
						<SchemaTables tables={tables} />
					</>
				)}
			</section>
		</DetailDialog>
	);
}
