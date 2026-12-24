import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
	CheckCircle2,
	ChevronDown,
	Download,
	FileSpreadsheet,
	FileText,
	GitMerge,
	ImageIcon,
	TriangleAlert,
	Upload,
} from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";

import { EmptyState } from "#/components/layout/empty-state";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { FileDropzone } from "#/components/modules/shared/file-dropzone";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { TableLoadingShell } from "#/components/modules/shared/table-kit";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Card, CardContent, CardHeader } from "#/components/ui/card";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { Progress } from "#/components/ui/progress";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import { toApiError } from "#/lib/api/error";
import {
	type ImportParseDatasetView,
	type ImportParseImage,
	type ImportParseMergeOverride,
	type ImportParseMergePlan,
	type ImportParseMergeSource,
	type ImportParseRow,
	type ImportParseSheet,
	type ImportParseSheetSetting,
	type ImportParseWarning,
	importParseApi,
	type ParseImportWorkbookResult,
} from "#/lib/api/import-parse";
import { PAGE_SIZES } from "#/lib/constants";
import { downloadXlsxBase64 } from "#/lib/download";
import { cn } from "#/lib/utils";
import { AttachmentFileViewer } from "./file-viewer";

const DEFAULT_PAGE_SIZE = 20;
/** 设置改动后的预览防抖:数字框连续输入时不反复请求服务端。 */
const PREVIEW_DEBOUNCE_MS = 350;

const CONFIDENCE_TAGS: Record<string, { label: string; className: string }> = {
	high: { label: "置信度高", className: "border-transparent bg-success-soft text-success-fg" },
	medium: { label: "建议确认", className: "border-transparent bg-warn-soft text-warn-fg" },
	low: { label: "需人工确认", className: "border-transparent bg-destructive/10 text-destructive" },
};

function formatFileSize(bytes: number): string {
	if (bytes >= 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
	if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KB`;
	return `${bytes} B`;
}

function sheetNameMentionsSummary(name: string): boolean {
	const compact = name.replace(/\s+/g, "");
	return ["汇总", "合计", "总计", "总表"].some((keyword) => compact.includes(keyword));
}

function sheetHeaderSignature(sheet: ImportParseSheet): string {
	// 与后端合并时的列头清洗口径一致：全半角归一、去除空白和零宽字符。
	return (sheet.headers ?? [])
		.map((header) => header.normalize("NFKC").replace(/[\s\u200b-\u200d\ufeff]/g, ""))
		.join("\u0000");
}

function shareIdenticalHeaders(sheets: ImportParseSheet[]): boolean {
	const included = sheets.filter((sheet) => sheet.included);
	if (included.length < 2) return false;
	const first = sheetHeaderSignature(included[0]);
	return included.every((sheet) => sheetHeaderSignature(sheet) === first);
}

function previewInputSignature(
	settings: ImportParseSheetSetting[],
	mergeSheets: boolean,
	excludeSummaryRows: boolean,
	mergeOverrides: ImportParseMergeOverride[],
): string {
	const overrides = [...mergeOverrides].sort(
		(left, right) => left.sheetIndex - right.sheetIndex || left.columnIndex - right.columnIndex,
	);
	return JSON.stringify({ sheets: settings, mergeSheets, excludeSummaryRows, mergeOverrides: overrides });
}

function detectedSheetSetting(sheet: ImportParseSheet): ImportParseSheetSetting {
	return {
		index: sheet.index,
		included: sheet.included,
		headerStartRow: sheet.headerStartRow,
		headerEndRow: sheet.headerEndRow,
		dataStartRow: sheet.dataStartRow,
		fillMerged: sheet.fillMerged,
	};
}

function findSheetSettingError(setting: ImportParseSheetSetting, sheet: ImportParseSheet): string | null {
	if (!setting.included) return null;
	if (sheet.rowCount === 0 || sheet.columnCount === 0) return `工作表「${sheet.name}」为空，不能导入`;
	if (setting.dataStartRow < 1 || setting.dataStartRow > sheet.rowCount) {
		return `工作表「${sheet.name}」的数据起始行应在第 1–${sheet.rowCount} 行之间`;
	}
	if (setting.headerStartRow === 0 && setting.headerEndRow === 0) return null;
	if (setting.headerStartRow < 1 || setting.headerEndRow < setting.headerStartRow) {
		return `工作表「${sheet.name}」的表头起始行应不小于 1，且不能超过表头结束行`;
	}
	if (setting.headerEndRow > sheet.rowCount) {
		return `工作表「${sheet.name}」的表头结束行不能超过第 ${sheet.rowCount} 行`;
	}
	if (setting.headerEndRow - setting.headerStartRow > 9) {
		return `工作表「${sheet.name}」最多支持连续 10 行表头`;
	}
	if (setting.dataStartRow <= setting.headerEndRow) {
		return `工作表「${sheet.name}」的数据起始行必须在表头结束行之后`;
	}
	return null;
}

function isDefaultSetting(setting: ImportParseSheetSetting, sheet: ImportParseSheet): boolean {
	const defaults = detectedSheetSetting(sheet);
	return (
		setting.included === defaults.included &&
		setting.headerStartRow === defaults.headerStartRow &&
		setting.headerEndRow === defaults.headerEndRow &&
		setting.dataStartRow === defaults.dataStartRow &&
		setting.fillMerged === defaults.fillMerged
	);
}

/**
 * Demo / 导入解析。
 *
 * 流程只有两步:上传即自动解析并生成预览 → 核对数据后确认导入。
 * 结构、表头、数据起始行这些设置在表格上方一条工具行内直接改,改动后自动刷新预览,
 * 不需要额外点「解析预览」。
 */
export function ImportParsePage() {
	const queryClient = useQueryClient();
	const [file, setFile] = useState<File | null>(null);
	const [progress, setProgress] = useState(0);
	const [error, setError] = useState<string | null>(null);
	const [parsed, setParsed] = useState<ParseImportWorkbookResult | null>(null);
	const [settings, setSettings] = useState<ImportParseSheetSetting[]>([]);
	const [activeSheet, setActiveSheet] = useState(0);
	const [view, setView] = useState<ImportParseDatasetView | null>(null);
	const [previewedSignature, setPreviewedSignature] = useState<string | null>(null);
	const [page, setPage] = useState(1);
	const [pageSize, setPageSize] = useState(DEFAULT_PAGE_SIZE);
	const [mergeSheets, setMergeSheets] = useState(false);
	const [excludeSummaryRows, setExcludeSummaryRows] = useState(true);
	const [warningsOpen, setWarningsOpen] = useState(false);
	const [attachmentOpen, setAttachmentOpen] = useState(false);
	const [planOpen, setPlanOpen] = useState(false);
	const [previewImage, setPreviewImage] = useState<ImportParseImage | null>(null);
	const [mergeOverrides, setMergeOverrides] = useState<ImportParseMergeOverride[]>([]);

	const latestPreviewInputRef = useRef<{
		settings: ImportParseSheetSetting[];
		mergeSheets: boolean;
		excludeSummaryRows: boolean;
		mergeOverrides: ImportParseMergeOverride[];
	}>({
		settings: [],
		mergeSheets: false,
		excludeSummaryRows: true,
		mergeOverrides: [],
	});
	const lastRequestedSignatureRef = useRef<string | null>(null);
	const previewStartedRef = useRef(false);

	latestPreviewInputRef.current = { settings, mergeSheets, excludeSummaryRows, mergeOverrides };
	const settingsSignature = useMemo(
		() => previewInputSignature(settings, mergeSheets, excludeSummaryRows, mergeOverrides),
		[settings, mergeSheets, excludeSummaryRows, mergeOverrides],
	);

	const parseMutation = useMutation({
		...importParseApi.parse.mutationOptions(),
		onSuccess: (result) => {
			setParsed(result);
			setSettings(result.sheets.map(detectedSheetSetting));
			const first = result.sheets.find((sheet) => sheet.included) ?? result.sheets[0];
			setActiveSheet(first?.index ?? 0);
			setView(null);
			setPreviewedSignature(null);
			lastRequestedSignatureRef.current = null;
			previewStartedRef.current = false;
			setExcludeSummaryRows(true);
			setMergeOverrides([]);
			setPlanOpen(false);
			setMergeSheets(shareIdenticalHeaders(result.sheets));
			setPage(1);
			setWarningsOpen(false);
			setPreviewImage(null);
			setError(null);
			setProgress(0);
		},
		onError: (caught) => {
			setError(toApiError(caught).message);
			setProgress(0);
		},
	});

	const previewMutation = useMutation({
		...importParseApi.previewDataset.mutationOptions(),
		onSuccess: (result, variables) => {
			const signature = previewInputSignature(
				variables.sheets,
				Boolean(variables.mergeSheets),
				Boolean(variables.excludeSummaryRows),
				variables.mergeOverrides ?? [],
			);
			// 连续改设置时只认最新一次结果,避免旧响应把新预览覆盖掉
			const latest = latestPreviewInputRef.current;
			if (
				signature !==
				previewInputSignature(latest.settings, latest.mergeSheets, latest.excludeSummaryRows, latest.mergeOverrides)
			) {
				return;
			}
			setView(result);
			setPreviewedSignature(signature);
			setPage(1);
			setError(null);
		},
		onError: (caught, variables) => {
			const signature = previewInputSignature(
				variables.sheets,
				Boolean(variables.mergeSheets),
				Boolean(variables.excludeSummaryRows),
				variables.mergeOverrides ?? [],
			);
			const latest = latestPreviewInputRef.current;
			if (
				signature !==
				previewInputSignature(latest.settings, latest.mergeSheets, latest.excludeSummaryRows, latest.mergeOverrides)
			) {
				return;
			}
			lastRequestedSignatureRef.current = null;
			setError(toApiError(caught).message);
		},
	});
	const previewMutate = previewMutation.mutate;

	const confirmMutation = useMutation({
		...importParseApi.confirmDataset.mutationOptions(),
		onSuccess: (result, variables) => {
			setView(result);
			setPage(result.page);
			setError(null);
			queryClient.setQueryData(
				importParseApi.dataset.queryKey(variables.datasetId, variables.sheetIndex, variables.page, variables.pageSize),
				result,
			);
			toast.success("已确认导入");
		},
		onError: (caught) => setError(toApiError(caught).message),
	});

	const exportMutation = useMutation({
		...importParseApi.exportDataset.mutationOptions(),
		onSuccess: (result) => {
			downloadXlsxBase64(result.fileBase64, result.fileName);
			toast.success("解析数据已导出");
		},
		onError: (caught) => toast.error("导出失败", { description: toApiError(caught).message }),
	});

	const sheetByIndex = useMemo(() => new Map((parsed?.sheets ?? []).map((sheet) => [sheet.index, sheet])), [parsed]);
	const activeSheetMeta = sheetByIndex.get(activeSheet) ?? parsed?.sheets[0] ?? null;
	const activeSetting = settings.find((setting) => setting.index === activeSheet) ?? null;

	const validationError = useMemo(() => {
		for (const setting of settings) {
			const sheet = sheetByIndex.get(setting.index);
			if (!sheet) continue;
			if (setting.included && mergeSheets && sheet.summary) {
				return `汇总表「${sheet.name}」需单独导入，请先关闭「合并为一张表」或取消勾选该表`;
			}
			const message = findSheetSettingError(setting, sheet);
			if (message) return message;
		}
		if (!settings.some((setting) => setting.included)) {
			const hasDataSheet = parsed?.sheets.some(
				(sheet) => sheet.rowCount > 0 && sheet.columnCount > 0 && sheet.dataStartRow <= sheet.rowCount,
			);
			return hasDataSheet ? "请至少选择一个工作表" : "工作簿中没有可导入的数据行";
		}
		return null;
	}, [settings, sheetByIndex, mergeSheets, parsed]);
	const activeSettingError =
		activeSheetMeta && activeSetting ? findSheetSettingError(activeSetting, activeSheetMeta) : null;

	const hasSettingChanges = useMemo(() => {
		if (!parsed) return false;
		return settings.some((setting) => {
			const sheet = sheetByIndex.get(setting.index);
			return sheet ? !isDefaultSetting(setting, sheet) : false;
		});
	}, [parsed, settings, sheetByIndex]);

	// 上传或改设置/合并开关后自动生成/刷新预览(首次立即执行,后续防抖)
	useEffect(() => {
		if (!parsed || validationError) return;
		const signature = previewInputSignature(settings, mergeSheets, excludeSummaryRows, mergeOverrides);
		if (signature === lastRequestedSignatureRef.current) return;
		const delay = previewStartedRef.current ? PREVIEW_DEBOUNCE_MS : 0;
		const timer = window.setTimeout(() => {
			lastRequestedSignatureRef.current = signature;
			previewStartedRef.current = true;
			setError(null);
			previewMutate({ sessionId: parsed.sessionId, sheets: settings, mergeSheets, excludeSummaryRows, mergeOverrides });
		}, delay);
		return () => window.clearTimeout(timer);
	}, [parsed, settings, mergeSheets, excludeSummaryRows, mergeOverrides, validationError, previewMutate]);

	const activeIncluded = Boolean(activeSetting?.included);
	const includedSheetCount = settings.filter((setting) => setting.included).length;
	const headersAligned = useMemo(() => {
		const included = settings
			.filter((setting) => setting.included)
			.map((setting) => sheetByIndex.get(setting.index))
			.filter((sheet): sheet is ImportParseSheet => Boolean(sheet));
		if (included.length < 2) return false;
		const first = sheetHeaderSignature(included[0]);
		return included.every((sheet) => sheetHeaderSignature(sheet) === first);
	}, [settings, sheetByIndex]);
	const previewSynced = previewedSignature === settingsSignature && !validationError;
	const datasetId = view?.datasetId ?? "";
	const datasetSheet = mergeSheets ? 0 : activeSheet;
	const tableHasData = mergeSheets || activeIncluded;

	const datasetQuery = useQuery({
		...importParseApi.dataset.queryOptions(datasetId, datasetSheet, page, pageSize),
		enabled: Boolean(datasetId) && previewSynced && tableHasData,
		placeholderData: keepPreviousData,
	});

	const datasetData = datasetQuery.data;
	const rowsReady =
		Boolean(datasetData) &&
		datasetData?.datasetId === view?.datasetId &&
		datasetData?.activeSheetIndex === datasetSheet;
	const currentView = datasetData && datasetData.datasetId === view?.datasetId ? datasetData : view;
	const report = currentView?.report ?? null;
	const warnings = report?.warnings ?? [];
	const mergePlan = currentView?.mergePlan ?? null;
	const activeDatasetSheet = currentView?.sheets.find((sheet) => sheet.index === datasetSheet) ?? null;
	const columns = activeDatasetSheet?.columns ?? [];
	const rows = rowsReady ? (datasetData?.rows ?? []) : [];
	const totalRows = activeDatasetSheet?.rowCount ?? 0;
	const confirmed = Boolean(currentView?.confirmed);

	const busy = parseMutation.isPending;
	const previewLoading = Boolean(parsed) && !previewSynced && !validationError;
	const tableBusy = datasetQuery.isFetching || previewLoading;
	const tableSkeleton = previewLoading || ((!rowsReady || datasetQuery.isPending) && tableHasData);

	const canViewPlan =
		Boolean(currentView) &&
		Boolean(parsed) &&
		previewSynced &&
		!validationError &&
		!previewMutation.isPending &&
		includedSheetCount > 0;

	const canExport =
		Boolean(view) &&
		Boolean(parsed) &&
		previewSynced &&
		!validationError &&
		!previewMutation.isPending &&
		!confirmMutation.isPending &&
		!exportMutation.isPending &&
		includedSheetCount > 0;

	const canConfirm =
		Boolean(view) &&
		!confirmed &&
		Boolean(parsed) &&
		previewSynced &&
		tableHasData &&
		includedSheetCount > 0 &&
		!validationError &&
		!previewMutation.isPending &&
		!confirmMutation.isPending;

	function uploadWorkbook(picked: File) {
		setFile(picked);
		setParsed(null);
		setProgress(0);
		setError(null);
		parseMutation.mutate({ file: picked, onProgress: setProgress });
	}

	function resetImportSession() {
		parseMutation.reset();
		previewMutation.reset();
		confirmMutation.reset();
		setFile(null);
		setProgress(0);
		setError(null);
		setParsed(null);
		setSettings([]);
		setActiveSheet(0);
		setView(null);
		setPreviewedSignature(null);
		setMergeSheets(false);
		setMergeOverrides([]);
		setExcludeSummaryRows(true);
		setPlanOpen(false);
		setPage(1);
		setPageSize(DEFAULT_PAGE_SIZE);
		setWarningsOpen(false);
		setAttachmentOpen(false);
		setPreviewImage(null);
		lastRequestedSignatureRef.current = null;
		previewStartedRef.current = false;
	}

	function refreshDatasetPreview() {
		if (!parsed || validationError) return;
		const signature = previewInputSignature(settings, mergeSheets, excludeSummaryRows, mergeOverrides);
		lastRequestedSignatureRef.current = signature;
		previewStartedRef.current = true;
		setError(null);
		previewMutate({ sessionId: parsed.sessionId, sheets: settings, mergeSheets, excludeSummaryRows, mergeOverrides });
	}

	function updateSheetSetting(index: number, patch: Partial<ImportParseSheetSetting>) {
		setSettings((prev) => prev.map((setting) => (setting.index === index ? { ...setting, ...patch } : setting)));
	}

	function restoreDetectedSettings() {
		if (!parsed) return;
		setSettings(parsed.sheets.map(detectedSheetSetting));
		setError(null);
	}

	function toggleSheetHeader(setting: ImportParseSheetSetting, sheet: ImportParseSheet, enabled: boolean) {
		if (!enabled) {
			updateSheetSetting(setting.index, { headerStartRow: 0, headerEndRow: 0 });
			return;
		}
		const headerStart = sheet.headerStartRow > 0 ? sheet.headerStartRow : 1;
		const headerEnd = sheet.headerEndRow >= headerStart ? sheet.headerEndRow : headerStart;
		updateSheetSetting(setting.index, {
			headerStartRow: headerStart,
			headerEndRow: headerEnd,
			dataStartRow: Math.max(setting.dataStartRow, headerEnd + 1),
		});
	}

	function confirmDataset() {
		if (!view || !canConfirm) return;
		setError(null);
		confirmMutation.mutate({ datasetId: view.datasetId, sheetIndex: datasetSheet, page, pageSize });
	}

	function applyMergeOverride(sheetIndex: number, columnIndex: number, value: string) {
		setMergeOverrides((previous) => {
			const next = previous.filter((item) => !(item.sheetIndex === sheetIndex && item.columnIndex === columnIndex));
			if (value === "ignore" || value === "separate") {
				next.push({ sheetIndex, columnIndex, action: value, targetLabel: "" });
			} else if (value.startsWith("map:")) {
				next.push({ sheetIndex, columnIndex, action: "map", targetLabel: value.slice(4) });
			}
			return next.sort((left, right) => left.sheetIndex - right.sheetIndex || left.columnIndex - right.columnIndex);
		});
	}

	const pageActions = parsed ? (
		<div className="flex flex-wrap items-center gap-2">
			<Button
				variant="outline"
				size="sm"
				disabled={!canExport}
				loading={exportMutation.isPending}
				onClick={() => exportMutation.mutate({ datasetId: view?.datasetId ?? "" })}
			>
				<Download className="size-3.5" /> 导出 Excel
			</Button>
			<Button variant="outline" size="sm" onClick={() => setAttachmentOpen(true)}>
				<FileText className="size-3.5" /> 查看原表
			</Button>
			<Button variant="outline" size="sm" onClick={resetImportSession}>
				<Upload className="size-3.5" /> 重新上传
			</Button>
			{confirmed ? (
				<Tag className="h-8 border-transparent bg-success-soft px-3 text-success-fg">
					<CheckCircle2 className="size-3.5" /> 已确认导入
				</Tag>
			) : (
				<Button size="sm" disabled={!canConfirm} loading={confirmMutation.isPending} onClick={confirmDataset}>
					<CheckCircle2 className="size-3.5" /> {confirmMutation.isPending ? "确认中…" : "确认导入"}
				</Button>
			)}
		</div>
	) : null;

	return (
		<PageFrame>
			<PageHeader
				title="导入解析"
				description="上传 Excel 工作簿后自动探测表头与数据起始行，并生成结构化数据预览；核对无误再确认导入。当前为测试阶段：解析会话与数据集只保存在服务端内存中，不落库。"
				actions={pageActions}
			/>

			{!parsed ? (
				<div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-5">
					<div className="max-w-lg space-y-1 text-center">
						<h2 className="font-heading text-base font-semibold text-foreground">上传 Excel 工作簿</h2>
						<p className="text-sm text-muted-foreground">自动探测表头与数据起始行，上传后直接生成数据预览。</p>
					</div>
					<div className="w-full max-w-2xl space-y-3">
						<FileDropzone
							onFile={uploadWorkbook}
							fileName={file?.name ?? null}
							onClear={
								busy
									? undefined
									: () => {
											setFile(null);
											setError(null);
											setProgress(0);
										}
							}
							disabled={busy}
							accept=".xlsx"
							maxSizeMb={100}
							icon={<FileSpreadsheet className="size-6 text-primary" />}
							className="[&>button]:min-h-64 [&>button]:justify-center [&>button]:gap-3 [&>button]:py-12 [&>button]:bg-card"
						/>
						{busy ? (
							<section aria-label="解析进度" className="space-y-1.5">
								<div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
									<span>{progress >= 100 ? "上传完成，正在解析工作簿…" : `正在上传 ${file?.name ?? "文件"}…`}</span>
									<span className="tabular-nums">{Math.max(0, Math.min(100, progress))}%</span>
								</div>
								<Progress value={progress} ariaLabel="上传解析进度" />
							</section>
						) : null}
						{error ? (
							<div role="alert">
								<Alert variant="danger">
									<div className="flex items-center justify-between gap-3">
										<span>{error}</span>
										{file ? (
											<Button variant="outline" size="xs" onClick={() => uploadWorkbook(file)}>
												重试
											</Button>
										) : null}
									</div>
								</Alert>
							</div>
						) : null}
					</div>
				</div>
			) : (
				<Card className="flex min-h-104 min-w-0 flex-1 flex-col gap-0 overflow-visible">
					<CardHeader className="shrink-0 space-y-3 px-4 pt-4 pb-3">
						<div className="flex min-w-0 items-center gap-2">
							<FileSpreadsheet className="size-4 shrink-0 text-muted-foreground" />
							<span className="min-w-0 truncate text-sm font-medium" title={parsed.fileName}>
								{parsed.fileName}
							</span>
							<span className="shrink-0 text-xs text-muted-foreground">
								{formatFileSize(parsed.fileSize)} · {parsed.sheets.length} 张工作表
								{report
									? ` · 导入 ${report.sheetIncluded}/${report.sheetTotal} 张 · ${report.rowTotal.toLocaleString()} 行${currentView?.merged ? " · 已合并" : ""}`
									: ""}
								{report && report.summaryRows > 0
									? excludeSummaryRows
										? ` · 已排除 ${report.summaryRows} 行合计`
										: ` · 含 ${report.summaryRows} 行合计`
									: ""}
							</span>
							{activeSheetMeta && activeSheetMeta.confidence !== "high" ? (
								<Tag
									className={cn(
										"ml-auto shrink-0",
										(CONFIDENCE_TAGS[activeSheetMeta.confidence] ?? CONFIDENCE_TAGS.low).className,
									)}
								>
									{(CONFIDENCE_TAGS[activeSheetMeta.confidence] ?? CONFIDENCE_TAGS.low).label}
								</Tag>
							) : null}
						</div>

						<div className="flex flex-wrap items-end justify-between gap-x-4 gap-y-2">
							{parsed.sheets.length > 1 ? (
								<div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-2">
									{mergeSheets ? <span className="pb-1.5 text-xs text-muted-foreground">工作表设置</span> : null}
									<Tabs
										variant="underline"
										value={String(activeSheet)}
										onValueChange={(value) => {
											setActiveSheet(Number(value));
											setPage(1);
										}}
										className="min-w-0 flex-1 gap-0"
									>
										<TabsList className="flex-nowrap overflow-x-auto">
											{parsed.sheets.map((sheet) => {
												const included = settings.find((setting) => setting.index === sheet.index)?.included;
												return (
													<TabsTrigger
														key={sheet.index}
														value={String(sheet.index)}
														className={cn(!included && "opacity-55")}
													>
														{sheet.name}
														{sheet.summary && !sheetNameMentionsSummary(sheet.name) ? (
															<span className="rounded bg-warn-soft px-1 text-[10px] font-medium text-warn-fg">
																汇总
															</span>
														) : null}
														<span className="text-xs text-muted-foreground tabular-nums">{sheet.rowCount}</span>
													</TabsTrigger>
												);
											})}
										</TabsList>
									</Tabs>
								</div>
							) : (
								<div className="min-w-0 flex-1" />
							)}
							<div className="flex flex-wrap items-end gap-x-4 gap-y-2">
								{report && report.summaryRows > 0 ? (
									<Switch
										checked={excludeSummaryRows}
										onCheckedChange={(checked) => {
											setExcludeSummaryRows(checked);
											setPage(1);
										}}
										label="排除合计行"
										title="各工作表末尾的合计/汇总行不进入数据预览与合并结果"
									/>
								) : null}
								{parsed.sheets.length > 1 ? (
									<>
										<Switch
											checked={mergeSheets}
											onCheckedChange={(checked) => {
												setMergeSheets(checked);
												setPage(1);
											}}
											label={headersAligned ? "合并为一张表 · 表头一致" : "合并为一张表"}
											title="把所有勾选的工作表合并成一张表，并新增「子表名称」列"
										/>
										<Button
											variant="outline"
											size="sm"
											disabled={!canViewPlan || !mergeSheets}
											title={mergeSheets ? "查看并调整各子表列到最终列的映射" : "开启合并后可调整合并参数"}
											onClick={() => setPlanOpen(true)}
										>
											<GitMerge className="size-3.5" /> 合并参数
										</Button>
									</>
								) : null}
							</div>
						</div>
						{activeSheetMeta && activeSetting ? (
							<div className="space-y-1.5">
								<SheetSettingsRow
									sheet={activeSheetMeta}
									setting={activeSetting}
									invalid={Boolean(activeSettingError)}
									canRestore={hasSettingChanges}
									onChange={(patch) => updateSheetSetting(activeSheetMeta.index, patch)}
									onToggleHeader={(enabled) => toggleSheetHeader(activeSetting, activeSheetMeta, enabled)}
									onRestore={restoreDetectedSettings}
								/>
								{activeSheetMeta.summary ? (
									<p className="text-xs text-muted-foreground">
										识别为汇总表，默认不参与合并导入；如需单独导入，先关闭「合并为一张表」再开启「导入此表」。
									</p>
								) : null}
								{activeSettingError ? (
									<p role="alert" className="text-xs text-destructive">
										{activeSettingError}
									</p>
								) : null}
								{!activeSettingError && validationError ? (
									<p role="alert" className="text-xs text-destructive">
										{validationError}
									</p>
								) : null}
								{activeSheetMeta.reasons.length > 0 && activeSheetMeta.confidence !== "high" ? (
									<p className="line-clamp-1 text-xs text-muted-foreground" title={activeSheetMeta.reasons.join("；")}>
										{activeSheetMeta.reasons.join("；")}
									</p>
								) : null}
							</div>
						) : null}

						{error && parsed ? (
							<div role="alert">
								<Alert variant="danger">
									<div className="flex items-center justify-between gap-3">
										<span>{error}</span>
										<Button variant="outline" size="xs" onClick={refreshDatasetPreview}>
											重试预览
										</Button>
									</div>
								</Alert>
							</div>
						) : null}

						{warnings.length > 0 ? (
							<div className="space-y-2">
								<button
									type="button"
									aria-expanded={warningsOpen}
									onClick={() => setWarningsOpen((open) => !open)}
									className="inline-flex items-center gap-1.5 rounded-md text-xs font-medium text-warn-fg transition-colors duration-150 ease-brand hover:underline"
								>
									<TriangleAlert className="size-3.5" aria-hidden />
									解析提示 {warnings.length} 条
									<ChevronDown
										className={cn(
											"size-3.5 transition-transform duration-150 ease-brand",
											warningsOpen && "rotate-180",
										)}
										aria-hidden
									/>
								</button>
								{warningsOpen ? (
									<Alert variant="warn" className="py-1.5">
										<ul className="max-h-28 space-y-1 overflow-y-auto text-xs">
											{warnings.map((warning) => (
												<WarningItem
													key={`${warning.sheet}-${warning.row}-${warning.code}-${warning.message}`}
													warning={warning}
												/>
											))}
										</ul>
									</Alert>
								) : null}
							</div>
						) : null}
					</CardHeader>

					<CardContent className="flex min-h-0 flex-1 flex-col px-4 pb-2">
						{datasetQuery.isError ? (
							<div role="alert" className="pb-2">
								<Alert variant="danger">
									<div className="flex items-center justify-between gap-3">
										<span>{toApiError(datasetQuery.error).message}</span>
										<Button variant="outline" size="xs" onClick={() => void datasetQuery.refetch()}>
											重试
										</Button>
									</div>
								</Alert>
							</div>
						) : null}
						{!mergeSheets &&
						activeSheetMeta &&
						(activeSheetMeta.rowCount === 0 ||
							activeSheetMeta.columnCount === 0 ||
							activeSheetMeta.dataStartRow > activeSheetMeta.rowCount) ? (
							<EmptyState
								bare
								className="flex-1 py-0"
								title="此工作表没有可导入的数据行"
								description="工作表为空，或只有表头没有数据行。"
								icon={<FileSpreadsheet className="size-5" />}
							/>
						) : !mergeSheets && activeSetting && !activeSetting.included ? (
							<EmptyState
								bare
								className="flex-1 py-0"
								title="此工作表未选择导入"
								description="在上方开启「导入此表」后，会自动生成数据预览。"
								icon={<FileSpreadsheet className="size-5" />}
							/>
						) : validationError ? (
							<div className="flex flex-1 items-center justify-center rounded-xl border border-dashed border-border px-6 text-center text-sm text-muted-foreground">
								解析设置存在错误，修正后会自动刷新预览。
							</div>
						) : (
							<TableLoadingShell fill busy={tableBusy} showSkeleton={tableSkeleton} minHeight={220}>
								{columns.length === 0 && tableSkeleton ? (
									<span className="sr-only">正在生成预览</span>
								) : (
									<DatasetTable columns={columns} rows={rows} onImagePreview={setPreviewImage} />
								)}
							</TableLoadingShell>
						)}
					</CardContent>

					{tableHasData && !validationError && totalRows > PAGE_SIZES[0] ? (
						<div className="shrink-0 border-t border-border px-4">
							<PaginationControl
								page={page}
								pageSize={pageSize}
								total={totalRows}
								onPageChange={setPage}
								onPageSizeChange={(next) => {
									setPageSize(next);
									setPage(1);
								}}
							/>
						</div>
					) : null}
				</Card>
			)}

			<Dialog open={attachmentOpen} onOpenChange={setAttachmentOpen}>
				<DialogContent className={`${DIALOG_FIT} h-[85vh] sm:max-w-5xl`}>
					<DialogHeader className="shrink-0">
						<DialogTitle className="min-w-0 truncate">原表预览 · {file?.name}</DialogTitle>
						<DialogDescription>直接预览本地原始工作簿，用于核对表头与合并单元格。</DialogDescription>
					</DialogHeader>
					<DialogBody className="min-h-0 flex-1 overflow-hidden">
						{file ? (
							<div className="h-full min-h-64 overflow-hidden rounded-md border border-border bg-background">
								<AttachmentFileViewer file={file} />
							</div>
						) : null}
					</DialogBody>
				</DialogContent>
			</Dialog>

			<Dialog
				open={Boolean(previewImage)}
				onOpenChange={(open) => {
					if (!open) setPreviewImage(null);
				}}
			>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
					<DialogHeader className="shrink-0">
						<DialogTitle className="min-w-0 truncate">{previewImage?.name || "单元格图片"}</DialogTitle>
						<DialogDescription>来自 Excel 单元格的原始图片（已存入文件服务）。</DialogDescription>
					</DialogHeader>
					<DialogBody className="flex min-h-0 flex-1 items-center justify-center overflow-auto rounded-md border border-border bg-secondary/40 p-2">
						{previewImage?.url ? (
							<img
								src={previewImage.url}
								alt={previewImage.name || "单元格图片"}
								className="max-h-[65vh] max-w-full rounded-md object-contain"
							/>
						) : (
							<span className="text-sm text-muted-foreground">图片地址暂不可用</span>
						)}
					</DialogBody>
				</DialogContent>
			</Dialog>

			<Dialog open={planOpen} onOpenChange={setPlanOpen}>
				<DialogContent className={`${DIALOG_FIT} sm:max-w-5xl`}>
					<DialogHeader className="shrink-0">
						<DialogTitle>合并参数</DialogTitle>
						<DialogDescription>
							当前合并方案已按现有设置填充；调整某张子表某列的映射后会自动刷新预览。
						</DialogDescription>
					</DialogHeader>
					<DialogBody className="space-y-4 pr-1">
						{mergePlan ? (
							<MergePlanView plan={mergePlan} mergeOverrides={mergeOverrides} onOverride={applyMergeOverride} />
						) : (
							<p className="text-sm text-muted-foreground">开启「合并为一张表」后会在这里显示合并参数。</p>
						)}
					</DialogBody>
				</DialogContent>
			</Dialog>
		</PageFrame>
	);
}

/** 表头 / 数据起始行 / 合并填充 —— 压在表格上方的一行紧凑设置。 */
function SheetSettingsRow({
	sheet,
	setting,
	invalid,
	canRestore,
	onChange,
	onToggleHeader,
	onRestore,
}: {
	sheet: ImportParseSheet;
	setting: ImportParseSheetSetting;
	invalid: boolean;
	canRestore: boolean;
	onChange: (patch: Partial<ImportParseSheetSetting>) => void;
	onToggleHeader: (enabled: boolean) => void;
	onRestore: () => void;
}) {
	const hasHeader = setting.headerStartRow > 0 || setting.headerEndRow > 0;
	const disabled = !setting.included;
	const maxRow = Math.max(1, sheet.rowCount);
	const emptySheet = sheet.rowCount === 0 || sheet.columnCount === 0 || sheet.dataStartRow > sheet.rowCount;

	function parseRowNumber(value: string): number {
		const parsed = Number(value);
		if (!Number.isFinite(parsed)) return 0;
		return Math.max(0, Math.min(maxRow, Math.round(parsed)));
	}

	const inputClass = "h-7 w-14 px-1 text-center text-xs tabular-nums";

	return (
		<div className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-md bg-secondary/60 px-3 py-2">
			<Switch
				checked={setting.included}
				disabled={emptySheet}
				onCheckedChange={(checked) => onChange({ included: checked })}
				label="导入此表"
			/>
			{setting.included ? (
				<>
					<Switch checked={hasHeader} disabled={disabled} onCheckedChange={onToggleHeader} label="有表头" />
					<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
						{hasHeader ? (
							<>
								表头
								<Input
									type="number"
									min={1}
									max={maxRow}
									aria-label="表头起始行"
									aria-invalid={invalid}
									disabled={disabled}
									value={setting.headerStartRow}
									onChange={(event) => onChange({ headerStartRow: parseRowNumber(event.target.value) })}
									className={inputClass}
								/>
								–
								<Input
									type="number"
									min={1}
									max={maxRow}
									aria-label="表头结束行"
									aria-invalid={invalid}
									disabled={disabled}
									value={setting.headerEndRow}
									onChange={(event) => onChange({ headerEndRow: parseRowNumber(event.target.value) })}
									className={inputClass}
								/>
								行
							</>
						) : (
							"无表头，按列字母解析"
						)}
					</span>
					<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
						数据从
						<Input
							type="number"
							min={1}
							max={maxRow}
							aria-label="数据起始行"
							aria-invalid={invalid}
							disabled={disabled}
							value={setting.dataStartRow}
							onChange={(event) => onChange({ dataStartRow: parseRowNumber(event.target.value) })}
							className={inputClass}
						/>
						行开始
					</span>
					<Switch
						checked={setting.fillMerged}
						disabled={disabled}
						onCheckedChange={(checked) => onChange({ fillMerged: checked })}
						label="填充合并单元格"
					/>
				</>
			) : null}
			{canRestore ? (
				<ActionButton className="ml-auto" onClick={onRestore}>
					恢复识别
				</ActionButton>
			) : null}
		</div>
	);
}

function DatasetTable({
	columns,
	rows,
	onImagePreview,
}: {
	columns: { key: string; label: string }[];
	rows: ImportParseRow[];
	onImagePreview: (image: ImportParseImage) => void;
}) {
	return (
		<Table>
			<TableHeader>
				<TableRow>
					<TableHead className="w-14">行号</TableHead>
					{columns.map((column) => (
						<TableHead key={column.key} className="max-w-[14rem] truncate" title={column.label}>
							{column.label}
						</TableHead>
					))}
				</TableRow>
			</TableHeader>
			<TableBody className="stagger">
				{rows.length === 0 ? (
					<TableRow>
						<TableCell colSpan={columns.length + 1} className="h-24 text-center text-muted-foreground">
							当前工作表没有可导入的数据行
						</TableCell>
					</TableRow>
				) : (
					rows.map((row) => {
						const flagged = row.flags.length > 0;
						const sheetName = columns[0]?.key === "sheet_name" ? (row.cells[0]?.text ?? "") : "";
						return (
							<TableRow key={`${sheetName}-${row.excelRow}`} className={cn(flagged && "bg-warn-soft/30")}>
								<TableCell className="align-top font-mono text-xs text-muted-foreground">{row.excelRow}</TableCell>
								{columns.map((column, columnIndex) => {
									const cell = row.cells[columnIndex] ?? null;
									const value = cell?.text ?? "";
									const images = cell?.images ?? [];
									return (
										<TableCell
											key={column.key}
											className="max-w-[24rem] align-top text-xs"
											title={flagged ? row.flags.join("、") : undefined}
										>
											{images.length > 0 ? (
												<div className="flex flex-wrap gap-1.5">
													{images.map((image) => (
														<ImportImageThumb
															key={`${column.key}-${image.fileId}-${image.name}-${image.url}`}
															image={image}
															onOpen={() => onImagePreview(image)}
														/>
													))}
												</div>
											) : null}
											{value ? (
												<span
													className={cn(
														"line-clamp-2 whitespace-pre-wrap break-words",
														images.length > 0 && "mt-1 block",
													)}
												>
													{value}
												</span>
											) : images.length === 0 ? (
												<span className="text-muted-foreground">—</span>
											) : null}
										</TableCell>
									);
								})}
							</TableRow>
						);
					})
				)}
			</TableBody>
		</Table>
	);
}

function ImportImageThumb({ image, onOpen }: { image: ImportParseImage; onOpen: () => void }) {
	const [broken, setBroken] = useState(false);
	// presigned 地址刷新后允许重新尝试加载
	// biome-ignore lint/correctness/useExhaustiveDependencies: 地址变化时重置破图状态
	useEffect(() => setBroken(false), [image.url]);
	const usable = Boolean(image.url) && !broken;
	return (
		<button
			type="button"
			onClick={onOpen}
			title={`查看图片${image.name ? `：${image.name}` : ""}`}
			aria-label="查看图片"
			className="flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-md border border-border bg-muted transition-[border-color,box-shadow] duration-150 ease-brand hover:border-border-strong hover:shadow-raise-1"
		>
			{usable ? (
				<img
					src={image.url}
					alt={image.name || "单元格图片"}
					loading="lazy"
					className="size-full object-cover"
					onError={() => setBroken(true)}
				/>
			) : (
				<ImageIcon className="size-4 text-muted-foreground" aria-hidden />
			)}
		</button>
	);
}

function WarningItem({ warning }: { warning: ImportParseWarning }) {
	return (
		<li className="flex items-start gap-1.5 text-foreground">
			<span className="mt-0.5 text-warn-fg">•</span>
			<span>
				<span className="font-medium">「{warning.sheet}」</span>
				{warning.row ? `第 ${warning.row} 行：` : "："}
				{warning.message}
			</span>
		</li>
	);
}

const PROFILE_TYPE_LABELS: Record<string, string> = {
	text: "文本",
	number: "数字",
	date: "日期",
	image: "图片",
	empty: "空列",
};

const MERGE_MATCH_LABELS: Record<string, string> = {
	header: "同名表头",
	"header-normalized": "清洗后同名",
	manual: "手动指定",
	"ignored-empty": "空列忽略",
	"ignored-manual": "手动忽略",
};

function profileTypeLabel(type: string): string {
	return PROFILE_TYPE_LABELS[type] ?? type;
}

function columnLetter(index: number): string {
	let value = index + 1;
	let result = "";
	while (value > 0) {
		const remainder = (value - 1) % 26;
		result = String.fromCharCode(65 + remainder) + result;
		value = Math.floor((value - 1) / 26);
	}
	return result;
}

/** 源列列头归一：全半角统一、去掉零宽字符、折叠空白（用于跨子表同名匹配）。 */
function normalizeMergeSourceLabel(label: string): string {
	return label
		.normalize("NFKC")
		.replace(/[\u200b-\u200d\ufeff]/g, "")
		.replace(/\s+/g, " ")
		.trim();
}

function profileMetaText(profile: { type: string; nonEmpty: number; unique: number }, totalRows?: number): string {
	const parts = [`类型 ${profileTypeLabel(profile.type)}`];
	parts.push(totalRows !== undefined ? `非空 ${profile.nonEmpty}/${totalRows}` : `非空 ${profile.nonEmpty}`);
	parts.push(`去重 ${profile.unique}`);
	return parts.join(" · ");
}

function MergeSampleLine({ samples }: { samples: string[] }) {
	const preview = samples.slice(0, 3);
	return (
		<div className="flex min-w-0 items-baseline gap-1.5 text-xs text-muted-foreground">
			<span className="shrink-0">示例</span>
			{preview.length > 0 ? (
				<span className="line-clamp-2 min-w-0 break-words" title={samples.join("、")}>
					{preview.join("、")}
				</span>
			) : (
				<span>无示例</span>
			)}
		</div>
	);
}

function sourceOverrideValue(
	overrides: ImportParseMergeOverride[],
	sheetIndex: number,
	source: ImportParseMergeSource,
): string {
	const override = overrides.find(
		(entry) => entry.sheetIndex === sheetIndex && entry.columnIndex === source.columnIndex,
	);
	if (override) return override.action === "map" ? `map:${override.targetLabel}` : override.action;
	if (!source.targetKey) return "ignore";
	return `map:${source.targetLabel}`;
}

function MergeOverrideSelect({
	sheetIndex,
	columnIndex,
	plan,
	value,
	onOverride,
}: {
	sheetIndex: number;
	columnIndex: number;
	plan: ImportParseMergePlan;
	value: string;
	onOverride: (sheetIndex: number, columnIndex: number, value: string) => void;
}) {
	const targetItems = plan.columns
		.map((column, index) => ({ column, index }))
		.filter(({ column }) => column.key !== "sheet_name")
		.map(({ column, index }) => ({
			value: `map:${column.label}`,
			label: `合并到 ${columnLetter(index)}「${column.label}」`,
		}));
	const items = [
		{ value: "auto", label: "自动匹配" },
		...targetItems,
		{ value: "separate", label: "独立成列" },
		{ value: "ignore", label: "忽略此列" },
	];
	return (
		<Select
			items={items}
			value={value}
			onValueChange={(next) => {
				if (typeof next === "string") onOverride(sheetIndex, columnIndex, next);
			}}
		>
			<SelectTrigger size="sm" className="w-44 shrink-0">
				<SelectValue />
			</SelectTrigger>
			<SelectContent>
				<SelectItem value="auto">自动匹配</SelectItem>
				{targetItems.map((item) => (
					<SelectItem key={item.value} value={item.value}>
						{item.label}
					</SelectItem>
				))}
				<SelectItem value="separate">独立成列</SelectItem>
				<SelectItem value="ignore">忽略此列</SelectItem>
			</SelectContent>
		</Select>
	);
}

function MergePlanView({
	plan,
	mergeOverrides,
	onOverride,
}: {
	plan: ImportParseMergePlan;
	mergeOverrides: ImportParseMergeOverride[];
	onOverride: (sheetIndex: number, columnIndex: number, value: string) => void;
}) {
	const [sheetFilter, setSheetFilter] = useState("all");
	const finalIndexByKey = useMemo(() => {
		const map = new Map<string, number>();
		plan.columns.forEach((column, index) => {
			map.set(column.key, index);
		});
		return map;
	}, [plan.columns]);
	const selectedSheet =
		sheetFilter === "all" ? null : (plan.sheets.find((sheet) => String(sheet.sheetIndex) === sheetFilter) ?? null);
	const sheetFilterItems = useMemo(
		() => [
			{ value: "all", label: `全部子表（${plan.sheets.length}）` },
			...plan.sheets.map((sheet) => ({ value: String(sheet.sheetIndex), label: sheet.sheetName })),
		],
		[plan.sheets],
	);
	const sourcesByTarget = useMemo(() => {
		const grouped = new Map<string, ImportParseMergeSource[]>();
		if (!selectedSheet) return grouped;
		for (const source of selectedSheet.columns) {
			if (!source.targetKey) continue;
			const list = grouped.get(source.targetKey);
			if (list) list.push(source);
			else grouped.set(source.targetKey, [source]);
		}
		return grouped;
	}, [selectedSheet]);
	const ignoredSources = useMemo(
		() => (selectedSheet ? selectedSheet.columns.filter((source) => !source.targetKey) : []),
		[selectedSheet],
	);

	function mappingText(source: ImportParseMergeSource): string {
		const origin = `${columnLetter(source.columnIndex)}列「${source.sourceLabel}」`;
		if (!source.targetKey) {
			return `${origin} → 忽略${source.match === "ignored-empty" ? "（空列）" : ""}`;
		}
		const finalIndex = finalIndexByKey.get(source.targetKey) ?? 0;
		return `${origin} → 最终 ${columnLetter(finalIndex)}「${source.targetLabel}」`;
	}

	function applyOverrideToOtherSheets(source: ImportParseMergeSource, value: string) {
		if (!selectedSheet) return;
		const sourceKey = normalizeMergeSourceLabel(source.sourceLabel);
		let matchedCount = 0;
		for (const sheet of plan.sheets) {
			if (sheet.sheetIndex === selectedSheet.sheetIndex) continue;
			for (const candidate of sheet.columns) {
				if (normalizeMergeSourceLabel(candidate.sourceLabel) !== sourceKey) continue;
				onOverride(sheet.sheetIndex, candidate.columnIndex, value);
				matchedCount += 1;
			}
		}
		if (matchedCount === 0) {
			toast.info("其它子表无同名列");
			return;
		}
		toast.success(`已应用到 ${matchedCount} 个同名列`);
	}

	function renderSourceRow(source: ImportParseMergeSource) {
		if (!selectedSheet) return null;
		const overrideValue = sourceOverrideValue(mergeOverrides, selectedSheet.sheetIndex, source);
		return (
			<div key={source.columnIndex} className="flex flex-wrap items-start gap-x-3 gap-y-2 px-3 py-2">
				<div className="min-w-0 flex-1 space-y-1">
					<div className="flex flex-wrap items-center gap-1.5 text-xs">
						<span className="font-mono text-[10px] text-muted-foreground">{columnLetter(source.columnIndex)}列</span>
						<span className="font-medium text-foreground">{source.sourceLabel}</span>
						<Tag variant="outline">{MERGE_MATCH_LABELS[source.match] ?? source.match}</Tag>
						{source.confidence > 0 ? (
							<span className="tabular-nums text-muted-foreground">置信度 {Math.round(source.confidence * 100)}%</span>
						) : null}
					</div>
					<MergeSampleLine samples={source.profile.samples} />
					<p className="text-xs text-muted-foreground">{profileMetaText(source.profile, selectedSheet.rowCount)}</p>
				</div>
				<div className="flex shrink-0 flex-wrap items-center gap-2">
					<MergeOverrideSelect
						sheetIndex={selectedSheet.sheetIndex}
						columnIndex={source.columnIndex}
						plan={plan}
						value={overrideValue}
						onOverride={onOverride}
					/>
					<ActionButton
						title="按同名列把当前映射同步到其它子表"
						onClick={() => applyOverrideToOtherSheets(source, overrideValue)}
					>
						应用到全部
					</ActionButton>
				</div>
			</div>
		);
	}

	return (
		<div className="space-y-4">
			<div className="flex flex-wrap items-center gap-2">
				<Tag variant="outline">{plan.sheetCount} 张子表</Tag>
				<Tag variant="outline">{plan.templateCount} 种表头模板</Tag>
				<Tag variant="outline">最终 {plan.columns.length} 列</Tag>
				{plan.ignoredCount > 0 ? <Tag variant="outline">忽略 {plan.ignoredCount} 列</Tag> : null}
			</div>

			<section className="space-y-2">
				<h3 className="text-xs font-medium text-muted-foreground">最终列与行数</h3>
				<div className="flex flex-wrap gap-1.5">
					{plan.columns.map((column, index) => (
						<div
							key={column.key}
							className="flex items-baseline gap-1.5 rounded-md border border-border bg-secondary/40 px-2 py-1 text-xs"
							title={column.warnings.join("；") || undefined}
						>
							<span className="font-mono text-[10px] text-muted-foreground">{columnLetter(index)}</span>
							<span className="font-medium text-foreground">{column.label}</span>
							<span className="text-muted-foreground tabular-nums">
								{column.filledRows}/{column.totalRows} 行
							</span>
							{column.sourceCount > 0 ? (
								<span className="text-muted-foreground">· {column.sourceCount} 来源</span>
							) : null}
						</div>
					))}
				</div>
			</section>

			<section className="space-y-2">
				<div className="flex flex-wrap items-center justify-between gap-2">
					<h3 className="text-xs font-medium text-muted-foreground">子表列映射</h3>
					<Select
						items={sheetFilterItems}
						value={sheetFilter}
						onValueChange={(next) => {
							if (typeof next === "string") setSheetFilter(next);
						}}
					>
						<SelectTrigger size="sm" className="w-56">
							<SelectValue />
						</SelectTrigger>
						<SelectContent>
							{sheetFilterItems.map((item) => (
								<SelectItem key={item.value} value={item.value}>
									{item.label}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				</div>

				{selectedSheet ? (
					<div className="space-y-4">
						<div className="divide-y divide-border rounded-md border border-border">
							<div className="hidden gap-4 bg-secondary/40 px-3 py-2 text-xs font-medium text-muted-foreground sm:grid sm:grid-cols-[minmax(0,13rem)_minmax(0,1fr)]">
								<span>最终列</span>
								<span>本表来源列</span>
							</div>
							{plan.columns.map((column, index) => {
								const sources = sourcesByTarget.get(column.key) ?? [];
								return (
									<div
										key={column.key}
										className="grid gap-3 px-3 py-3 sm:grid-cols-[minmax(0,13rem)_minmax(0,1fr)] sm:gap-4"
									>
										<div className="min-w-0 space-y-1" title={column.warnings.join("；") || undefined}>
											<div className="flex flex-wrap items-center gap-1.5 text-xs">
												<span className="font-mono text-[10px] text-muted-foreground">{columnLetter(index)}</span>
												<span className="font-medium text-foreground">{column.label}</span>
												<span className="text-muted-foreground tabular-nums">
													{column.filledRows}/{column.totalRows} 行
												</span>
											</div>
											<MergeSampleLine samples={column.samples} />
										</div>
										<div className="min-w-0 space-y-2">
											{sources.length > 0 ? (
												sources.map((source) => (
													<div key={source.columnIndex} className="rounded-md bg-secondary/50">
														{renderSourceRow(source)}
													</div>
												))
											) : (
												<div className="flex min-h-10 items-center rounded-md border border-dashed border-border px-3 text-xs text-muted-foreground">
													本表无来源
												</div>
											)}
										</div>
									</div>
								);
							})}
						</div>

						{ignoredSources.length > 0 ? (
							<div className="space-y-2">
								<h4 className="text-xs font-medium text-muted-foreground">未映射 / 已忽略</h4>
								<div className="divide-y divide-border rounded-md border border-border">
									{ignoredSources.map((source) => renderSourceRow(source))}
								</div>
							</div>
						) : null}
					</div>
				) : (
					<div className="max-h-[22rem] divide-y divide-border overflow-y-auto rounded-md border border-border">
						{plan.sheets.map((sheet) => (
							<div key={sheet.sheetIndex} className="space-y-1 px-3 py-2">
								<div className="flex items-center justify-between gap-2">
									<button
										type="button"
										className="text-xs font-medium text-foreground hover:text-primary hover:underline"
										title="只看这张子表的映射"
										onClick={() => setSheetFilter(String(sheet.sheetIndex))}
									>
										{sheet.sheetName}
									</button>
									<span className="text-xs text-muted-foreground tabular-nums">
										{sheet.rowCount} 行 · {sheet.columns.length} 列
									</span>
								</div>
								<p className="text-xs leading-relaxed text-muted-foreground">
									{sheet.columns.map((source) => mappingText(source)).join(" · ")}
								</p>
							</div>
						))}
					</div>
				)}
			</section>
		</div>
	);
}
