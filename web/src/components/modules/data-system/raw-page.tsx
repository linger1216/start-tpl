import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Columns3, Plus, RefreshCw, Rows3, Table2, Upload } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { DeleteImpactDialog } from "#/components/modules/shared/delete-impact-dialog";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { ExcelExportButton } from "#/components/modules/shared/excel-actions";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards } from "#/components/modules/shared/stat-cards";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Spinner } from "#/components/ui/spinner";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { type DataSource, dataApi, type RawArchive, type RawRecordRow } from "#/lib/api/data-system";
import { toApiError, toastApiError } from "#/lib/api/error";
import { createAppColumnHelper } from "#/lib/table";
import { ArrayCellValue } from "./array-cell";
import { DataEditorDialog } from "./editor-kit";
import { RawImportDialog } from "./raw-import-dialog";
import { DataReferenceCard } from "./reference-card";

/**
 * 原始数据 —— **一个数据源一个页签**,页签按数据源动态生成。
 *
 * 页签内的表格是数据源有效列的直接投影:表头用 Excel 表头名(cells 的键是业务键),
 * 关键字在整行 cells 里匹配。增删改查与 Excel 导入都挂在当前页签的数据源上。
 */

/** 入档结果的显示口径:状态只回答「在不在档案里」,原因在悬停里。 */
const ARCHIVE_LABELS: Record<string, string> = {
	done: "已入档",
	partial: "部分入档",
	skipped: "未入档",
	failed: "出错",
	pending: "未处理",
};

const ARCHIVE_CLASSES: Record<string, string> = {
	done: "bg-hue-teal-soft text-hue-teal-fg",
	partial: "bg-hue-amber-soft text-hue-amber-fg",
	skipped: "bg-muted text-muted-foreground",
	failed: "bg-destructive/10 text-destructive",
	pending: "border-dashed border-border-strong text-muted-foreground",
};

function ArchiveBadge({ archive }: { archive?: RawArchive }) {
	const status = archive?.status || "pending";
	const label = ARCHIVE_LABELS[status] ?? status;
	return (
		<span title={archive?.message || label}>
			<Tag variant="outline" className={ARCHIVE_CLASSES[status] ?? ARCHIVE_CLASSES.pending}>
				{label}
			</Tag>
		</span>
	);
}

export function DataRawPage({ initialSourceId }: { initialSourceId?: string }) {
	const sources = useQuery(dataApi.sources.options.queryOptions());
	const rows = sources.data ?? [];
	const [activeId, setActiveId] = useState(initialSourceId ?? "");

	// 数据源刷新后,若当前页签不在了(被删/改名),退到第一个。
	const currentId = rows.some((row) => row.id === activeId) ? activeId : (rows[0]?.id ?? "");

	return (
		<PageFrame>
			<PageHeader title="原始数据" description="按数据源查看、编辑和导入原始行；每个页签对应一个数据源。" />
			{sources.isError ? <Alert variant="danger">{toApiError(sources.error).message}</Alert> : null}
			{sources.isPending ? <Spinner className="size-4" /> : null}
			{!sources.isPending && rows.length === 0 ? (
				<p className="text-sm text-muted-foreground">还没有数据源 —— 先到「数据源」里配置一个 Excel 数据源。</p>
			) : null}
			{rows.length > 0 ? (
				<Tabs value={currentId} onValueChange={(value) => setActiveId(String(value))}>
					<TabsList className="flex-wrap">
						{rows.map((source) => (
							<TabsTrigger key={source.id} value={source.id}>
								{source.name}
							</TabsTrigger>
						))}
					</TabsList>
					{rows.map((source) => (
						<TabsContent key={source.id} value={source.id}>
							<RawTab source={source} active={source.id === currentId} />
						</TabsContent>
					))}
				</Tabs>
			) : null}
		</PageFrame>
	);
}

function RawTab({ source, active }: { source: DataSource; active: boolean }) {
	const client = useQueryClient();
	const canAdd = useHasPerm("sys:data_raw:add");
	const canEdit = useHasPerm("sys:data_raw:edit");
	const canRemove = useHasPerm("sys:data_raw:remove");
	const canImport = useHasPerm("sys:data_raw:import");
	const canSync = useHasPerm("sys:data_source:sync");
	const defaultPageSize = usePageSize();
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [keyword, setKeyword] = useState("");
	const [form, setForm] = useState<{ id?: string } | null>(null);
	const [viewing, setViewing] = useState<RawRecordRow | null>(null);
	const [deleting, setDeleting] = useState<RawRecordRow | null>(null);
	const [importing, setImporting] = useState(false);
	const impactQuery = useQuery({
		...dataApi.deleteImpact.queryOptions("data_raw", deleting ? [deleting.id] : []),
		enabled: Boolean(deleting),
	});

	const list = useQuery({
		...dataApi.rawRecords.list.queryOptions({
			sourceId: source.id,
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
			keyword: keyword.trim(),
		}),
		enabled: active,
		placeholderData: keepPreviousData,
	});
	const details = useQuery({ ...dataApi.rawRecords.detail.queryOptions(form?.id ?? ""), enabled: Boolean(form?.id) });
	const tableRows = list.data?.rows ?? [];
	const total = list.data?.total ?? 0;
	const invalidate = () => client.invalidateQueries({ queryKey: dataApi.rawRecords.queryKey });
	const requestSync = useMutation({
		...dataApi.syncRuns.request.mutationOptions(),
		onSuccess: () => {
			toast.success("已加入同步队列，稍后刷新查看结果。");
			void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const requesting = requestSync.isPending;
	const save = useMutation({
		...dataApi.rawRecords.save.mutationOptions(),
		onSuccess: async () => {
			setForm(null);
			await invalidate();
			toast.success("已保存");
		},
	});
	const remove = useMutation({
		...dataApi.rawRecords.remove.mutationOptions(),
		onSuccess: async () => {
			setDeleting(null);
			if (tableRows.length === 1 && pagination.pageIndex > 0) {
				setPagination((prev) => ({ ...prev, pageIndex: prev.pageIndex - 1 }));
			}
			await invalidate();
			toast.success("已删除");
		},
		onError: toastApiError,
	});

	// 导出列就是数据源的有效列 —— 与屏幕上同序,不额外加"行号"这类派生列。
	const excelColumns = source.config.fields.map((field) => ({ key: field.key, label: field.label, width: 20 }));
	const excelRows = (rows: RawRecordRow[]) =>
		rows.map((row) => Object.fromEntries(source.config.fields.map((field) => [field.key, row.cells[field.key] ?? ""])));

	const col = createAppColumnHelper<RawRecordRow>();
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns: [
			...source.config.fields.map((field) =>
				col.display({
					id: field.key,
					header: field.label,
					cell: ({ row }) => <ArrayCellValue value={row.original.cells[field.key] ?? ""} />,
				}),
			),
			col.display({
				id: "actions",
				header: "操作",
				cell: ({ row }) => (
					<div className="flex items-center gap-3">
						<ActionButton onClick={() => setViewing(row.original)}>详情</ActionButton>
						{canEdit ? <ActionButton onClick={() => setForm({ id: row.original.id })}>编辑</ActionButton> : null}
						{canRemove ? (
							<ActionButton tone="danger" onClick={() => setDeleting(row.original)}>
								删除
							</ActionButton>
						) : null}
					</div>
				),
			}),
		],
		data: tableRows,
		getRowId: (row) => row.id,
		prefKey: `data-raw-${source.id}`,
		manualPagination: true,
		rowCount: total,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const editing = form?.id ? (details.data ?? null) : null;

	return (
		<div className="space-y-3 pt-3">
			<StatCards
				items={[
					{
						key: "total",
						label: "原始记录",
						value: list.isError ? "—" : total,
						Icon: Rows3,
						tone: "bg-hue-blue-soft text-hue-blue-fg",
						unit: "行",
					},
					{
						key: "columns",
						label: "有效列",
						value: source.config.fields.length,
						Icon: Columns3,
						tone: "bg-hue-teal-soft text-hue-teal-fg",
						unit: "列",
					},
					{
						key: "page",
						label: "本页记录",
						value: list.isError ? "—" : tableRows.length,
						Icon: Table2,
						tone: "bg-hue-amber-soft text-hue-amber-fg",
						unit: "行",
					},
				]}
			/>
			<div className="flex flex-wrap items-center justify-between gap-2">
				<p className="text-xs text-muted-foreground">
					{source.sourceType === "excel"
						? `工作表 ${source.config.excel?.sheet} · 表头第 ${source.config.excel?.headerRow} 行 · 数据从第 ${source.config.excel?.dataStartRow} 行起`
						: source.sourceType === "http"
							? `接口 ${source.config.http?.url ?? ""}${source.config.http?.rowsPath ? ` · 数据路径 ${source.config.http.rowsPath}` : ""}`
							: `数据库表 ${source.config.database?.name ?? ""}.${source.config.database?.table ?? ""}`}
				</p>
				<div className="flex items-center gap-2">
					{source.sourceType === "excel" && canImport ? (
						<Button variant="outline" size="sm" onClick={() => setImporting(true)}>
							<Upload className="size-3.5" /> 导入数据
						</Button>
					) : null}
					{source.sourceType !== "excel" && canSync ? (
						<Button variant="outline" size="sm" disabled={requesting} onClick={() => requestSync.mutate(source.id)}>
							<RefreshCw className="size-3.5" /> {requesting ? "同步中…" : "同步"}
						</Button>
					) : null}
					{canAdd ? (
						<Button size="sm" onClick={() => setForm({})}>
							<Plus className="size-3.5" /> 新增行
						</Button>
					) : null}
				</div>
			</div>
			<LedgerToolbar
				search={keyword}
				searchPlaceholder="在整行里搜索"
				onSearchChange={(next) => {
					setKeyword(next);
					table.setPageIndex(0);
				}}
				actions={
					<>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<ExcelExportButton
							columns={excelColumns}
							rows={excelRows(tableRows)}
							total={total}
							fileName={`${source.name}-原始数据`}
							loadRows={async () =>
								excelRows(
									await client.fetchQuery(
										dataApi.rawRecords.all.queryOptions({ sourceId: source.id, keyword: keyword.trim() }),
									),
								)
							}
						/>
					</>
				}
			/>
			{list.isError ? <Alert variant="danger">{toApiError(list.error).message}</Alert> : null}
			<LedgerCard
				title={source.name}
				Icon={Table2}
				count={total}
				total={total}
				busy={list.isFetching}
				showSkeleton={list.isPending}
				emptyText={
					list.isError
						? "读取失败"
						: source.sourceType === "excel"
							? "还没有原始数据 —— 导入数据或新增一行"
							: "还没有原始数据 —— 点「同步」从数据源拉取"
				}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			{form && (!form.id || editing) ? (
				<RawRecordEditor
					key={form.id ?? "new"}
					source={source}
					initial={editing}
					pending={save.isPending}
					error={save.isError ? toApiError(save.error).message : null}
					onCancel={() => setForm(null)}
					onSave={(input) => save.mutate({ id: form.id, input })}
				/>
			) : null}
			{viewing ? (
				<DetailDialog
					open
					title="原始数据详情"
					onOpenChange={(open) => {
						if (!open) setViewing(null);
					}}
					onEdit={canEdit ? () => setForm({ id: viewing.id }) : undefined}
				>
					<DataReferenceCard target="data_raw" id={viewing.id} />
					<DetailRow label="入档结果">
						{viewing.archive ? (
							<div className="flex flex-wrap items-center gap-2">
								<ArchiveBadge archive={viewing.archive} />
								{viewing.archive.at ? (
									<span className="font-mono text-xs text-muted-foreground">{viewing.archive.at}</span>
								) : null}
								{viewing.archive.reason ? (
									<span className="font-mono text-xs text-muted-foreground">{viewing.archive.reason}</span>
								) : null}
								{viewing.archive.message ? (
									<span className="text-xs text-muted-foreground">{viewing.archive.message}</span>
								) : null}
							</div>
						) : (
							<span className="text-xs text-muted-foreground">未处理</span>
						)}
					</DetailRow>
					<div>
						{source.config.fields.map((field) => (
							<DetailRow key={field.key} label={field.label}>
								<span className="wrap-break-word">
									{viewing.cells[field.key] ? (
										<ArrayCellValue value={viewing.cells[field.key]} limit={Number.MAX_SAFE_INTEGER} />
									) : (
										"—"
									)}
								</span>
							</DetailRow>
						))}
					</div>
				</DetailDialog>
			) : null}
			<DeleteImpactDialog
				open={Boolean(deleting)}
				onOpenChange={(open) => {
					if (!open && !remove.isPending) setDeleting(null);
				}}
				title="删除这条原始数据？"
				impact={impactQuery.data}
				loading={impactQuery.isPending}
				error={impactQuery.isError ? toApiError(impactQuery.error).message : null}
				onRetry={() => void impactQuery.refetch()}
				pending={remove.isPending}
				onConfirm={({ force, choice }) => {
					if (deleting) remove.mutate({ id: deleting.id, force, choice });
				}}
			/>
			{importing ? (
				<RawImportDialog source={source} onClose={() => setImporting(false)} onDone={() => void invalidate()} />
			) : null}
		</div>
	);
}

function RawRecordEditor({
	source,
	initial,
	onSave,
	...dialog
}: {
	source: DataSource;
	initial: RawRecordRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSave: (input: { sourceId: string; cells: Record<string, string> }) => void;
}) {
	const [cells, setCells] = useState<Record<string, string>>(() => {
		const draft: Record<string, string> = {};
		for (const field of source.config.fields) draft[field.key] = initial?.cells[field.key] ?? "";
		return draft;
	});

	function saveRecord() {
		onSave({ sourceId: source.id, cells });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑原始数据" : "新增原始数据"}
			description={`按「${source.name}」的有效列逐格填写，全部按原始文本保存。`}
			onSubmit={saveRecord}
		>
			{/* 一列一字段的窄行会把 20 多列拉成两屏;两列网格让整张表一次看完。
			    业务键退到悬停提示 —— 填值时用不到,摆出来只是噪音。 */}
			<div className="grid gap-x-5 gap-y-4 sm:grid-cols-2">
				{source.config.fields.map((field, index) => (
					<div key={field.key} className="min-w-0 space-y-1.5" title={field.key}>
						<Label htmlFor={`raw-cell-${field.key}`} className="block truncate text-xs leading-4 text-muted-foreground">
							{field.label}
						</Label>
						<Input
							id={`raw-cell-${field.key}`}
							autoFocus={index === 0}
							value={cells[field.key] ?? ""}
							onChange={(event) => setCells((prev) => ({ ...prev, [field.key]: event.target.value }))}
						/>
					</div>
				))}
			</div>
		</DataEditorDialog>
	);
}
