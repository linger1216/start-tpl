import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { CheckCircle2, Layers, Plus, Share2, Table2 } from "lucide-react";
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
import { type BiScope, biApi, type SheetRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiShareTag, BiStatusTag } from "../shared";
import { countSheetLeafColumns, sheetHeaderDepth } from "./model";

const columnHelper = createAppColumnHelper<SheetRow>();

const SHEET_SCOPE_OPTIONS: Array<{ value: BiScope; label: string }> = [
	{ value: "all", label: "全部可见" },
	{ value: "owned", label: "我创建的" },
	{ value: "sharedByMe", label: "我分享的" },
	{ value: "sharedToMe", label: "分享给我的" },
];

function sheetScopeLabel(scope: BiScope): string {
	return SHEET_SCOPE_OPTIONS.find((option) => option.value === scope)?.label ?? "全部可见";
}

function nextSheetScope(value: unknown): BiScope {
	return SHEET_SCOPE_OPTIONS.some((option) => option.value === value) ? (value as BiScope) : "all";
}

function buildSheetColumns({
	canEdit,
	canRemove,
	canClone,
	busyId,
	onPreview,
	onEdit,
	onClone,
	onDelete,
}: {
	canEdit: boolean;
	canRemove: boolean;
	canClone: boolean;
	busyId: string | null;
	onPreview: (row: SheetRow) => void;
	onEdit: (row: SheetRow) => void;
	onClone: (row: SheetRow) => void;
	onDelete: (row: SheetRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("name", {
			header: "名称",
			sortFn: "text",
			size: 180,
			cell: (ctx) => <span className="block truncate text-sm font-medium text-foreground">{ctx.getValue()}</span>,
		}),
		columnHelper.accessor("description", {
			header: "说明",
			size: 220,
			cell: (ctx) => {
				const value = ctx.getValue()?.trim();
				return (
					<span className="block max-w-64 truncate text-xs text-muted-foreground" title={value || "未填写说明"}>
						{value || "—"}
					</span>
				);
			},
		}),
		columnHelper.display({
			id: "columnCount",
			header: "列数",
			size: 84,
			cell: (ctx) => {
				const row = ctx.row.original;
				const count = countSheetLeafColumns(row.config.columns ?? []);
				const depth = sheetHeaderDepth(row.config.columns ?? []);
				return (
					<span
						className="block text-right text-xs tabular-nums text-muted-foreground"
						title={depth > 1 ? `${depth} 级表头` : "单级表头"}
					>
						{count}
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
		timeColumn<SheetRow>("updatedAt", { header: "更新时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 220,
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
						{canClone ? (
							<ActionButton disabled={busy} onClick={() => onClone(row)}>
								复制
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

/** 报表报告 ▸ 报表:表格报表清单,进入编辑器维护多级表头列树或只读预览。 */
export function BiSheetsPage() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_sheet:add");
	const canEdit = useHasPerm("sys:bi_sheet:edit");
	const canRemove = useHasPerm("sys:bi_sheet:remove");
	const dialogs = useLedgerDialogs<SheetRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [scope, setScope] = useState<BiScope>("all");
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });

	const listQuery = useQuery({
		...biApi.sheets.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
			scope,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.sheets.all.queryOptions());
	const rows = listQuery.data?.rows ?? [];
	const total = listQuery.data?.total ?? 0;

	useEffect(() => {
		if (!listQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil((listQuery.data?.total ?? 0) / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data]);

	const invalidateSheetQueries = () => queryClient.invalidateQueries(biApi.sheets.pathFilter());
	const deleteMutation = useMutation(
		biApi.sheets.remove.mutationOptions({
			onSuccess: async () => {
				await invalidateSheetQueries();
				dialogs.setPendingDelete(null);
				toast.success("已删除报表");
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
		const multiLevel = allRows.filter((row) => sheetHeaderDepth(row.config.columns ?? []) >= 2).length;
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "报表总数",
				value: unavailable ?? allRows.length,
				description: "多级表头 + 指标 / 用户 / 公式列",
				Icon: Table2,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "张",
			},
			{
				key: "enabled",
				label: "已启用",
				value: unavailable ?? enabled,
				description: "停用后不再作为报告组件候选",
				Icon: CheckCircle2,
				tone: "bg-hue-emerald-soft text-hue-emerald-fg",
				unit: "张",
			},
			{
				key: "shared",
				label: "已共享",
				value: unavailable ?? shared,
				description: "对其他有权限用户可见",
				Icon: Share2,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "张",
			},
			{
				key: "multiLevel",
				label: "多级表头",
				value: unavailable ?? multiLevel,
				description: "含 2 级及以上表头的报表",
				Icon: Layers,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "张",
			},
		];
	}, [allRows, allQuery.isError]);

	function changeSheetScope(next: unknown) {
		setScope(nextSheetScope(next));
		setPagination((current) => ({ ...current, pageIndex: 0 }));
	}

	function openCreateSheet() {
		void navigate({ to: "/bi/sheets/$sheetId", params: { sheetId: "new" } });
	}

	function openEditSheet(row: SheetRow) {
		void navigate({ to: "/bi/sheets/$sheetId", params: { sheetId: row.id }, search: { mode: "edit" } });
	}

	function openCloneSheet(row: SheetRow) {
		void navigate({ to: "/bi/sheets/$sheetId", params: { sheetId: row.id }, search: { mode: "clone" } });
	}

	function openPreviewSheet(row: SheetRow) {
		void navigate({
			to: "/bi/sheets/$sheetId",
			params: { sheetId: row.id },
			search: { mode: "preview" },
		});
	}

	const busyId = deleteMutation.isPending ? (deleteMutation.variables?.id ?? null) : null;
	const columns = buildSheetColumns({
		canEdit,
		canRemove,
		canClone: canAdd,
		busyId,
		onPreview: openPreviewSheet,
		onEdit: openEditSheet,
		onClone: openCloneSheet,
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.sheets",
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const emptyText = listQuery.isError
		? "读取失败，请重试"
		: keyword.trim()
			? "没有匹配的报表"
			: scope !== "all"
				? "该可见范围下还没有报表"
				: "还没有报表，点「新增报表」开始配置";

	return (
		<PageFrame>
			<PageHeader
				title="报表"
				description="由多个指标列拼成分析报表，支持多级表头、分组维度、用户数据、公式列与合计行，并可导出 Excel。"
			/>

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索报表名称 / 说明…"
				actions={
					<>
						<Select value={scope} onValueChange={changeSheetScope}>
							<SelectTrigger aria-label="报表可见范围" className="h-8 w-32 text-xs">
								<SelectValue>{sheetScopeLabel(scope)}</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="end">
								{SHEET_SCOPE_OPTIONS.map((option) => (
									<SelectItem key={option.value} value={option.value}>
										{option.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button type="button" size="sm" onClick={openCreateSheet}>
								<Plus className="size-3.5" />
								新增报表
							</Button>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}

			<LedgerCard
				title="报表清单"
				Icon={Table2}
				count={total}
				total={total}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={emptyText}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			<ConfirmDialog
				open={dialogs.confirmOpen}
				onOpenChange={(next) => {
					if (!next && !deleteMutation.isPending) dialogs.setPendingDelete(null);
				}}
				title={dialogs.pendingDelete ? `删除报表「${dialogs.pendingDelete.name}」？` : "删除报表"}
				description="删除后引用该报表的报告将无法继续渲染，此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
