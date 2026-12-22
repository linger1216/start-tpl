import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, ListChecks, Plus, Share2, SlidersHorizontal } from "lucide-react";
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
import { useLedgerDialogs } from "#/hooks/use-ledger-dialogs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { biApi, type FilterRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiShareTag, countConditionLeaves } from "../shared";
import { BiFilterForm } from "./form";

const columnHelper = createAppColumnHelper<FilterRow>();

function buildFilterColumns({
	canEdit,
	canRemove,
	busyId,
	dataSourceNames,
	onEdit,
	onDelete,
}: {
	canEdit: boolean;
	canRemove: boolean;
	busyId: string | null;
	dataSourceNames: Map<string, string>;
	onEdit: (row: FilterRow) => void;
	onDelete: (row: FilterRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("name", {
			header: "名称",
			sortFn: "text",
			size: 180,
			cell: (ctx) => <span className="block truncate text-sm font-medium text-foreground">{ctx.getValue()}</span>,
		}),
		columnHelper.display({
			id: "dataSource",
			header: "数据源",
			size: 180,
			cell: (ctx) => {
				const sourceId = ctx.row.original.config.dataSourceId;
				const name = dataSourceNames.get(sourceId);
				if (name) {
					return (
						<span className="block max-w-44 truncate text-sm text-foreground" title={name}>
							{name}
						</span>
					);
				}
				return (
					<span
						className="block max-w-44 truncate text-xs text-muted-foreground"
						title={sourceId ? `未找到数据源 ${sourceId}` : "未选择数据源"}
					>
						{sourceId ? `未知数据源（${sourceId.slice(0, 8)}…）` : "未选择"}
					</span>
				);
			},
		}),
		columnHelper.display({
			id: "mainTableName",
			header: "主表",
			size: 160,
			cell: (ctx) => (
				<span className="block max-w-44 truncate font-mono text-xs text-muted-foreground">
					{ctx.row.original.config.mainTableName || "—"}
				</span>
			),
		}),
		columnHelper.display({
			id: "conditionCount",
			header: "条件数",
			size: 88,
			cell: (ctx) => (
				<span className="block text-right text-xs tabular-nums text-muted-foreground">
					{countConditionLeaves(ctx.row.original.config.conditions)}
				</span>
			),
		}),
		columnHelper.accessor("share", {
			header: "共享",
			size: 96,
			cell: (ctx) => <BiShareTag share={ctx.getValue()} />,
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
		timeColumn<FilterRow>("updatedAt", { header: "更新时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 132,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				const editable = canEdit && row.canManage;
				const removable = canRemove && row.canManage;
				if (!editable && !removable) {
					return <span className="text-xs text-muted-foreground">只读</span>;
				}
				return (
					<div className="flex items-center gap-3">
						{editable ? (
							<ActionButton disabled={busy} onClick={() => onEdit(row)}>
								编辑
							</ActionButton>
						) : null}
						{removable ? (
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

/** 报表报告 ▸ 筛选条件:可复用的关联表 + 条件树,供指标配置引用。 */
export function BiFiltersPage() {
	const queryClient = useQueryClient();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_filter:add");
	const canEdit = useHasPerm("sys:bi_filter:edit");
	const canRemove = useHasPerm("sys:bi_filter:remove");
	const dialogs = useLedgerDialogs<FilterRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });

	const listQuery = useQuery({
		...biApi.filters.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.filters.all.queryOptions());
	const dataSourceQuery = useQuery(biApi.dataSources.all.queryOptions());
	const rows = listQuery.data?.rows ?? [];
	const total = listQuery.data?.total ?? 0;
	const dataSourceNames = useMemo(
		() => new Map((dataSourceQuery.data ?? []).map((source) => [source.id, source.name])),
		[dataSourceQuery.data],
	);

	useEffect(() => {
		if (!listQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil((listQuery.data?.total ?? 0) / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data]);

	const invalidate = () => queryClient.invalidateQueries(biApi.filters.pathFilter());
	const createMutation = useMutation(
		biApi.filters.create.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setCreateOpen(false);
				toast.success("已创建筛选条件");
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.filters.update.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setEditing(null);
				toast.success("已保存筛选条件");
			},
		}),
	);
	const deleteMutation = useMutation(
		biApi.filters.remove.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setPendingDelete(null);
				toast.success("已删除筛选条件");
			},
			onError: (error) => {
				dialogs.setPendingDelete(null);
				toastApiError(error);
			},
		}),
	);

	const allRows = allQuery.data ?? [];
	const stats: StatItem[] = useMemo(() => {
		const enabled = allRows.filter((row) => row.status === 1).length;
		const shared = allRows.filter((row) => row.share === 1).length;
		const conditionCount = allRows.reduce((sum, row) => sum + countConditionLeaves(row.config.conditions), 0);
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "筛选条件总数",
				value: unavailable ?? allRows.length,
				description: "可复用的关联与条件配置",
				Icon: SlidersHorizontal,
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
				key: "conditions",
				label: "条件数合计",
				value: unavailable ?? conditionCount,
				description: "全部筛选条件的叶子条件数",
				Icon: ListChecks,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "条",
			},
		];
	}, [allRows, allQuery.isError]);

	function openCreateForm() {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openCreate();
	}

	function openEditForm(row: FilterRow) {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openEdit(row);
	}

	const busyId = deleteMutation.isPending ? (deleteMutation.variables?.id ?? null) : null;
	const columns = buildFilterColumns({
		canEdit,
		canRemove,
		busyId,
		dataSourceNames,
		onEdit: openEditForm,
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.filters",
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
				title="筛选条件"
				description="把常用的关联表与条件树保存为可复用方案,供指标配置直接引用;支持 AND / OR 嵌套与多种比较操作符。"
			/>

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索筛选条件名称 / 主表 / 说明…"
				actions={
					<>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button size="sm" onClick={openCreateForm}>
								<Plus className="size-3.5" />
								新增筛选条件
							</Button>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}
			{dataSourceQuery.isError ? (
				<Alert variant="warn">数据源列表读取失败,表格里的数据源名称可能无法显示;请稍后重试。</Alert>
			) : null}

			<LedgerCard
				title="筛选条件清单"
				Icon={SlidersHorizontal}
				count={total}
				total={total}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={
					listQuery.isError
						? "读取失败,请重试"
						: keyword.trim()
							? "没有匹配的筛选条件"
							: "还没有筛选条件,点「新增筛选条件」开始配置"
				}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			{dialogs.formOpen ? (
				<BiFilterForm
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
					onSubmit={(input) => {
						if (dialogs.editing) {
							updateMutation.mutate({ id: dialogs.editing.id, input });
							return;
						}
						createMutation.mutate(input);
					}}
				/>
			) : null}

			<ConfirmDialog
				open={dialogs.confirmOpen}
				onOpenChange={(next) => {
					if (!next && !deleteMutation.isPending) dialogs.setPendingDelete(null);
				}}
				title={dialogs.pendingDelete ? `删除筛选条件「${dialogs.pendingDelete.name}」？` : "删除筛选条件"}
				description="删除后引用该筛选条件的指标将无法继续查询,此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
