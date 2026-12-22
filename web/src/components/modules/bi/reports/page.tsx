import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { CheckCircle2, FileText, LayoutGrid, Plus, Share2 } from "lucide-react";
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
import { type BiScope, biApi, type ReportRow } from "#/lib/api/bi";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { BiShareTag, BiStatusTag } from "../shared";
import { reportCanvasLabel, reportComponentCount, sumReportComponentCount } from "./model";

const columnHelper = createAppColumnHelper<ReportRow>();

const REPORT_SCOPE_OPTIONS: Array<{ value: BiScope; label: string }> = [
	{ value: "all", label: "全部可见" },
	{ value: "owned", label: "我创建的" },
	{ value: "sharedByMe", label: "我分享的" },
	{ value: "sharedToMe", label: "分享给我的" },
];

function reportScopeLabel(scope: BiScope): string {
	return REPORT_SCOPE_OPTIONS.find((option) => option.value === scope)?.label ?? "全部可见";
}

function nextReportScope(value: unknown): BiScope {
	return REPORT_SCOPE_OPTIONS.some((option) => option.value === value) ? (value as BiScope) : "all";
}

function buildReportColumns({
	canEdit,
	canClone,
	canRemove,
	busyId,
	onPreview,
	onEdit,
	onClone,
	onDelete,
}: {
	canEdit: boolean;
	canClone: boolean;
	canRemove: boolean;
	busyId: string | null;
	onPreview: (row: ReportRow) => void;
	onEdit: (row: ReportRow) => void;
	onClone: (row: ReportRow) => void;
	onDelete: (row: ReportRow) => void;
}) {
	return columnHelper.columns([
		columnHelper.accessor("name", {
			header: "名称",
			sortFn: "text",
			size: 170,
			cell: (ctx) => <span className="block truncate text-sm font-medium text-foreground">{ctx.getValue()}</span>,
		}),
		columnHelper.accessor("description", {
			header: "说明",
			size: 200,
			cell: (ctx) => {
				const value = ctx.getValue()?.trim();
				return (
					<span className="block max-w-60 truncate text-xs text-muted-foreground" title={value || "未填写说明"}>
						{value || "—"}
					</span>
				);
			},
		}),
		columnHelper.display({
			id: "componentCount",
			header: "组件数",
			size: 80,
			cell: (ctx) => {
				const count = reportComponentCount(ctx.row.original);
				return (
					<span className="block text-right text-xs tabular-nums text-muted-foreground" title={`${count} 个组件`}>
						{count}
					</span>
				);
			},
		}),
		columnHelper.display({
			id: "canvas",
			header: "画布类型",
			size: 92,
			cell: (ctx) => (
				<span className="text-xs text-muted-foreground">{reportCanvasLabel(ctx.row.original.config?.canvas)}</span>
			),
		}),
		columnHelper.accessor("share", {
			header: "共享",
			size: 92,
			cell: (ctx) => <BiShareTag share={ctx.getValue()} />,
		}),
		columnHelper.accessor("status", {
			header: "状态",
			size: 84,
			cell: (ctx) => <BiStatusTag value={ctx.getValue()} />,
		}),
		columnHelper.accessor("createdByName", {
			header: "归属人",
			size: 104,
			cell: (ctx) => (
				<span className="text-xs text-muted-foreground">
					<TextCell value={ctx.getValue()} />
				</span>
			),
		}),
		timeColumn<ReportRow>("updatedAt", { header: "更新时间", size: 140 }),
		columnHelper.display({
			id: "__actions",
			header: "操作",
			enableHiding: false,
			size: 196,
			cell: (ctx) => {
				const row = ctx.row.original;
				const busy = busyId === row.id;
				const editable = canEdit && row.canManage;
				const cloneable = canClone && row.canManage;
				const removable = canRemove && row.canManage;
				return (
					<div className="flex items-center gap-3">
						{editable ? (
							<ActionButton disabled={busy} onClick={() => onEdit(row)}>
								编辑
							</ActionButton>
						) : null}
						<ActionButton disabled={busy} onClick={() => onPreview(row)}>
							预览
						</ActionButton>
						{cloneable ? (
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

/** 报表报告 ▸ 报告:画布报告清单，进入编辑器拖拽组件或只读预览。 */
export function BiReportsPage() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const defaultPageSize = usePageSize();
	const canAdd = useHasPerm("sys:bi_report:add");
	const canEdit = useHasPerm("sys:bi_report:edit");
	const canRemove = useHasPerm("sys:bi_report:remove");
	const canClone = useHasPerm("sys:bi_report:clone");
	const dialogs = useLedgerDialogs<ReportRow>();

	const [keyword, setKeyword] = useState("");
	const deferredKeyword = useDeferredValue(keyword.trim());
	const [scope, setScope] = useState<BiScope>("all");
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });

	const listQuery = useQuery({
		...biApi.reports.list.queryOptions({
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: deferredKeyword,
			scope,
		}),
		placeholderData: keepPreviousData,
	});
	const allQuery = useQuery(biApi.reports.all.queryOptions());
	const rows = listQuery.data?.rows ?? [];
	const total = listQuery.data?.total ?? 0;

	useEffect(() => {
		if (!listQuery.data) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil((listQuery.data?.total ?? 0) / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data]);

	const invalidateReportQueries = () => queryClient.invalidateQueries(biApi.reports.pathFilter());
	const deleteMutation = useMutation(
		biApi.reports.remove.mutationOptions({
			onSuccess: async () => {
				await invalidateReportQueries();
				dialogs.setPendingDelete(null);
				toast.success("已删除报告");
			},
			onError: (error) => {
				dialogs.setPendingDelete(null);
				toastApiError(error);
			},
		}),
	);
	const cloneMutation = useMutation(
		biApi.reports.clone.mutationOptions({
			onSuccess: async (created) => {
				await invalidateReportQueries();
				toast.success(`已复制为「${created.name}」`);
			},
			onError: (error) => toastApiError(error),
		}),
	);

	const allRows = allQuery.data ?? [];
	const stats: StatItem[] = useMemo(() => {
		const enabled = allRows.filter((row) => row.status === 1).length;
		const shared = allRows.filter((row) => row.share === 1).length;
		const componentTotal = sumReportComponentCount(allRows);
		const unavailable = allQuery.isError ? "—" : null;
		return [
			{
				key: "total",
				label: "报告总数",
				value: unavailable ?? allRows.length,
				description: "画布报告总数",
				Icon: FileText,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "份",
			},
			{
				key: "enabled",
				label: "已启用",
				value: unavailable ?? enabled,
				description: "启用后可正常查看与预览",
				Icon: CheckCircle2,
				tone: "bg-hue-emerald-soft text-hue-emerald-fg",
				unit: "份",
			},
			{
				key: "shared",
				label: "已共享",
				value: unavailable ?? shared,
				description: "对其他有权限用户可见",
				Icon: Share2,
				tone: "bg-hue-violet-soft text-hue-violet-fg",
				unit: "份",
			},
			{
				key: "components",
				label: "组件总数",
				value: unavailable ?? componentTotal,
				description: "图表 / 指标卡 / 文本等组件",
				Icon: LayoutGrid,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "个",
			},
		];
	}, [allRows, allQuery.isError]);

	function changeReportScope(next: unknown) {
		setScope(nextReportScope(next));
		setPagination((current) => ({ ...current, pageIndex: 0 }));
	}

	function openCreateReport() {
		void navigate({ to: "/bi/reports/$reportId", params: { reportId: "new" }, search: { mode: "edit" } });
	}

	function openEditReport(row: ReportRow) {
		void navigate({ to: "/bi/reports/$reportId", params: { reportId: row.id }, search: { mode: "edit" } });
	}

	function openPreviewReport(row: ReportRow) {
		void navigate({
			to: "/bi/reports/$reportId",
			params: { reportId: row.id },
			search: { mode: "preview" },
		});
	}

	const busyId = deleteMutation.isPending
		? (deleteMutation.variables?.id ?? null)
		: cloneMutation.isPending
			? (cloneMutation.variables?.id ?? null)
			: null;
	const columns = buildReportColumns({
		canEdit,
		canClone,
		canRemove,
		busyId,
		onPreview: openPreviewReport,
		onEdit: openEditReport,
		onClone: (row) => cloneMutation.mutate({ id: row.id }),
		onDelete: dialogs.setPendingDelete,
	});
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: rows,
		getRowId: (row) => row.id,
		prefKey: "bi.reports",
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const emptyText = listQuery.isError
		? "读取失败，请重试"
		: keyword.trim()
			? "没有匹配的报告"
			: scope !== "all"
				? "该可见范围下还没有报告"
				: "还没有报告，点「新增报告」开始搭建画布";

	return (
		<PageFrame>
			<PageHeader title="报告" description="在画布上拖拽组合图表、指标卡、文本与报表，生成可分享的可视化报告。" />

			{allQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(next) => {
					setKeyword(next);
					setPagination((current) => ({ ...current, pageIndex: 0 }));
				}}
				searchPlaceholder="搜索报告名称 / 说明…"
				actions={
					<>
						<Select value={scope} onValueChange={changeReportScope}>
							<SelectTrigger aria-label="报告可见范围" className="h-8 w-32 text-xs">
								<SelectValue>{reportScopeLabel(scope)}</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="end">
								{REPORT_SCOPE_OPTIONS.map((option) => (
									<SelectItem key={option.value} value={option.value}>
										{option.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
						{canAdd ? (
							<Button type="button" size="sm" onClick={openCreateReport}>
								<Plus className="size-3.5" />
								新增报告
							</Button>
						) : null}
					</>
				}
			/>

			{listQuery.isError ? <Alert variant="danger">{toApiError(listQuery.error).message}</Alert> : null}

			<LedgerCard
				title="报告清单"
				Icon={FileText}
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
				title={dialogs.pendingDelete ? `删除报告「${dialogs.pendingDelete.name}」？` : "删除报告"}
				description="删除后报告内的画布与组件配置将一并移除，此操作不可撤销。"
				isPending={deleteMutation.isPending}
				onConfirm={() => {
					if (dialogs.pendingDelete) deleteMutation.mutate({ id: dialogs.pendingDelete.id });
				}}
			/>
		</PageFrame>
	);
}
