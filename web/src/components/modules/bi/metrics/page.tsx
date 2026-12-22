import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Crosshair, Database, Plus, Share2 } from "lucide-react";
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
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonCards } from "#/components/ui/skeleton";
import { useLedgerDialogs } from "#/hooks/use-ledger-dialogs";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { type BiScope, biApi, type MetricRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiShareTag, BiStatusTag } from "../shared";
import { BiMetricForm } from "./form";
import { BiMetricPreviewDialog } from "./preview";

const columnHelper = createAppColumnHelper<MetricRow>();

const METRIC_SCOPE_OPTIONS: Array<{ value: BiScope; label: string }> = [
	{ value: "all", label: "全部可见" },
	{ value: "owned", label: "我创建的" },
	{ value: "sharedByMe", label: "我分享的" },
	{ value: "sharedToMe", label: "分享给我的" },
];

function metricScopeLabel(scope: BiScope): string {
	return METRIC_SCOPE_OPTIONS.find((option) => option.value === scope)?.label ?? "全部可见";
}

function nextMetricScope(value: unknown): BiScope {
	return METRIC_SCOPE_OPTIONS.some((option) => option.value === value) ? (value as BiScope) : "all";
}

function buildMetricColumns({
	canEdit,
	canRemove,
	busyId,
	dataSourceNames,
	onPreview,
	onEdit,
	onDelete,
}: {
	canEdit: boolean;
	canRemove: boolean;
	busyId: string | null;
	dataSourceNames: Map<string, string>;
	onPreview: (row: MetricRow) => void;
	onEdit: (row: MetricRow) => void;
	onDelete: (row: MetricRow) => void;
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
			size: 160,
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
			header: "主表名",
			size: 150,
			cell: (ctx) => (
				<span
					className="block max-w-44 truncate font-mono text-xs text-muted-foreground"
					title={ctx.row.original.config.mainTableName || "未填写主表"}
				>
					{ctx.row.original.config.mainTableName || "—"}
				</span>
			),
		}),
		columnHelper.display({
			id: "groupCount",
			header: "分组字段数",
			size: 100,
			cell: (ctx) => (
				<span className="block text-right text-xs tabular-nums text-muted-foreground">
					{ctx.row.original.config.groups?.length ?? 0}
				</span>
			),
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
		timeColumn<MetricRow>("updatedAt", { header: "更新时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 170,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				const editable = canEdit && row.canManage;
				const removable = canRemove && row.canManage;
				return (
					<div className="flex items-center gap-3">
						<ActionButton disabled={busy} onClick={() => onPreview(row)}>
							预览
						</ActionButton>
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

/** 报表报告 ▸ 指标库:维护指标配置(数据源/主表/分组/聚合/筛选/时间范围/合计),支持列表预览与实时预览。 */
export function BiMetricsPage() {
	const queryClient = useQueryClient();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_metric:add");
	const canEdit = useHasPerm("sys:bi_metric:edit");
	const canRemove = useHasPerm("sys:bi_metric:remove");
	const dialogs = useLedgerDialogs<MetricRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [scope, setScope] = useState<BiScope>("all");
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });

	const listQuery = useQuery({
		...biApi.metrics.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
			scope,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.metrics.all.queryOptions());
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

	const invalidate = () => queryClient.invalidateQueries(biApi.metrics.pathFilter());
	const createMutation = useMutation(
		biApi.metrics.create.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setCreateOpen(false);
				toast.success("已创建指标");
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.metrics.update.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setEditing(null);
				toast.success("已保存指标");
			},
		}),
	);
	const deleteMutation = useMutation(
		biApi.metrics.remove.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setPendingDelete(null);
				toast.success("已删除指标");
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
		const sourceIds = new Set(allRows.map((row) => row.config.dataSourceId).filter(Boolean));
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "指标总数",
				value: unavailable ?? allRows.length,
				description: "分组 + 聚合 + 变体配置",
				Icon: Crosshair,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "个",
			},
			{
				key: "enabled",
				label: "已启用",
				value: unavailable ?? enabled,
				description: "停用后不再作为新报表候选",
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
				key: "sources",
				label: "关联数据源",
				value: unavailable ?? sourceIds.size,
				description: "全部指标引用的数据源数",
				Icon: Database,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "个",
			},
		];
	}, [allRows, allQuery.isError]);

	function openCreateForm() {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openCreate();
	}

	function openEditForm(row: MetricRow) {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openEdit(row);
	}

	function changeMetricScope(next: unknown) {
		setScope(nextMetricScope(next));
		setPagination((current) => ({ ...current, pageIndex: 0 }));
	}

	const busyId = deleteMutation.isPending ? (deleteMutation.variables?.id ?? null) : null;
	const columns = buildMetricColumns({
		canEdit,
		canRemove,
		busyId,
		dataSourceNames,
		onPreview: dialogs.setViewing,
		onEdit: openEditForm,
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.metrics",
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

	const emptyText = listQuery.isError
		? "读取失败,请重试"
		: keyword.trim()
			? "没有匹配的指标"
			: scope !== "all"
				? "该可见范围下还没有指标"
				: "还没有指标，点「新增指标」开始配置";

	return (
		<PageFrame>
			<PageHeader
				title="指标库"
				description="定义数据源、主表、分组、聚合与筛选条件,配置同比 / 环比 / 占比等变体并实时预览查询结果。"
			/>

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索指标名称 / 主表名…"
				actions={
					<>
						<Select value={scope} onValueChange={changeMetricScope}>
							<SelectTrigger aria-label="指标可见范围" className="h-8 w-32 text-xs">
								<SelectValue>{metricScopeLabel(scope)}</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="end">
								{METRIC_SCOPE_OPTIONS.map((option) => (
									<SelectItem key={option.value} value={option.value}>
										{option.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button size="sm" onClick={openCreateForm}>
								<Plus className="size-3.5" />
								新增指标
							</Button>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}

			<LedgerCard
				title="指标清单"
				Icon={Crosshair}
				count={total}
				total={total}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={emptyText}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			{dialogs.formOpen ? (
				<BiMetricForm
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

			<BiMetricPreviewDialog
				metric={dialogs.viewing}
				open={dialogs.viewingOpen}
				onOpenChange={(next) => {
					if (!next) dialogs.setViewing(null);
				}}
			/>

			<ConfirmDialog
				open={dialogs.confirmOpen}
				onOpenChange={(next) => {
					if (!next && !deleteMutation.isPending) dialogs.setPendingDelete(null);
				}}
				title={dialogs.pendingDelete ? `删除指标「${dialogs.pendingDelete.name}」？` : "删除指标"}
				description="删除后引用该指标的报表与报告将无法继续查询，此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
