import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ArrowLeft, Copy, Download, MoreHorizontal, PanelLeft, PanelRight, Plus, Save, Trash2 } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { Input } from "#/components/ui/input";
import { Skeleton } from "#/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { biApi, type MetricRow, type SheetInput, type SheetRow, type TimeRange } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { cn } from "#/lib/utils";
import { defaultBiTimeRange as defaultSheetTimeRange } from "../shared/model";
import { exportSheetExcel } from "./excel";
import { MetricLibraryPanel } from "./metric-library-panel";
import {
	collectLeafColumns,
	countLeaves,
	createEditableSheet,
	type EditableSheet,
	findColumn,
	isGroupColumn,
	normalizeSheetConfig,
	serializeSheetConfig,
} from "./model";
import { RightPropsPanel } from "./right-props-panel";
import { SheetCanvas } from "./sheet-canvas";
import { SheetPreviewView } from "./sheet-preview-view";
import { SheetTimeSearch } from "./sheet-time-search";
import { buildSheetPreviewSpecs } from "./sheet-view";
import { useSheetState } from "./use-sheet-state";

export type SheetEditorMode = "edit" | "preview" | "clone";
type ActiveEditorMode = "create" | "edit" | "preview" | "clone";

function stableNormalize(value: unknown): unknown {
	if (Array.isArray(value)) return value.map(stableNormalize);
	if (value && typeof value === "object") {
		const source = value as Record<string, unknown>;
		const result: Record<string, unknown> = {};
		for (const key of Object.keys(source).sort()) {
			const entry = source[key];
			if (entry !== undefined) result[key] = stableNormalize(entry);
		}
		return result;
	}
	return value;
}

function snapshotEditableSheet(sheet: EditableSheet): string {
	return JSON.stringify(
		stableNormalize({
			name: sheet.name,
			description: sheet.description,
			share: sheet.share,
			status: sheet.status,
			config: sheet.config,
		}),
	);
}

/** 报表编辑 / 预览页:`sheetId === "new"` 为新建;已有 id 默认 preview,`?mode=edit` / `?mode=clone` 进入编辑。 */
export function BiSheetEditorPage({
	sheetId,
	mode,
	onModeChange,
}: {
	sheetId: string;
	mode: SheetEditorMode;
	onModeChange: (next: "edit" | "preview") => void;
}) {
	const navigate = useNavigate();
	const isNew = sheetId === "new";
	const canAdd = useHasPerm("sys:bi_sheet:add");
	const canEditPerm = useHasPerm("sys:bi_sheet:edit");
	const canRemovePerm = useHasPerm("sys:bi_sheet:remove");
	const detailQuery = useQuery({
		...biApi.sheets.detail.queryOptions(isNew ? "" : sheetId),
		enabled: !isNew,
	});

	if (isNew && !canAdd) {
		return (
			<PageFrame>
				<Alert variant="danger" title="没有新增报表权限">
					当前账号缺少 sys:bi_sheet:add 权限，无法新建报表。
					<div className="mt-2">
						<Button type="button" size="sm" variant="outline" onClick={() => void navigate({ to: "/bi/sheets" })}>
							返回报表列表
						</Button>
					</div>
				</Alert>
			</PageFrame>
		);
	}

	if (!isNew && detailQuery.isPending) {
		return (
			<div className="flex min-h-0 flex-1 flex-col gap-3 rounded-card border border-border bg-card p-4 shadow-raise-1">
				<div className="flex items-center gap-3">
					<Skeleton className="size-8" />
					<Skeleton className="h-8 w-56" />
					<Skeleton className="ml-auto h-8 w-28" />
				</div>
				<div className="flex min-h-0 flex-1 gap-3">
					<Skeleton className="h-[480px] w-64 shrink-0 rounded-lg" />
					<Skeleton className="h-[480px] min-w-0 flex-1 rounded-lg" />
					<Skeleton className="h-[480px] w-80 shrink-0 rounded-lg" />
				</div>
			</div>
		);
	}

	if (!isNew && detailQuery.isError) {
		const status = (detailQuery.error as { status?: number } | null)?.status;
		const isNotFound = status === 404;
		return (
			<PageFrame>
				<Alert variant={isNotFound ? "warn" : "danger"} title={isNotFound ? "报表不存在" : "报表读取失败"}>
					{isNotFound ? "该报表可能已被删除，或当前账号无权访问。" : toApiError(detailQuery.error).message}
					<div className="mt-2 flex flex-wrap items-center gap-2">
						<Button
							type="button"
							size="sm"
							variant="outline"
							loading={detailQuery.isFetching}
							onClick={() => void detailQuery.refetch()}
						>
							重试
						</Button>
						<Button type="button" size="sm" variant="ghost" onClick={() => void navigate({ to: "/bi/sheets" })}>
							返回报表列表
						</Button>
					</div>
				</Alert>
			</PageFrame>
		);
	}

	const sheet = detailQuery.data ?? null;
	const isClone = !isNew && mode === "clone";
	const canEditSheet = isNew ? canAdd : isClone ? canAdd : Boolean(sheet?.canManage && canEditPerm);
	const canRemoveSheet = Boolean(sheet?.canManage && canRemovePerm);
	const activeMode: ActiveEditorMode = isNew
		? "create"
		: mode === "preview"
			? "preview"
			: canEditSheet
				? mode
				: "preview";

	return (
		<BiSheetEditorBody
			key={sheetId}
			sheetId={sheetId}
			initialSheet={sheet}
			isNew={isNew}
			mode={activeMode}
			canEditSheet={canEditSheet}
			canRemoveSheet={canRemoveSheet}
			onModeChange={onModeChange}
		/>
	);
}

function BiSheetEditorBody({
	sheetId,
	initialSheet,
	isNew,
	mode,
	canEditSheet,
	canRemoveSheet,
	onModeChange,
}: {
	sheetId: string;
	initialSheet: SheetRow | null;
	isNew: boolean;
	mode: ActiveEditorMode;
	canEditSheet: boolean;
	canRemoveSheet: boolean;
	onModeChange: (next: "edit" | "preview") => void;
}) {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const canAdd = useHasPerm("sys:bi_sheet:add");

	const { sheet, actions, selection } = useSheetState();
	const {
		init,
		patchSheet,
		select,
		addSiblingAfter,
		addChildToColumn,
		addTopColumn,
		addColumnFromMetric,
		patchColumn,
		removeColumn,
		moveColumn,
	} = actions;
	const { selectedId, selectedColumn } = selection;

	const [leftVisible, setLeftVisible] = useState(true);
	const [rightVisible, setRightVisible] = useState(true);
	const [userTimeRange, setUserTimeRange] = useState<TimeRange>(() => defaultSheetTimeRange());
	const [baseline, setBaseline] = useState<string | null>(null);
	const [localError, setLocalError] = useState<string | null>(null);
	const [showLeaveDialog, setShowLeaveDialog] = useState(false);
	const [pendingGroupDelete, setPendingGroupDelete] = useState<{ id: string; label: string; count: number } | null>(
		null,
	);
	const [pendingSheetDelete, setPendingSheetDelete] = useState(false);
	const [dragOverCanvas, setDragOverCanvas] = useState(false);
	const [exporting, setExporting] = useState(false);
	const initRef = useRef<string | null>(null);

	const metricsQuery = useQuery(biApi.metrics.all.queryOptions());
	const dataSourcesQuery = useQuery(biApi.dataSources.all.queryOptions());
	const groupMappingsQuery = useQuery(biApi.groupMappings.all.queryOptions());
	const metrics = useMemo(() => metricsQuery.data ?? [], [metricsQuery.data]);
	const dataSources = useMemo(() => dataSourcesQuery.data ?? [], [dataSourcesQuery.data]);
	const groupMappings = useMemo(() => groupMappingsQuery.data ?? [], [groupMappingsQuery.data]);

	// 初始化本地状态:新建用默认空表;编辑/预览共享同一份本地状态;克隆复制自原报表。
	useEffect(() => {
		if (isNew) {
			if (initRef.current === "create") return;
			initRef.current = "create";
			const initial = createEditableSheet();
			init(initial);
			setBaseline(snapshotEditableSheet(initial));
			return;
		}
		if (!initialSheet) return;
		const target = mode === "clone" ? "clone" : "source";
		const key = `${initialSheet.id}:${target}`;
		if (initRef.current === key) return;
		const base: EditableSheet = {
			id: target === "clone" ? null : initialSheet.id,
			name: target === "clone" ? `${initialSheet.name} - 复制` : initialSheet.name,
			description: initialSheet.description ?? "",
			share: initialSheet.share === 1,
			status: initialSheet.status === 1,
			config: normalizeSheetConfig(initialSheet.config),
		};
		init(base);
		setBaseline(snapshotEditableSheet(base));
		initRef.current = key;
	}, [isNew, initialSheet, mode, init]);

	const isDirty = baseline !== null && snapshotEditableSheet(sheet) !== baseline;
	const editableMode = mode !== "preview";

	useEffect(() => {
		if (!isDirty) return;
		const handler = (event: BeforeUnloadEvent) => {
			event.preventDefault();
			event.returnValue = "";
		};
		window.addEventListener("beforeunload", handler);
		return () => window.removeEventListener("beforeunload", handler);
	}, [isDirty]);

	const previewSpecs = useMemo(
		() => buildSheetPreviewSpecs(sheet.config.columns, userTimeRange),
		[sheet.config.columns, userTimeRange],
	);
	const previewQuery = useQuery({
		...biApi.sheets.preview.queryOptions({
			columns: previewSpecs,
			total: sheet.config.total,
		}),
		enabled: previewSpecs.length > 0,
	});
	const previewError = previewQuery.isError ? toApiError(previewQuery.error).message : null;
	const previewLoading = previewSpecs.length > 0 && previewQuery.isLoading;

	const createMutation = useMutation(
		biApi.sheets.create.mutationOptions({
			onSuccess: async (created) => {
				queryClient.setQueryData(biApi.sheets.detail.queryOptions(created.id).queryKey, created);
				await queryClient.invalidateQueries(biApi.sheets.pathFilter());
				toast.success("已创建报表");
				void navigate({
					to: "/bi/sheets/$sheetId",
					params: { sheetId: created.id },
					search: { mode: "edit" },
					replace: true,
				});
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.sheets.update.mutationOptions({
			onSuccess: async (updated) => {
				const savedSheet: EditableSheet = {
					...sheet,
					name: updated.name,
					description: updated.description ?? "",
					share: updated.share === 1,
					status: updated.status === 1,
				};
				patchSheet((draft) => {
					draft.name = savedSheet.name;
					draft.description = savedSheet.description;
					draft.share = savedSheet.share;
					draft.status = savedSheet.status;
				});
				setBaseline(snapshotEditableSheet(savedSheet));
				setLocalError(null);
				queryClient.setQueryData(biApi.sheets.detail.queryOptions(updated.id).queryKey, updated);
				await queryClient.invalidateQueries(biApi.sheets.pathFilter());
				toast.success("已保存报表");
			},
		}),
	);
	const removeMutation = useMutation(
		biApi.sheets.remove.mutationOptions({
			onSuccess: async () => {
				setPendingSheetDelete(false);
				toast.success("已删除报表");
				await navigate({ to: "/bi/sheets" });
				await queryClient.invalidateQueries(biApi.sheets.pathFilter());
			},
			onError: (error) => {
				setPendingSheetDelete(false);
				toast.error(toApiError(error).message);
			},
		}),
	);

	const saving = createMutation.isPending || updateMutation.isPending;
	const saveError = createMutation.isError
		? toApiError(createMutation.error).message
		: updateMutation.isError
			? toApiError(updateMutation.error).message
			: null;
	const displayError = localError ?? saveError;

	function leaveEditor() {
		void queryClient.invalidateQueries(biApi.sheets.pathFilter());
		void navigate({ to: "/bi/sheets" });
	}

	function handleBack() {
		if (isDirty) {
			setShowLeaveDialog(true);
			return;
		}
		leaveEditor();
	}

	function handleSave() {
		if (saving || !canEditSheet) return;
		setLocalError(null);
		createMutation.reset();
		updateMutation.reset();
		const trimmedName = sheet.name.trim();
		if (!trimmedName) {
			setLocalError("请先填写报表名称");
			return;
		}
		if (sheet.config.columns.length === 0) {
			setLocalError("报表至少需要一列，请先添加列");
			return;
		}
		const input: SheetInput = {
			name: trimmedName,
			description: sheet.description.trim(),
			config: serializeSheetConfig(sheet.config),
			share: sheet.share ? 1 : 0,
			status: sheet.status ? 1 : 0,
		};
		if ((mode === "edit" || mode === "clone") && sheet.id) {
			updateMutation.mutate({ id: sheet.id, input });
			return;
		}
		createMutation.mutate(input);
	}

	function checkMetricCompat(metric: MetricRow): Promise<boolean> {
		const compatSheetId = mode === "edit" && !isNew && sheet.id ? sheet.id : null;
		if (!compatSheetId) return Promise.resolve(true);
		return queryClient
			.fetchQuery(biApi.sheets.compat.queryOptions({ id: compatSheetId, newMetricId: metric.id }))
			.then((result) => {
				if (!result.ok) {
					toast.error(result.reason || "指标与当前报表不兼容");
					return false;
				}
				if (result.warnings?.length) toast.warning(result.warnings[0]);
				return true;
			})
			.catch((error: unknown) => {
				toast.error(toApiError(error).message);
				return false;
			});
	}

	async function safeAddColumnFromMetric(metric: MetricRow) {
		if (!(await checkMetricCompat(metric))) return;
		addColumnFromMetric(metric);
	}

	function requestRemoveColumn(columnId: string) {
		const column = findColumn(columnId, sheet.config.columns);
		if (!column) return;
		if (isGroupColumn(column)) {
			setPendingGroupDelete({
				id: column.id,
				label: column.label || "未命名分组",
				count: countLeaves(column.children ?? []),
			});
			return;
		}
		removeColumn(columnId);
	}

	function handleDropMetric(event: React.DragEvent<HTMLDivElement>) {
		event.preventDefault();
		setDragOverCanvas(false);
		const metricId = event.dataTransfer.getData("application/x-bi-metric");
		if (!metricId) return;
		const metric = metrics.find((item) => item.id === metricId);
		if (metric) void safeAddColumnFromMetric(metric);
	}

	async function handleExport() {
		if (exporting) return;
		if (previewSpecs.length === 0) {
			toast.error("请先添加并绑定指标列后再导出");
			return;
		}
		const rows = previewQuery.data?.rows ?? {};
		if (Object.keys(rows).length === 0) {
			toast.error("当前时间范围内没有可导出的数据");
			return;
		}
		setExporting(true);
		try {
			await exportSheetExcel({
				fileName: sheet.name.trim() || "未命名报表",
				columns: sheet.config.columns,
				rows,
				totals: previewQuery.data?.totals ?? {},
				total: sheet.config.total,
			});
			toast.success("已导出 Excel");
		} catch (exportError) {
			toast.error(`导出失败: ${exportError instanceof Error ? exportError.message : "未知错误"}`);
		} finally {
			setExporting(false);
		}
	}

	const leafCount = collectLeafColumns(sheet.config.columns).length;
	const compatSheetId = mode === "edit" && !isNew && sheet.id ? sheet.id : null;
	const canCloneSheet = !isNew && canAdd;
	const showModeSwitch = !isNew && canEditSheet;

	return (
		<div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-card border border-border bg-card shadow-raise-1">
			<header className="flex h-14 shrink-0 items-center justify-between gap-2 border-b border-border bg-card px-3">
				<div className="flex min-w-0 flex-1 items-center gap-1">
					<Button
						type="button"
						variant="ghost"
						size="icon-sm"
						aria-label="返回报表列表"
						title="返回报表列表"
						onClick={handleBack}
					>
						<ArrowLeft className="size-4" aria-hidden="true" />
					</Button>
					{editableMode ? (
						<>
							<Button
								type="button"
								variant="ghost"
								size="icon-sm"
								aria-label={leftVisible ? "隐藏指标库" : "显示指标库"}
								title={leftVisible ? "隐藏指标库" : "显示指标库"}
								aria-pressed={leftVisible}
								className={leftVisible ? undefined : "text-muted-foreground"}
								onClick={() => setLeftVisible((visible) => !visible)}
							>
								<PanelLeft className="size-4" aria-hidden="true" />
							</Button>
							<Input
								value={sheet.name}
								aria-label="报表名称"
								placeholder="输入报表名称"
								autoComplete="off"
								maxLength={128}
								onChange={(event) =>
									patchSheet((draft) => {
										draft.name = event.target.value;
									})
								}
								className="h-8 w-44 min-w-0 max-w-64 flex-1 border-transparent bg-transparent px-2 font-heading text-sm font-semibold shadow-none hover:border-border focus:border-primary/45"
							/>
							<Tag variant="outline" className="shrink-0 tabular-nums">
								{leafCount} 列
							</Tag>
						</>
					) : (
						<div className="flex min-w-0 items-center gap-2 px-1">
							<h1 className="truncate font-heading text-base font-semibold text-foreground">
								{sheet.name.trim() || "未命名报表"}
							</h1>
							<Tag
								variant="outline"
								className={
									sheet.share
										? "shrink-0 border-transparent bg-hue-blue-soft text-hue-blue-fg"
										: "shrink-0 text-muted-foreground"
								}
							>
								{sheet.share ? "已共享" : "私有"}
							</Tag>
						</div>
					)}
				</div>

				<div className="flex shrink-0 items-center gap-1.5">
					{showModeSwitch ? (
						<Tabs
							variant="segmented"
							value={mode === "preview" ? "preview" : "edit"}
							onValueChange={(next) => {
								if (next === "edit" || next === "preview") onModeChange(next);
							}}
							className="gap-0"
						>
							<TabsList>
								<TabsTrigger value="edit">编辑</TabsTrigger>
								<TabsTrigger value="preview">预览</TabsTrigger>
							</TabsList>
						</Tabs>
					) : (
						<Tag variant="outline" className="text-muted-foreground">
							{isNew ? "新建" : "只读预览"}
						</Tag>
					)}

					{editableMode ? (
						<Button
							type="button"
							size="sm"
							variant="outline"
							loading={exporting}
							disabled={exporting || previewSpecs.length === 0 || previewLoading}
							title={previewSpecs.length === 0 ? "先添加并绑定指标列" : "导出 Excel"}
							onClick={() => void handleExport()}
						>
							{exporting ? null : <Download className="size-3.5" aria-hidden="true" />}
							导出
						</Button>
					) : null}

					{editableMode ? (
						<Button
							type="button"
							size="icon-sm"
							variant="ghost"
							aria-label={rightVisible ? "隐藏属性面板" : "显示属性面板"}
							title={rightVisible ? "隐藏属性面板" : "显示属性面板"}
							aria-pressed={rightVisible}
							className={rightVisible ? undefined : "text-muted-foreground"}
							onClick={() => setRightVisible((visible) => !visible)}
						>
							<PanelRight className="size-4" aria-hidden="true" />
						</Button>
					) : null}

					{editableMode ? (
						<Button type="button" size="sm" loading={saving} disabled={saving || !canEditSheet} onClick={handleSave}>
							{saving ? null : <Save className="size-3.5" aria-hidden="true" />}
							保存
						</Button>
					) : null}

					{editableMode && (canCloneSheet || canRemoveSheet) ? (
						<DropdownMenu>
							<DropdownMenuTrigger
								render={
									<Button type="button" variant="ghost" size="icon-sm" aria-label="更多操作" title="更多操作">
										<MoreHorizontal className="size-4" aria-hidden="true" />
									</Button>
								}
							/>
							<DropdownMenuContent align="end">
								{canCloneSheet ? (
									<DropdownMenuItem
										onClick={() => {
											if (isDirty) {
												toast.info("请先保存当前修改后再克隆");
												return;
											}
											void navigate({
												to: "/bi/sheets/$sheetId",
												params: { sheetId },
												search: { mode: "clone" },
											});
										}}
									>
										<Copy className="size-3.5" aria-hidden="true" />
										克隆报表
									</DropdownMenuItem>
								) : null}
								{canCloneSheet && canRemoveSheet ? <DropdownMenuSeparator /> : null}
								{canRemoveSheet ? (
									<DropdownMenuItem variant="destructive" onClick={() => setPendingSheetDelete(true)}>
										<Trash2 className="size-3.5" aria-hidden="true" />
										删除报表
									</DropdownMenuItem>
								) : null}
							</DropdownMenuContent>
						</DropdownMenu>
					) : null}
				</div>
			</header>

			{displayError ? (
				<div className="shrink-0 px-3 pt-2">
					<Alert variant="danger" title="无法保存">
						{displayError}
					</Alert>
				</div>
			) : null}

			{editableMode ? (
				<>
					<div className="flex min-h-0 flex-1 overflow-hidden">
						{leftVisible ? (
							<aside className="flex min-h-0 w-[250px] shrink-0 flex-col overflow-hidden border-r border-border bg-card min-[1400px]:w-[280px]">
								<MetricLibraryPanel
									metrics={metrics}
									dataSources={dataSources}
									loading={metricsQuery.isPending}
									error={metricsQuery.isError ? toApiError(metricsQuery.error).message : null}
									onRetry={() => void metricsQuery.refetch()}
									sheetId={compatSheetId}
									onAdd={(metric) => void safeAddColumnFromMetric(metric)}
								/>
							</aside>
						) : null}

						<section className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
							<div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-border bg-card px-3 py-2">
								<Button type="button" size="xs" variant="outline" onClick={() => addTopColumn()}>
									<Plus className="size-3" aria-hidden="true" />
									添加列
								</Button>
								<span className="text-xs text-muted-foreground tabular-nums">共 {leafCount} 列</span>
								<div className="ml-auto min-w-0">
									<SheetTimeSearch value={userTimeRange} onSearch={setUserTimeRange} />
								</div>
							</div>

							{/* biome-ignore lint/a11y/noStaticElementInteractions: 画布区域作为指标拖放目标,键盘操作由左侧「添加」按钮完成 */}
							<div
								className={cn(
									"min-h-0 flex-1 overflow-auto bg-background/60 p-5 transition-colors duration-150 ease-brand",
									dragOverCanvas && "bg-hue-blue-soft/50",
								)}
								onDragOver={(event) => {
									event.preventDefault();
									event.dataTransfer.dropEffect = "copy";
									setDragOverCanvas(true);
								}}
								onDragLeave={(event) => {
									if (event.currentTarget.contains(event.relatedTarget as Node | null)) return;
									setDragOverCanvas(false);
								}}
								onDrop={handleDropMetric}
							>
								{sheet.config.columns.length === 0 ? (
									<div className="flex h-64 items-center justify-center rounded-xl border border-dashed border-border bg-card text-sm text-muted-foreground">
										点击左侧指标库的「添加」或上方「添加列」开始配置报表
									</div>
								) : (
									<div className="w-fit max-w-none rounded-xl border border-border bg-card p-4 shadow-raise-1">
										<SheetCanvas
											columns={sheet.config.columns}
											appearance={sheet.config.appearance}
											total={sheet.config.total}
											userTimeRange={userTimeRange}
											metrics={metrics}
											rows={previewQuery.data?.rows ?? {}}
											totals={previewQuery.data?.totals ?? {}}
											loading={previewLoading}
											error={previewError}
											onRetry={() => void previewQuery.refetch()}
											selectedId={selectedId}
											onSelect={select}
											onAddSibling={addSiblingAfter}
											onAddChild={addChildToColumn}
											onDelete={requestRemoveColumn}
											patchColumn={patchColumn}
										/>
									</div>
								)}
							</div>
						</section>

						{rightVisible ? (
							<aside className="flex min-h-0 w-[310px] shrink-0 flex-col overflow-hidden border-l border-border bg-card min-[1400px]:w-[340px]">
								<RightPropsPanel
									sheet={sheet}
									metrics={metrics}
									dataSources={dataSources}
									groupMappings={groupMappings}
									selectedColumn={selectedColumn}
									patchSheet={patchSheet}
									onAddSibling={addSiblingAfter}
									onAddChild={addChildToColumn}
									onRequestRemove={requestRemoveColumn}
									onMoveColumn={moveColumn}
									onBeforeMetricChange={checkMetricCompat}
								/>
							</aside>
						) : null}
					</div>

					<footer className="flex h-8 shrink-0 items-center justify-between border-t border-border bg-secondary/40 px-3 text-xs text-muted-foreground">
						<div className="flex min-w-0 items-center gap-3">
							<span className="tabular-nums">共 {leafCount} 列</span>
							{selectedColumn?.label ? <span className="min-w-0 truncate">· 选中: {selectedColumn.label}</span> : null}
						</div>
						<div className="flex shrink-0 items-center gap-3">
							<span>{saving ? "保存中…" : isDirty ? "有未保存的修改" : mode === "create" ? "新建报表" : "已保存"}</span>
						</div>
					</footer>
				</>
			) : (
				<div className="min-h-0 flex-1 overflow-y-auto bg-background/50">
					<SheetPreviewView
						toolbar
						columns={sheet.config.columns}
						appearance={sheet.config.appearance}
						total={sheet.config.total}
						metricSummaries={metrics}
						timeRange={userTimeRange}
						onTimeRangeChange={setUserTimeRange}
						fileName={sheet.name.trim() || "未命名报表"}
						rows={previewQuery.data?.rows ?? {}}
						totals={previewQuery.data?.totals ?? {}}
						loading={previewLoading}
						error={previewError}
						onRetry={() => void previewQuery.refetch()}
					/>
				</div>
			)}

			<ConfirmDialog
				open={showLeaveDialog}
				onOpenChange={setShowLeaveDialog}
				title="离开未保存的修改？"
				description="当前有未保存的更改，离开后这些修改会丢失。"
				confirmText="确认离开"
				pendingText="离开中…"
				confirmVariant="default"
				onConfirm={() => {
					setShowLeaveDialog(false);
					leaveEditor();
				}}
			/>

			<ConfirmDialog
				open={Boolean(pendingGroupDelete)}
				onOpenChange={(open) => {
					if (!open) setPendingGroupDelete(null);
				}}
				title={pendingGroupDelete ? `删除分组「${pendingGroupDelete.label}」？` : "删除分组"}
				description={
					pendingGroupDelete
						? `该分组包含 ${pendingGroupDelete.count} 个子列，删除后整组内容都会移除。`
						: "删除后整组内容都会移除。"
				}
				confirmText="删除整组"
				onConfirm={() => {
					if (!pendingGroupDelete) return;
					removeColumn(pendingGroupDelete.id);
					setPendingGroupDelete(null);
				}}
			/>

			<ConfirmDialog
				open={pendingSheetDelete}
				onOpenChange={(open) => {
					if (!open && !removeMutation.isPending) setPendingSheetDelete(false);
				}}
				title={sheet.name.trim() ? `删除报表「${sheet.name.trim()}」？` : "删除报表"}
				description="删除后引用该报表的报告将无法继续渲染，此操作不可撤销。"
				isPending={removeMutation.isPending}
				onConfirm={() => {
					if (sheet.id) removeMutation.mutate({ id: sheet.id });
				}}
			/>
		</div>
	);
}
