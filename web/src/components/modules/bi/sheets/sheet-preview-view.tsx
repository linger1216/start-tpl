import { useQuery } from "@tanstack/react-query";
import { Download } from "lucide-react";
import { useMemo, useState } from "react";
import { toast } from "sonner";
import { Button } from "#/components/ui/button";
import { Tag } from "#/components/ui/tag";
import {
	biApi,
	type MetricRow,
	type PreviewRow,
	type SheetColumnConfig,
	type SheetTotalConfig,
	type TimeRange,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import {
	createDefaultSheetAppearance,
	defaultBiTimeRange as defaultSheetTimeRange,
	readBiSheetAppearance,
	SHEET_APPEARANCE_READ_OPTIONS,
	type SheetAppearanceConfig,
} from "../shared/model";
import { exportSheetExcel } from "./excel";
import { SheetCanvas } from "./sheet-canvas";
import { SheetTimeSearch } from "./sheet-time-search";
import { buildSheetPreviewSpecs } from "./sheet-view";

/**
 * 报表只读预览视图 —— 可独立复用(编辑器预览 / 报告嵌入):
 * 时间搜索 + 导出 + 只读制表画布;未传外部 rows/totals 时自己按当前列配置查询。
 */
export function SheetPreviewView({
	columns,
	appearance,
	total,
	metricSummaries,
	toolbar = true,
	initialTimeRange,
	timeRange,
	onTimeRangeChange,
	rows: externalRows,
	totals: externalTotals,
	loading: externalLoading,
	error: externalError,
	onRetry,
	fileName = "报表数据",
}: {
	columns: SheetColumnConfig[];
	appearance?: SheetAppearanceConfig | Record<string, unknown>;
	total: SheetTotalConfig;
	metricSummaries?: MetricRow[];
	toolbar?: boolean;
	initialTimeRange?: TimeRange;
	/** 受控时间范围(编辑器顶部/预览共用时传入) */
	timeRange?: TimeRange;
	onTimeRangeChange?: (next: TimeRange) => void;
	/** 外部传入查询结果(调用方已查 preview 时避免重复请求) */
	rows?: Record<string, PreviewRow[]>;
	totals?: Record<string, PreviewRow>;
	loading?: boolean;
	error?: string | null;
	onRetry?: () => void;
	fileName?: string;
}) {
	const [internalTime, setInternalTime] = useState<TimeRange>(() => initialTimeRange ?? defaultSheetTimeRange());
	const activeTime = timeRange ?? internalTime;
	const resolvedAppearance = useMemo(
		() => readBiSheetAppearance(appearance, createDefaultSheetAppearance(), SHEET_APPEARANCE_READ_OPTIONS),
		[appearance],
	);
	const specs = useMemo(() => buildSheetPreviewSpecs(columns, activeTime), [columns, activeTime]);
	const hasExternalRows = externalRows !== undefined;
	const previewQuery = useQuery({
		...biApi.sheets.preview.queryOptions({ columns: specs, total }),
		enabled: !hasExternalRows && specs.length > 0,
	});
	const rows = externalRows ?? previewQuery.data?.rows ?? {};
	const totals = externalTotals ?? previewQuery.data?.totals ?? {};
	const loading = externalLoading ?? (!hasExternalRows && specs.length > 0 && previewQuery.isLoading);
	const queryError = !hasExternalRows && previewQuery.isError ? toApiError(previewQuery.error).message : null;
	const error = externalError ?? queryError;
	const retry = onRetry ?? (() => void previewQuery.refetch());
	const [exporting, setExporting] = useState(false);

	function changeTime(next: TimeRange) {
		if (timeRange === undefined) setInternalTime(next);
		onTimeRangeChange?.(next);
	}

	async function handleExport() {
		if (loading || exporting) return;
		if (specs.length === 0) {
			toast.error("请先配置并绑定指标列后再导出");
			return;
		}
		if (Object.keys(rows).length === 0) {
			toast.error("当前时间范围内没有可导出的数据");
			return;
		}
		setExporting(true);
		try {
			await exportSheetExcel({
				fileName,
				columns,
				rows,
				totals,
				total,
			});
			toast.success("已导出 Excel");
		} catch (exportError) {
			toast.error(`导出失败: ${exportError instanceof Error ? exportError.message : "未知错误"}`);
		} finally {
			setExporting(false);
		}
	}

	const rowCount = useMemo(() => {
		const keys = new Set<string>();
		for (const list of Object.values(rows)) {
			for (const row of list) keys.add(row.group);
		}
		return keys.size;
	}, [rows]);

	if (columns.length === 0) {
		return (
			<div className="flex min-h-0 flex-1 items-center justify-center p-8">
				<div className="rounded-lg border border-dashed border-border px-5 py-8 text-center">
					<p className="text-sm font-medium text-foreground">尚未配置任何列</p>
					<p className="mt-1 text-xs text-muted-foreground">进入编辑模式添加指标列后再查看预览。</p>
				</div>
			</div>
		);
	}

	return (
		<div className={toolbar ? "flex min-h-0 flex-col gap-4 p-5" : "flex flex-col"}>
			{toolbar ? (
				<div className="flex flex-wrap items-center gap-3 rounded-xl border border-border bg-card p-3">
					<SheetTimeSearch value={activeTime} onSearch={changeTime} />
					<div className="ml-auto flex items-center gap-2">
						{!loading && !error && specs.length > 0 ? (
							<Tag variant="outline" className="tabular-nums">
								{rowCount} 行
							</Tag>
						) : null}
						<Button
							type="button"
							size="sm"
							variant="outline"
							loading={exporting}
							disabled={loading || specs.length === 0}
							title={specs.length === 0 ? "先添加并绑定指标列" : "导出 Excel"}
							onClick={() => void handleExport()}
						>
							{exporting ? null : <Download className="size-3.5" aria-hidden="true" />}
							导出 Excel
						</Button>
					</div>
				</div>
			) : null}

			<div className="min-w-0 overflow-x-auto">
				<div className="w-fit max-w-none rounded-xl border border-border bg-card p-4 shadow-raise-1">
					<SheetCanvas
						readonly
						columns={columns}
						appearance={resolvedAppearance}
						total={total}
						userTimeRange={activeTime}
						metrics={metricSummaries}
						rows={rows}
						totals={totals}
						loading={loading}
						error={error}
						onRetry={retry}
					/>
				</div>
			</div>
		</div>
	);
}
