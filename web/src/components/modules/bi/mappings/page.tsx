import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, GitMerge, Plus, Share2, Tags } from "lucide-react";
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
import { biApi, type GroupMappingRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiShareTag, uniqueMappingTargets } from "../shared";
import { BiGroupMappingForm } from "./form";

const columnHelper = createAppColumnHelper<GroupMappingRow>();

function buildGroupMappingColumns({
	canEdit,
	canRemove,
	busyId,
	onEdit,
	onDelete,
}: {
	canEdit: boolean;
	canRemove: boolean;
	busyId: string | null;
	onEdit: (row: GroupMappingRow) => void;
	onDelete: (row: GroupMappingRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("name", {
			header: "名称",
			sortFn: "text",
			size: 180,
			cell: (ctx) => <span className="block truncate text-sm font-medium text-foreground">{ctx.getValue()}</span>,
		}),
		columnHelper.display({
			id: "ruleCount",
			header: "规则数",
			size: 88,
			cell: (ctx) => (
				<span className="block text-right text-xs tabular-nums text-muted-foreground">
					{ctx.row.original.config.length}
				</span>
			),
		}),
		columnHelper.display({
			id: "targets",
			header: "目标值预览",
			size: 280,
			cell: (ctx) => {
				const targets = uniqueMappingTargets(ctx.row.original.config);
				if (targets.length === 0) return <span className="text-xs text-muted-foreground">—</span>;
				return (
					<div className="flex flex-wrap items-center gap-1">
						{targets.slice(0, 4).map((target) => (
							<Tag key={target} variant="outline" className="max-w-36 text-xs">
								<span className="truncate">{target}</span>
							</Tag>
						))}
						{targets.length > 4 ? <span className="text-xs text-muted-foreground">等 {targets.length} 个</span> : null}
					</div>
				);
			},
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
		timeColumn<GroupMappingRow>("updatedAt", { header: "更新时间", size: 140 }),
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

/** 报表报告 ▸ 分组映射:维护源值到目标值的归并规则。 */
export function BiGroupMappingsPage() {
	const queryClient = useQueryClient();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_mapping:add");
	const canEdit = useHasPerm("sys:bi_mapping:edit");
	const canRemove = useHasPerm("sys:bi_mapping:remove");
	const dialogs = useLedgerDialogs<GroupMappingRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });

	const listQuery = useQuery({
		...biApi.groupMappings.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.groupMappings.all.queryOptions());
	const rows = listQuery.data?.rows ?? [];
	const total = listQuery.data?.total ?? 0;

	useEffect(() => {
		if (!listQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil((listQuery.data?.total ?? 0) / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data]);

	const invalidate = () => queryClient.invalidateQueries(biApi.groupMappings.pathFilter());
	const createMutation = useMutation(
		biApi.groupMappings.create.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setCreateOpen(false);
				toast.success("已创建分组映射");
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.groupMappings.update.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setEditing(null);
				toast.success("已保存分组映射");
			},
		}),
	);
	const deleteMutation = useMutation(
		biApi.groupMappings.remove.mutationOptions({
			onSuccess: async () => {
				await invalidate();
				dialogs.setPendingDelete(null);
				toast.success("已删除分组映射");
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
		const targetSet = new Set<string>();
		for (const row of allRows) {
			for (const target of uniqueMappingTargets(row.config)) targetSet.add(target);
		}
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "映射总数",
				value: unavailable ?? allRows.length,
				description: "源值到目标值的归并方案",
				Icon: GitMerge,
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
				key: "targets",
				label: "目标值数",
				value: unavailable ?? targetSet.size,
				description: "全部映射去重后的目标值",
				Icon: Tags,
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

	function openEditForm(row: GroupMappingRow) {
		createMutation.reset();
		updateMutation.reset();
		dialogs.openEdit(row);
	}

	const busyId = deleteMutation.isPending ? (deleteMutation.variables?.id ?? null) : null;
	const columns = buildGroupMappingColumns({
		canEdit,
		canRemove,
		busyId,
		onEdit: openEditForm,
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.mappings",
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
				title="分组映射"
				description="把分组字段里的原始取值归并到统一口径,例如把若干城市名映射到大区;指标引用后会按目标值汇总。"
			/>

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索映射名称 / 源值 / 目标值…"
				actions={
					<>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button size="sm" onClick={openCreateForm}>
								<Plus className="size-3.5" />
								新增分组映射
							</Button>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}

			<LedgerCard
				title="分组映射清单"
				Icon={GitMerge}
				count={total}
				total={total}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={
					listQuery.isError
						? "读取失败,请重试"
						: keyword.trim()
							? "没有匹配的分组映射"
							: "还没有分组映射,点「新增分组映射」开始配置"
				}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			{dialogs.formOpen ? (
				<BiGroupMappingForm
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
				title={dialogs.pendingDelete ? `删除分组映射「${dialogs.pendingDelete.name}」？` : "删除分组映射"}
				description="删除后引用该映射的指标将无法按此规则归并分组,此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
