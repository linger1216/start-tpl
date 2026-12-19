import { keepPreviousData, useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { Columns3, Plus, RefreshCw, Rows3, Table2, Upload, X } from "lucide-react";
import { type CSSProperties, useEffect, useState } from "react";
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
import { Skeleton } from "#/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useHasPerm } from "#/hooks/use-perms";
import { type DataSource, dataApi, previewApi, type RawArchive, type RawRecordRow } from "#/lib/api/data-system";
import { toApiError, toastApiError } from "#/lib/api/error";
import { newId } from "#/lib/ids";
import { createAppColumnHelper } from "#/lib/table";
import { stableIndex, TAG_HUE_TOKENS } from "#/lib/tag-color";
import { ArrayCellValue, arrayItemText, parseArrayCell } from "./array-cell";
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
			{sources.isPending ? (
				<div className="grid gap-4">
					<div className="flex gap-2">
						<Skeleton className="h-8 w-24 rounded-md" />
						<Skeleton className="h-8 w-28 rounded-md" />
						<Skeleton className="h-8 w-20 rounded-md" />
					</div>
					<Skeleton className="h-72 w-full rounded-card" />
				</div>
			) : null}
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
	// 数据源字段没有单独的类型元数据；当前页与服务端样例里出现过的 JSON 数组列，都按标签编辑。
	// 样例扫描前 200 行，跨页的数组列不会再退化成普通文本输入。
	const fieldSamples = useQueries({
		queries: source.config.fields.map((field) => ({
			...previewApi.fieldValues.queryOptions(source.id, field.key, 5),
			enabled: active && Boolean(source.id),
		})),
	});
	const arrayFields = new Set<string>();
	source.config.fields.forEach((field, index) => {
		if ((fieldSamples[index]?.data?.values ?? []).some((value) => parseArrayCell(value))) {
			arrayFields.add(field.key);
		}
	});
	for (const row of tableRows) {
		for (const field of source.config.fields) {
			if (parseArrayCell(row.cells[field.key] ?? "")) arrayFields.add(field.key);
		}
	}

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
					arrayFields={arrayFields}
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
					onEdit={
						canEdit
							? () => {
									setViewing(null);
									setForm({ id: viewing.id });
								}
							: undefined
					}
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

type RawArrayItem = { id: string; value: unknown };
type RawArrayScalarKind = "number" | "boolean" | "string";
type RawCellDraft =
	| { kind: "text"; value: string }
	| { kind: "array"; items: RawArrayItem[]; scalarKind?: RawArrayScalarKind };

/** 数组里全是同一种标量时保留元素类型;混合或全是对象时返回 undefined。 */
function rawArrayScalarKind(items: RawArrayItem[]): RawArrayScalarKind | undefined {
	const scalars = items.map((item) => item.value).filter((value) => value !== null);
	if (scalars.length === 0) return undefined;
	if (scalars.every((value) => typeof value === "number")) return "number";
	if (scalars.every((value) => typeof value === "boolean")) return "boolean";
	if (scalars.every((value) => typeof value === "string")) return "string";
	return undefined;
}

/** 新加的数组项:沿用原数组的标量类型,删空后也按初始类型推断,避免数字 / 布尔数组变成字符串。 */
function coerceRawArrayItem(items: RawArrayItem[], text: string, fallback?: RawArrayScalarKind): unknown {
	const scalarKind = rawArrayScalarKind(items) ?? fallback;
	if (scalarKind === "number") {
		const number = Number(text);
		if (Number.isFinite(number)) return number;
	}
	if (scalarKind === "boolean") {
		if (text === "true" || text === "是") return true;
		if (text === "false" || text === "否") return false;
	}
	return text;
}

/** 原始文本里的数组按标签维护;已存在的对象 / 数字元素保持原值,不被重新编码成字符串。 */
function RawArrayField({
	id,
	items,
	scalarKind,
	onChange,
}: {
	id: string;
	items: RawArrayItem[];
	scalarKind?: RawArrayScalarKind;
	onChange: (items: RawArrayItem[]) => void;
}) {
	const [draft, setDraft] = useState("");
	const [armedIndex, setArmedIndex] = useState<number | null>(null);

	function commitDraft() {
		setArmedIndex(null);
		const text = draft.trim();
		if (!text) {
			setDraft("");
			return;
		}
		onChange([...items, { id: newId(), value: coerceRawArrayItem(items, text, scalarKind) }]);
		setDraft("");
	}

	function removeAt(index: number) {
		setArmedIndex(null);
		onChange(items.filter((_, itemIndex) => itemIndex !== index));
	}

	return (
		<div className="ux u029 u029-compact min-w-0">
			{items.map((item, index) => {
				const text = arrayItemText(item.value);
				return (
					<span
						key={item.id}
						className={`u029-tag max-w-full ${armedIndex === index ? "is-armed" : ""}`}
						style={
							{
								"--c": TAG_HUE_TOKENS[stableIndex(text, TAG_HUE_TOKENS.length)],
							} as CSSProperties
						}
						title={text}
					>
						<span className="min-w-0 truncate">{text}</span>
						<button
							type="button"
							className="u029-tag-remove"
							onMouseDown={(event) => event.preventDefault()}
							onClick={() => removeAt(index)}
							aria-label={`删除 ${text}`}
							title="删除"
						>
							<X className="size-3" />
						</button>
					</span>
				);
			})}
			<input
				id={id}
				className="u029-input"
				value={draft}
				onChange={(event) => {
					setDraft(event.target.value);
					setArmedIndex(null);
				}}
				onKeyDown={(event) => {
					if (event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229) return;
					if (event.key === "Enter") {
						event.preventDefault();
						commitDraft();
						return;
					}
					if (event.key === "Backspace" && draft === "" && items.length > 0) {
						event.preventDefault();
						if (armedIndex !== null) removeAt(armedIndex);
						else setArmedIndex(items.length - 1);
					}
				}}
				onBlur={() => {
					setArmedIndex(null);
					commitDraft();
				}}
				placeholder={items.length === 0 ? "输入后回车添加" : ""}
				aria-label="输入后回车添加数组项"
			/>
			<span className="u029-count" title={`共 ${items.length} 项`}>
				{items.length} 项
			</span>
		</div>
	);
}

function RawRecordEditor({
	source,
	arrayFields,
	initial,
	onSave,
	...dialog
}: {
	source: DataSource;
	arrayFields: Set<string>;
	initial: RawRecordRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSave: (input: { sourceId: string; cells: Record<string, string> }) => void;
}) {
	const [drafts, setDrafts] = useState<Record<string, RawCellDraft>>(() => {
		const next: Record<string, RawCellDraft> = {};
		for (const field of source.config.fields) {
			const raw = initial?.cells[field.key] ?? "";
			const parsed = initial ? parseArrayCell(raw) : null;
			// 已知数组列的空单元格也按数组维护；混合列里的普通文本仍保持文本。
			const items = parsed ?? (arrayFields.has(field.key) && (!initial || raw.trim() === "") ? [] : null);
			const draftItems = items?.map((value) => ({ id: newId(), value }));
			next[field.key] = draftItems
				? { kind: "array", items: draftItems, scalarKind: rawArrayScalarKind(draftItems) }
				: { kind: "text", value: raw };
		}
		return next;
	});

	// 样例异步到达后，已打开的弹窗也要把仍为空文本的已知数组列切到标签编辑。
	useEffect(() => {
		setDrafts((previous) => {
			let changed = false;
			const next = { ...previous };
			for (const field of source.config.fields) {
				const draft = next[field.key];
				if (!arrayFields.has(field.key) || draft?.kind !== "text" || draft.value !== "") continue;
				if (initial && (initial.cells[field.key] ?? "") !== "") continue;
				next[field.key] = { kind: "array", items: [], scalarKind: "string" };
				changed = true;
			}
			return changed ? next : previous;
		});
	}, [arrayFields, source.config.fields, initial]);

	function saveRecord() {
		const cells: Record<string, string> = {};
		for (const field of source.config.fields) {
			const draft = drafts[field.key] ?? { kind: "text" as const, value: "" };
			cells[field.key] = draft.kind === "array" ? JSON.stringify(draft.items.map((item) => item.value)) : draft.value;
		}
		onSave({ sourceId: source.id, cells });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑原始数据" : "新增原始数据"}
			description={`按「${source.name}」的有效列逐格填写；数组字段用标签维护，其余按原始文本保存。`}
			onSubmit={saveRecord}
		>
			{/* 一列一字段的窄行会把 20 多列拉成两屏;两列网格让整张表一次看完。
			    业务键退到悬停提示 —— 填值时用不到,摆出来只是噪音。 */}
			<div className="grid gap-x-5 gap-y-4 sm:grid-cols-2">
				{source.config.fields.map((field, index) => {
					const draft = drafts[field.key] ?? { kind: "text" as const, value: "" };
					return (
						<div key={field.key} className="min-w-0 space-y-1.5" title={field.key}>
							<Label
								htmlFor={`raw-cell-${field.key}`}
								className="block truncate text-xs leading-4 text-muted-foreground"
							>
								{field.label}
							</Label>
							{draft.kind === "array" ? (
								<RawArrayField
									id={`raw-cell-${field.key}`}
									items={draft.items}
									scalarKind={draft.scalarKind}
									onChange={(items) =>
										setDrafts((prev) => ({
											...prev,
											[field.key]: { kind: "array", items, scalarKind: draft.scalarKind },
										}))
									}
								/>
							) : (
								<Input
									id={`raw-cell-${field.key}`}
									autoFocus={index === 0}
									value={draft.value}
									onChange={(event) =>
										setDrafts((prev) => ({
											...prev,
											[field.key]: { kind: "text", value: event.target.value },
										}))
									}
								/>
							)}
						</div>
					);
				})}
			</div>
		</DataEditorDialog>
	);
}
