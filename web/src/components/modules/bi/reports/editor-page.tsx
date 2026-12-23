import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { produce } from "immer";
import { ArrowLeft, Copy, MoreHorizontal, PanelLeft, PanelRight, Printer, Save, Trash2 } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { Layout } from "react-grid-layout";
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
import { biApi, type ReportInput, type ReportRow, type TimeRange } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";
import { defaultBiTimeRange as defaultSheetTimeRange } from "../shared/model";
import { SheetTimeSearch } from "../sheets/sheet-time-search";
import {
	type ComponentType,
	createEmptyReport,
	createReportComponent,
	duplicateReportComponent,
	type EditableReport,
	gridCols,
	gridHeightPx,
	normalizeReportRow,
	type ReportComponent,
	resolveLayoutOverlaps,
	serializeReportConfig,
} from "./model";
import { ReportCanvas } from "./report-canvas";
import { ReportLeftPanel } from "./report-left-panel";
import { ReportPreviewCanvas } from "./report-preview-canvas";
import { ReportRightPanel } from "./report-right-panel";

export type ReportEditorMode = "edit" | "preview";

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

function snapshotEditableReport(report: EditableReport): string {
	return JSON.stringify(
		stableNormalize({
			name: report.name,
			description: report.description,
			share: report.share,
			status: report.status,
			config: serializeReportConfig(report.config),
		}),
	);
}

/** 报告编辑 / 预览页: `reportId === "new"` 为新建; 已有 id 默认预览, `?mode=edit` 进入编辑。 */
export function BiReportEditorPage({
	reportId,
	mode,
	onModeChange,
}: {
	reportId: string;
	mode: ReportEditorMode;
	onModeChange: (next: ReportEditorMode) => void;
}) {
	const navigate = useNavigate();
	const isNew = reportId === "new";
	const canAdd = useHasPerm("sys:bi_report:add");
	const canEditPerm = useHasPerm("sys:bi_report:edit");
	const detailQuery = useQuery({
		...biApi.reports.detail.queryOptions(isNew ? "" : reportId),
		enabled: !isNew,
	});

	if (isNew && !canAdd) {
		return (
			<PageFrame>
				<Alert variant="danger" title="没有新增报告权限">
					当前账号缺少 sys:bi_report:add 权限，无法新建报告。
					<div className="mt-2">
						<Button type="button" size="sm" variant="outline" onClick={() => void navigate({ to: "/bi/reports" })}>
							返回报告列表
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
					<Skeleton className="h-[480px] w-56 shrink-0 rounded-lg" />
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
				<Alert variant={isNotFound ? "warn" : "danger"} title={isNotFound ? "报告不存在" : "报告读取失败"}>
					{isNotFound ? "该报告可能已被删除，或当前账号无权访问。" : toApiError(detailQuery.error).message}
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
						<Button type="button" size="sm" variant="ghost" onClick={() => void navigate({ to: "/bi/reports" })}>
							返回报告列表
						</Button>
					</div>
				</Alert>
			</PageFrame>
		);
	}

	const report = detailQuery.data ?? null;
	const canEditReport = isNew ? canAdd : Boolean(report?.canManage && canEditPerm);
	const effectiveMode: ReportEditorMode = canEditReport ? (mode === "preview" ? "preview" : "edit") : "preview";

	return (
		<BiReportEditorBody
			key={reportId}
			reportId={reportId}
			initialReport={report}
			isNew={isNew}
			canEditReport={canEditReport}
			mode={effectiveMode}
			onModeChange={onModeChange}
		/>
	);
}

function BiReportEditorBody({
	reportId,
	initialReport,
	isNew,
	canEditReport,
	mode,
	onModeChange,
}: {
	reportId: string;
	initialReport: ReportRow | null;
	isNew: boolean;
	canEditReport: boolean;
	mode: ReportEditorMode;
	onModeChange: (next: ReportEditorMode) => void;
}) {
	const queryClient = useQueryClient();
	const navigate = useNavigate();
	const canRemove = useHasPerm("sys:bi_report:remove");
	const canClone = useHasPerm("sys:bi_report:clone");

	const initialReportRef = useRef<EditableReport | null>(null);
	if (!initialReportRef.current) {
		initialReportRef.current = isNew
			? createEmptyReport()
			: normalizeReportRow(initialReport ?? { id: reportId, name: "" });
	}
	const initialReportValue = initialReportRef.current ?? createEmptyReport();
	const [report, setReport] = useState<EditableReport>(initialReportValue);
	const [baseline, setBaseline] = useState<string>(() => snapshotEditableReport(initialReportValue));
	const [selectedIds, setSelectedIds] = useState<string[]>([]);
	const [searchTimeRange, setSearchTimeRange] = useState<TimeRange>(() => defaultSheetTimeRange());
	const [showLeftPanel, setShowLeftPanel] = useState(true);
	const [showRightPanel, setShowRightPanel] = useState(true);
	const [lastSavedAt, setLastSavedAt] = useState<Date | null>(() =>
		initialReport?.updatedAt ? new Date(initialReport.updatedAt) : null,
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const [showLeaveDialog, setShowLeaveDialog] = useState(false);
	const [showDeleteDialog, setShowDeleteDialog] = useState(false);
	const [printRequested, setPrintRequested] = useState(false);

	const editableMode = canEditReport && mode === "edit";
	const currentChecksum = useMemo(() => snapshotEditableReport(report), [report]);
	const isDirty = currentChecksum !== baseline;
	const selectedComponent = useMemo(
		() =>
			selectedIds.length === 1 ? (report.config.components.find((item) => item.id === selectedIds[0]) ?? null) : null,
		[report.config.components, selectedIds],
	);

	const metricsQuery = useQuery({
		...biApi.metrics.all.queryOptions(),
		enabled: canEditReport && mode === "edit",
	});
	const sheetsQuery = useQuery({
		...biApi.sheets.all.queryOptions(),
		enabled: canEditReport && mode === "edit",
	});
	const metrics = useMemo(() => metricsQuery.data ?? [], [metricsQuery.data]);
	const sheets = useMemo(() => sheetsQuery.data ?? [], [sheetsQuery.data]);

	useEffect(() => {
		if (!isDirty) return;
		const handler = (event: BeforeUnloadEvent) => {
			event.preventDefault();
			event.returnValue = "";
		};
		window.addEventListener("beforeunload", handler);
		return () => window.removeEventListener("beforeunload", handler);
	}, [isDirty]);

	// 打印请求: 若当前在编辑态先切到预览, 预览渲染完成后再触发浏览器打印。
	useEffect(() => {
		if (!printRequested || editableMode) return;
		const timer = window.setTimeout(() => {
			window.print();
			setPrintRequested(false);
		}, 350);
		return () => window.clearTimeout(timer);
	}, [printRequested, editableMode]);

	const createMutation = useMutation(
		biApi.reports.create.mutationOptions({
			onSuccess: async (created) => {
				queryClient.setQueryData(biApi.reports.detail.queryOptions(created.id).queryKey, created);
				await queryClient.invalidateQueries(biApi.reports.pathFilter());
				toast.success("已创建报告");
				void navigate({
					to: "/bi/reports/$reportId",
					params: { reportId: created.id },
					search: { mode: "edit" },
					replace: true,
				});
			},
			onError: (error) => {
				const message = toApiError(error).message;
				setLocalError(message);
				toast.error(message);
			},
		}),
	);
	const updateMutation = useMutation(
		biApi.reports.update.mutationOptions({
			onError: (error) => {
				const message = toApiError(error).message;
				setLocalError(message);
				toast.error(message);
			},
		}),
	);
	const cloneMutation = useMutation(
		biApi.reports.clone.mutationOptions({
			onSuccess: async (created) => {
				queryClient.setQueryData(biApi.reports.detail.queryOptions(created.id).queryKey, created);
				await queryClient.invalidateQueries(biApi.reports.pathFilter());
				toast.success(`已复制为「${created.name}」`);
				void navigate({
					to: "/bi/reports/$reportId",
					params: { reportId: created.id },
					search: { mode: "edit" },
				});
			},
			onError: (error) => {
				const message = toApiError(error).message;
				toast.error(message);
			},
		}),
	);
	const removeMutation = useMutation(
		biApi.reports.remove.mutationOptions({
			onSuccess: async (_result, variables) => {
				setShowDeleteDialog(false);
				queryClient.removeQueries({ queryKey: biApi.reports.detail.queryOptions(variables.id).queryKey });
				void navigate({ to: "/bi/reports" });
				await queryClient.invalidateQueries({
					queryKey: biApi.reports.pathFilter().queryKey,
					predicate: (query) => !(query.queryKey[2] === "detail" && query.queryKey[3] === variables.id),
				});
				toast.success("已删除报告");
			},
			onError: (error) => {
				setShowDeleteDialog(false);
				toast.error(toApiError(error).message);
			},
		}),
	);

	const saving = createMutation.isPending || updateMutation.isPending;
	const canCloneReport = !isNew && Boolean(initialReport?.canManage) && canClone;
	const canRemoveReport = !isNew && Boolean(initialReport?.canManage) && canRemove;

	const patchReport = useCallback((recipe: (draft: EditableReport) => void) => {
		setReport((previous) => produce(previous, recipe));
	}, []);

	const applyReportLayout = useCallback((layout: Layout) => {
		setReport((previous) => {
			const byId = new Map(layout.map((item) => [item.i, item]));
			const changedIds = new Set<string>();
			const nextItems = previous.config.components.map((component) => {
				const item = byId.get(component.id);
				const current = {
					i: component.id,
					x: component.x,
					y: component.y,
					w: component.w,
					h: component.h,
				};
				if (!item) return current;
				const next = {
					i: component.id,
					x: Math.max(0, Math.round(item.x)),
					y: Math.max(0, Math.round(item.y)),
					w: Math.max(1, Math.round(item.w)),
					h: Math.max(1, Math.round(item.h)),
				};
				if (next.x !== current.x || next.y !== current.y || next.w !== current.w || next.h !== current.h) {
					changedIds.add(component.id);
				}
				return next;
			});
			if (changedIds.size === 0) return previous;
			// 解除重叠: 保持本次移动/缩放的组件位置, 把与它重叠的其它组件向下推开。
			const resolved = resolveLayoutOverlaps(nextItems, changedIds);
			const resolvedById = new Map(resolved.map((item) => [item.i, item]));
			let changed = false;
			const components = previous.config.components.map((component) => {
				const item = resolvedById.get(component.id);
				if (!item) return component;
				if (item.x === component.x && item.y === component.y && item.w === component.w && item.h === component.h) {
					return component;
				}
				changed = true;
				return { ...component, x: item.x, y: item.y, w: item.w, h: item.h };
			});
			const maxBottom = components.reduce((max, component) => Math.max(max, component.y + component.h), 0);
			const neededHeight = Math.max(gridHeightPx(maxBottom), previous.config.height);
			if (!changed && neededHeight === previous.config.height) return previous;
			return {
				...previous,
				config: {
					...previous.config,
					components: changed ? components : previous.config.components,
					height: neededHeight,
				},
			};
		});
	}, []);

	const addComponent = useCallback(
		(type: ComponentType, position?: { x: number; y: number }) => {
			const cols = gridCols(report.config.width);
			const created = createReportComponent(
				type,
				report.config.components,
				position ? { ...position, cols } : { cols },
			);
			setReport((previous) =>
				produce(previous, (draft) => {
					draft.config.components.push(created);
					const maxBottom = draft.config.components.reduce(
						(max, component) => Math.max(max, component.y + component.h),
						0,
					);
					draft.config.height = Math.max(draft.config.height, gridHeightPx(maxBottom));
				}),
			);
			setSelectedIds([created.id]);
		},
		[report.config.width, report.config.components],
	);

	const removeComponent = useCallback((id: string) => {
		setReport((previous) =>
			produce(previous, (draft) => {
				draft.config.components = draft.config.components.filter((component) => component.id !== id);
			}),
		);
		setSelectedIds((current) => current.filter((item) => item !== id));
	}, []);

	const removeSelectedComponents = useCallback(() => {
		if (selectedIds.length === 0) return;
		const ids = new Set(selectedIds);
		setReport((previous) =>
			produce(previous, (draft) => {
				draft.config.components = draft.config.components.filter((component) => !ids.has(component.id));
			}),
		);
		setSelectedIds([]);
	}, [selectedIds]);

	const duplicateComponent = useCallback(
		(id: string) => {
			const source = report.config.components.find((component) => component.id === id);
			if (!source) return;
			const copy = duplicateReportComponent(source);
			setReport((previous) =>
				produce(previous, (draft) => {
					draft.config.components.push(copy);
					const maxBottom = draft.config.components.reduce(
						(max, component) => Math.max(max, component.y + component.h),
						0,
					);
					draft.config.height = Math.max(draft.config.height, gridHeightPx(maxBottom));
				}),
			);
			setSelectedIds([copy.id]);
		},
		[report.config.components],
	);

	const duplicateSelectedComponents = useCallback(() => {
		if (selectedIds.length === 0) return;
		const ids = new Set(selectedIds);
		const copies = report.config.components
			.filter((component) => ids.has(component.id))
			.map((component) => duplicateReportComponent(component as ReportComponent));
		if (copies.length === 0) return;
		setReport((previous) =>
			produce(previous, (draft) => {
				for (const copy of copies) draft.config.components.push(copy);
				const maxBottom = draft.config.components.reduce(
					(max, component) => Math.max(max, component.y + component.h),
					0,
				);
				draft.config.height = Math.max(draft.config.height, gridHeightPx(maxBottom));
			}),
		);
		setSelectedIds(copies.map((copy) => copy.id));
	}, [report.config.components, selectedIds]);

	const patchComponentData = useCallback(
		(componentId: string, recipe: (draft: Record<string, unknown>) => void) => {
			patchReport((draft) => {
				const component = draft.config.components.find((item) => item.id === componentId);
				if (!component) return;
				recipe(component.data as unknown as Record<string, unknown>);
			});
		},
		[patchReport],
	);

	function leaveEditor() {
		void queryClient.invalidateQueries(biApi.reports.pathFilter());
		void navigate({ to: "/bi/reports" });
	}

	function handleBack() {
		if (isDirty) {
			setShowLeaveDialog(true);
			return;
		}
		leaveEditor();
	}

	function handleSave() {
		if (saving || !canEditReport) return;
		setLocalError(null);
		createMutation.reset();
		updateMutation.reset();
		const trimmedName = report.name.trim();
		if (!trimmedName) {
			setLocalError("请先填写报告名称");
			toast.error("请先填写报告名称");
			return;
		}
		const input: ReportInput = {
			name: trimmedName,
			description: report.description.trim(),
			config: serializeReportConfig(report.config) as unknown as ReportInput["config"],
			share: report.share ? 1 : 0,
			status: report.status ? 1 : 0,
		};
		if (report.id) {
			const submittedReport: EditableReport = {
				...report,
				name: input.name,
				description: input.description,
			};
			updateMutation.mutate(
				{ id: report.id, input },
				{
					onSuccess: (updated) => {
						setReport((previous) => ({
							...previous,
							name: input.name,
							description: input.description,
						}));
						setBaseline(snapshotEditableReport(submittedReport));
						setLocalError(null);
						setLastSavedAt(updated.updatedAt ? new Date(updated.updatedAt) : new Date());
						queryClient.setQueryData(biApi.reports.detail.queryOptions(updated.id).queryKey, updated);
						void queryClient.invalidateQueries(biApi.reports.pathFilter());
						toast.success("已保存报告");
					},
				},
			);
			return;
		}
		createMutation.mutate(input);
	}

	function handleClone() {
		if (cloneMutation.isPending) return;
		if (isDirty) {
			toast.info("请先保存当前修改后再复制");
			return;
		}
		if (!initialReport?.id) return;
		cloneMutation.mutate({ id: initialReport.id });
	}

	function handlePrint() {
		setPrintRequested(true);
		if (editableMode) onModeChange("preview");
	}

	const statusText = saving
		? "保存中…"
		: isDirty
			? "有未保存的修改"
			: lastSavedAt
				? `已保存 · ${formatLocalMinute(lastSavedAt)}`
				: isNew
					? "新建报告"
					: "已保存";

	const topbar = (
		<header className="flex min-h-14 shrink-0 flex-wrap items-center justify-between gap-2 border-b border-border bg-card px-3 py-2">
			<div className="flex min-w-0 flex-1 items-center gap-1.5">
				<Button
					type="button"
					variant="ghost"
					size="icon-sm"
					aria-label="返回报告列表"
					title="返回报告列表"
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
							aria-label={showLeftPanel ? "隐藏组件库" : "显示组件库"}
							title={showLeftPanel ? "隐藏组件库" : "显示组件库"}
							aria-pressed={showLeftPanel}
							className={showLeftPanel ? undefined : "text-muted-foreground"}
							onClick={() => setShowLeftPanel((visible) => !visible)}
						>
							<PanelLeft className="size-4" aria-hidden="true" />
						</Button>
						<Input
							value={report.name}
							aria-label="报告名称"
							placeholder="输入报告名称"
							autoComplete="off"
							maxLength={200}
							onChange={(event) =>
								patchReport((draft) => {
									draft.name = event.target.value;
								})
							}
							className="h-8 w-40 min-w-0 max-w-56 flex-1 border-transparent bg-transparent px-2 font-heading text-sm font-semibold shadow-none hover:border-border focus:border-primary/45"
						/>
					</>
				) : (
					<div className="flex min-w-0 items-center gap-2 px-1">
						<h1 className="truncate font-heading text-base font-semibold text-foreground">
							{report.name.trim() || "未命名报告"}
						</h1>
						<Tag
							variant="outline"
							className={cn(
								"shrink-0",
								report.share ? "border-transparent bg-hue-blue-soft text-hue-blue-fg" : "text-muted-foreground",
							)}
						>
							{report.share ? "已共享" : "私有"}
						</Tag>
					</div>
				)}
				<span
					className={cn(
						"hidden shrink-0 text-xs whitespace-nowrap min-[1400px]:inline",
						isDirty ? "text-warn-fg" : "text-muted-foreground",
					)}
				>
					{statusText}
				</span>
			</div>

			<div className="flex shrink-0 items-center justify-end gap-1 min-[1400px]:gap-1.5">
				<SheetTimeSearch value={searchTimeRange} onSearch={setSearchTimeRange} />
				{canEditReport ? (
					<Tabs
						variant="segmented"
						value={mode}
						onValueChange={(value) => {
							if (value === "edit" || value === "preview") onModeChange(value);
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
						只读预览
					</Tag>
				)}
				<Button type="button" size="sm" variant="outline" title="打印 / 导出 PDF（浏览器打印）" onClick={handlePrint}>
					<Printer className="size-3.5" aria-hidden="true" />
					打印
				</Button>
				{editableMode ? (
					<Button
						type="button"
						variant="ghost"
						size="icon-sm"
						aria-label={showRightPanel ? "隐藏属性面板" : "显示属性面板"}
						title={showRightPanel ? "隐藏属性面板" : "显示属性面板"}
						aria-pressed={showRightPanel}
						className={showRightPanel ? undefined : "text-muted-foreground"}
						onClick={() => setShowRightPanel((visible) => !visible)}
					>
						<PanelRight className="size-4" aria-hidden="true" />
					</Button>
				) : null}
				{editableMode ? (
					<Button type="button" size="sm" loading={saving} disabled={saving || !canEditReport} onClick={handleSave}>
						{saving ? null : <Save className="size-3.5" aria-hidden="true" />}
						保存
					</Button>
				) : null}
				{canCloneReport || canRemoveReport ? (
					<DropdownMenu>
						<DropdownMenuTrigger
							render={
								<Button
									type="button"
									variant="ghost"
									size="icon-sm"
									aria-label="更多操作"
									title="更多操作"
									disabled={cloneMutation.isPending || removeMutation.isPending}
								>
									<MoreHorizontal className="size-4" aria-hidden="true" />
								</Button>
							}
						/>
						<DropdownMenuContent align="end">
							{canCloneReport ? (
								<DropdownMenuItem onClick={handleClone}>
									<Copy className="size-3.5" aria-hidden="true" />
									复制报告
								</DropdownMenuItem>
							) : null}
							{canCloneReport && canRemoveReport ? <DropdownMenuSeparator /> : null}
							{canRemoveReport ? (
								<DropdownMenuItem variant="destructive" onClick={() => setShowDeleteDialog(true)}>
									<Trash2 className="size-3.5" aria-hidden="true" />
									删除报告
								</DropdownMenuItem>
							) : null}
						</DropdownMenuContent>
					</DropdownMenu>
				) : null}
			</div>
		</header>
	);

	return (
		<div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-card border border-border bg-card shadow-raise-1">
			{topbar}

			{localError ? (
				<div className="shrink-0 px-3 pt-2">
					<Alert variant="danger" title="无法保存">
						{localError}
					</Alert>
				</div>
			) : null}

			{editableMode ? (
				<div className="flex min-h-0 flex-1 overflow-hidden">
					{showLeftPanel ? (
						<aside className="flex min-h-0 w-60 shrink-0 flex-col overflow-hidden border-r border-border bg-card xl:w-[260px]">
							<ReportLeftPanel onAdd={(type) => addComponent(type)} disabled={!canEditReport} />
						</aside>
					) : null}
					<section className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
						<div className="flex h-9 shrink-0 items-center justify-between gap-2 border-b border-border bg-card px-3 text-[11px] text-muted-foreground">
							<div className="flex shrink-0 items-center gap-2 whitespace-nowrap">
								<span className="tabular-nums">{report.config.components.length} 个组件</span>
								{selectedIds.length > 0 ? <span className="tabular-nums">· 已选 {selectedIds.length}</span> : null}
								<span className="font-mono tabular-nums">
									{report.config.width}×{report.config.height}
								</span>
							</div>
							<span className="hidden min-w-0 truncate min-[1400px]:inline">
								拖拽移动 · 右下角缩放 · Delete 删除 · Ctrl/Cmd+滚轮缩放
							</span>
						</div>
						<ReportCanvas
							config={report.config}
							timeRange={searchTimeRange}
							selectedIds={selectedIds}
							onLayoutChange={applyReportLayout}
							onChangeSelection={setSelectedIds}
							onRemove={removeComponent}
							onDuplicate={duplicateComponent}
							onDropComponent={(type, position) => addComponent(type, position)}
							onPatchData={patchComponentData}
						/>
					</section>
					{showRightPanel ? (
						<aside className="flex min-h-0 w-[320px] shrink-0 flex-col overflow-hidden border-l border-border bg-card min-[1400px]:w-[340px]">
							<ReportRightPanel
								selected={selectedComponent}
								report={report}
								patchReport={patchReport}
								metrics={metrics}
								sheets={sheets}
								metricsLoading={metricsQuery.isPending}
								sheetsLoading={sheetsQuery.isPending}
								onDuplicateSelected={duplicateSelectedComponents}
								onRemoveSelected={removeSelectedComponents}
							/>
						</aside>
					) : null}
				</div>
			) : (
				<div className="flex min-h-0 flex-1 flex-col overflow-hidden">
					<ReportPreviewCanvas config={report.config} timeRange={searchTimeRange} />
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
				open={showDeleteDialog}
				onOpenChange={(open) => {
					if (!open && !removeMutation.isPending) setShowDeleteDialog(false);
				}}
				title={report.name.trim() ? `删除报告「${report.name.trim()}」？` : "删除报告"}
				description="删除后报告内的画布与组件配置将一并移除，此操作不可撤销。"
				isPending={removeMutation.isPending}
				onConfirm={() => {
					if (report.id) removeMutation.mutate({ id: report.id });
				}}
			/>
		</div>
	);
}
