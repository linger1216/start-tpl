import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Database, FileInput, Layers, Link2, Plus, Share2 } from "lucide-react";
import { useDeferredValue, useEffect, useMemo, useState } from "react";
import { toast } from "sonner";

import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { TextCell, timeColumn } from "#/components/modules/shared/table-kit";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { RefreshButton } from "#/components/ui/refresh-button";
import { SkeletonCards } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useLedgerDialogs } from "#/hooks/use-ledger-dialogs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { biApi, type DataSourceRow, type DataSourceUpdateInput } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import {
	BiShareTag,
	BiStatusTag,
	isExternalDataSourceType,
	isInternalDataSourceType,
	isSourceRefInvalid,
	sourceHostSummary,
	sourceRefSummary,
	sourceTypeLabel,
} from "../shared";
import { BiDataSourceDetailDialog } from "./detail";
import { BiDataSourceForm } from "./form";
import { BiDataSourceImportDialog } from "./import-dialog";

const columnHelper = createAppColumnHelper<DataSourceRow>();

function buildDataSourceColumns({
	canEdit,
	canRemove,
	busyId,
	probingId,
	onView,
	onTest,
	onEdit,
	onDelete,
}: {
	canEdit: boolean;
	canRemove: boolean;
	busyId: string | null;
	probingId: string | null;
	onView: (row: DataSourceRow) => void;
	onTest: (row: DataSourceRow) => void;
	onEdit: (row: DataSourceRow) => void;
	onDelete: (row: DataSourceRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("name", {
			header: "名称",
			sortFn: "text",
			size: 180,
			cell: (ctx) => <span className="block truncate text-sm font-medium text-foreground">{ctx.getValue()}</span>,
		}),
		columnHelper.accessor("sourceType", {
			header: "类型",
			sortFn: "text",
			size: 110,
			cell: (ctx) => (
				<Tag variant="outline" className="text-xs">
					{sourceTypeLabel(ctx.getValue())}
				</Tag>
			),
		}),
		columnHelper.display({
			id: "endpoint",
			header: "连接 / 引用来源",
			size: 260,
			cell: (ctx) => {
				const row = ctx.row.original;
				if (isInternalDataSourceType(row.sourceType)) {
					const stale = isSourceRefInvalid(row.refName);
					return (
						<span className="flex min-w-0 items-start gap-1.5" title={sourceRefSummary(row.refName)}>
							<Link2 className="mt-0.5 size-3.5 shrink-0 text-muted-foreground" aria-hidden="true" />
							<span className="min-w-0 flex-1">
								<span className={`block truncate text-xs font-medium ${stale ? "text-warn-fg" : "text-foreground"}`}>
									{row.refName || "引用已失效"}
								</span>
								<span className="block truncate text-xs text-muted-foreground">数据系统引用</span>
							</span>
						</span>
					);
				}
				const summary = sourceHostSummary(row.connection.host, row.connection.port, row.connection.database);
				return (
					<span className="block min-w-0">
						<span className="block max-w-72 truncate font-mono text-xs text-muted-foreground" title={summary}>
							{summary}
						</span>
						{row.refId ? (
							<span
								className={`mt-0.5 flex items-center gap-1 text-xs ${
									isSourceRefInvalid(row.refName) ? "text-warn-fg" : "text-muted-foreground"
								}`}
							>
								<Link2 className="size-3 shrink-0" aria-hidden="true" />
								引用自 {row.refName || "引用已失效"}
							</span>
						) : null}
					</span>
				);
			},
		}),
		columnHelper.accessor("share", {
			header: "共享",
			size: 96,
			cell: (ctx) => <BiShareTag share={ctx.getValue()} />,
		}),
		columnHelper.accessor("status", {
			header: "状态",
			size: 88,
			cell: (ctx) => <BiStatusTag value={ctx.getValue()} />,
		}),
		columnHelper.accessor("createdByName", {
			header: "归属人",
			size: 110,
			cell: (ctx) => (
				<span className="text-xs text-muted-foreground">
					<TextCell value={ctx.getValue()} />
				</span>
			),
		}),
		timeColumn<DataSourceRow>("createdAt", { header: "创建时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 230,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				const manageable = canEdit || canRemove ? row.canManage : false;
				return (
					<div className="flex flex-wrap items-center gap-3">
						<ActionButton disabled={busy} onClick={() => onView(row)}>
							详情
						</ActionButton>
						{isExternalDataSourceType(row.sourceType) ? (
							<ActionButton disabled={busy || probingId === row.id} onClick={() => onTest(row)}>
								{probingId === row.id ? "测试中…" : "测试连接"}
							</ActionButton>
						) : null}
						{canEdit && manageable ? (
							<ActionButton disabled={busy} onClick={() => onEdit(row)}>
								编辑
							</ActionButton>
						) : null}
						{canRemove && manageable ? (
							<ActionButton tone="danger" disabled={busy} onClick={() => onDelete(row)}>
								删除
							</ActionButton>
						) : null}
					</div>
				);
			},
		}),
	]);
}

/** 报表报告 ▸ 数据源：维护外部 MySQL / PostgreSQL 连接，支持从数据系统导入引用源/内置数据集，并提供探测与结构读取。 */
export function BiSourcesPage() {
	const queryClient = useQueryClient();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_datasource:add");
	const canEdit = useHasPerm("sys:bi_datasource:edit");
	const canRemove = useHasPerm("sys:bi_datasource:remove");
	const dialogs = useLedgerDialogs<DataSourceRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [importOpen, setImportOpen] = useState(false);

	const listQuery = useQuery({
		...biApi.dataSources.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.dataSources.all.queryOptions());
	const rows = listQuery.data?.rows ?? [];
	const total = listQuery.data?.total ?? 0;

	useEffect(() => {
		if (!listQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil((listQuery.data?.total ?? 0) / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data]);

	const invalidate = () => queryClient.invalidateQueries(biApi.dataSources.pathFilter());
	const createMutation = useMutation(
		biApi.dataSources.create.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setCreateOpen(false);
				toast.success("已创建数据源");
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.dataSources.update.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setEditing(null);
				toast.success("已保存数据源");
			},
		}),
	);
	const deleteMutation = useMutation(
		biApi.dataSources.remove.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setPendingDelete(null);
				toast.success("已删除数据源");
			},
			onError: (error) => {
				dialogs.setPendingDelete(null);
				toastApiError(error);
			},
		}),
	);
	const rowProbeMutation = useMutation(
		biApi.dataSources.probe.mutationOptions({
			onSuccess: (result, input) => {
				const endpoint = `${input.connection.host}:${input.connection.port}/${input.connection.database}`;
				if (result.ok) {
					toast.success("连接成功", {
						description: `${endpoint} · ${result.message}（${result.elapsedMs} ms）`,
					});
					return;
				}
				toast.error("连接失败", {
					description: `${endpoint} · ${result.message || "无法连接数据库，请检查主机、端口与账号。"}`,
				});
			},
			onError: toastApiError,
		}),
	);

	const allRows = allQuery.data ?? [];
	const stats: StatItem[] = useMemo(() => {
		const enabled = allRows.filter((row) => row.status === 1).length;
		const shared = allRows.filter((row) => row.share === 1).length;
		const mysql = allRows.filter((row) => row.sourceType === "mysql").length;
		const postgresql = allRows.filter((row) => row.sourceType === "postgresql").length;
		const internal = allRows.filter((row) => isInternalDataSourceType(row.sourceType)).length;
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "数据源总数",
				value: unavailable ?? allRows.length,
				description: "MySQL / PostgreSQL / 数据系统导入",
				Icon: Database,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "个",
			},
			{
				key: "enabled",
				label: "已启用",
				value: unavailable ?? enabled,
				description: "停用后不再作为新配置候选",
				Icon: CheckCircle2,
				tone: "bg-hue-emerald-soft text-hue-emerald-fg",
				unit: "个",
			},
			{
				key: "shared",
				label: "已共享",
				value: unavailable ?? shared,
				description: "对其他有权限用户可见",
				Icon: Share2,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "个",
			},
			{
				key: "types",
				label: "类型分布（MySQL / PostgreSQL / 数据系统导入）",
				value: unavailable ?? `${mysql} / ${postgresql} / ${internal}`,
				description: "按外部与数据系统导入类型计数",
				Icon: Layers,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
			},
		];
	}, [allRows, allQuery.isError]);

	function openCreateForm() {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openCreate();
	}

	function openEditForm(row: DataSourceRow) {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openEdit(row);
	}

	function submitDataSourceForm(input: DataSourceUpdateInput) {
		if (dialogs.editing) {
			updateMutation.mutate({ id: dialogs.editing.id, input });
			return;
		}
		if (!isExternalDataSourceType(input.sourceType) || !input.connection) return;
		createMutation.mutate({
			name: input.name,
			sourceType: input.sourceType,
			connection: input.connection,
			share: input.share,
			status: input.status,
		});
	}

	const busyId = deleteMutation.isPending ? (deleteMutation.variables?.id ?? null) : null;
	const probingId = rowProbeMutation.isPending ? (rowProbeMutation.variables?.id ?? null) : null;
	const columns = buildDataSourceColumns({
		canEdit,
		canRemove,
		busyId,
		probingId,
		onView: dialogs.setViewing,
		onTest: (row) =>
			rowProbeMutation.mutate({
				id: row.id,
				sourceType: row.sourceType,
				connection: { ...row.connection, password: "" },
			}),
		onEdit: openEditForm,
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.sources",
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const formError = updateMutation.isError
		? toApiError(updateMutation.error).message
		: createMutation.isError
			? toApiError(createMutation.error).message
			: null;

	return (
		<PageFrame>
			<PageHeader
				title="数据源"
				description="连接 MySQL / PostgreSQL 业务库，或从数据系统导入数据库连接、原始数据与主体档案，维护连接与字段来源。"
			/>

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索数据源名称 / 主机 / 库名…"
				actions={
					<>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<>
								<Button variant="outline" size="sm" onClick={() => setImportOpen(true)}>
									<FileInput className="size-3.5" />
									从数据系统导入
								</Button>
								<Button size="sm" onClick={openCreateForm}>
									<Plus className="size-3.5" />
									新增数据源
								</Button>
							</>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}

			<LedgerCard
				title="数据源清单"
				Icon={Database}
				count={total}
				total={total}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={
					listQuery.isError
						? "读取失败,请重试"
						: keyword.trim()
							? "没有匹配的数据源"
							: "还没有数据源，点「新增数据源」或「从数据系统导入」开始配置"
				}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			{dialogs.formOpen ? (
				<BiDataSourceForm
					key={dialogs.editing?.id ?? "new"}
					editing={dialogs.editing}
					pending={createMutation.isPending || updateMutation.isPending}
					error={formError}
					onCancel={() => {
						createMutation.reset();
						updateMutation.reset();
						dialogs.setCreateOpen(false);
						dialogs.setEditing(null);
					}}
					onSubmit={submitDataSourceForm}
				/>
			) : null}

			{importOpen ? (
				<BiDataSourceImportDialog
					onClose={() => {
						setImportOpen(false);
						void invalidate();
					}}
				/>
			) : null}

			{dialogs.viewing ? (
				<BiDataSourceDetailDialog
					key={dialogs.viewing.id}
					row={dialogs.viewing}
					open={dialogs.viewingOpen}
					canEdit={canEdit}
					onOpenChange={(next) => {
						if (!next) dialogs.setViewing(null);
					}}
					onEdit={openEditForm}
				/>
			) : null}

			<ConfirmDialog
				open={dialogs.confirmOpen}
				onOpenChange={(next) => {
					if (!next && !deleteMutation.isPending) dialogs.setPendingDelete(null);
				}}
				title={dialogs.pendingDelete ? `删除数据源「${dialogs.pendingDelete.name}」？` : "删除数据源"}
				description="删除后引用该数据源的指标与筛选条件将无法继续查询,此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
