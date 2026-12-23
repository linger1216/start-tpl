import { useQueries, useQuery } from "@tanstack/react-query";
import { Copy, GripVertical, Loader2, X } from "lucide-react";
import type { MouseEvent } from "react";
import { useMemo } from "react";

import { ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { biApi, type TimeRange } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { cn } from "#/lib/utils";
import { toTextCssStyle } from "../shared/model";
import { SheetPreviewView } from "../sheets/sheet-preview-view";
import { buildBarLineOption, buildPieOption, ReportChart, useReportChartPalette } from "./chart";
import {
	type BarData,
	type ChartAppearance,
	createDefaultFields,
	type DigitData,
	dateTextOf,
	dedupeBy,
	type LineData,
	type PieData,
	type PreviewFieldConfig,
	type ReportComponent as ReportComponentModel,
	type SheetData,
	type SheetMetricData,
	type SheetSheetData,
	type TextData,
	type TitleData,
	timeRangeKey,
	WIDGET_LABELS,
} from "./model";
import { PreviewDigit } from "./preview-digit";
import { ReportSheetTable } from "./preview-table";
import { type MetricSource, PreviewText } from "./preview-text";

function ComponentHint({ text, busy = false }: { text: string; busy?: boolean }) {
	return (
		<div className="grid h-full min-h-0 place-items-center px-3 text-center text-xs text-muted-foreground">
			<span className="inline-flex items-center gap-1.5">
				{busy ? <Loader2 className="size-3.5 animate-spin" aria-hidden="true" /> : null}
				{text}
			</span>
		</div>
	);
}

function ComponentError({ message, onRetry }: { message: string; onRetry: () => void }) {
	return (
		<div className="flex h-full min-h-0 flex-col items-center justify-center gap-1.5 px-3 text-center">
			<span className="line-clamp-3 text-xs text-danger-fg">{message}</span>
			<Button type="button" size="xs" variant="ghost" onClick={onRetry}>
				重试
			</Button>
		</div>
	);
}

function TitleContent({ data, editable }: { data: TitleData; editable: boolean }) {
	const appearance = data.appearance ?? {};
	const style = toTextCssStyle(appearance);
	const content = data.title || (editable ? "标题内容" : "");
	return (
		<div className="flex h-full min-h-0 flex-col overflow-hidden p-2" style={{ textAlign: appearance.align ?? "left" }}>
			<div
				className="flex-1 overflow-hidden leading-snug whitespace-pre-wrap"
				style={{
					...style,
					fontSize: `${appearance.fontSize ?? 14}px`,
					color: appearance.color ?? "inherit",
				}}
			>
				{content}
			</div>
		</div>
	);
}

function TextContent({ data, timeRange }: { data: TextData; timeRange: TimeRange }) {
	const tplSegments = useMemo(
		() =>
			(data.segments ?? [])
				.map((segment, index) => ({ segment, index }))
				.filter(
					(item): item is { segment: Extract<TextData["segments"][number], { mode: "tpl" }>; index: number } =>
						item.segment.mode === "tpl",
				),
		[data.segments],
	);
	const dedup = useMemo(
		() =>
			dedupeBy(
				tplSegments,
				({ segment }) => `${segment.expr.metricId}|${timeRangeKey(segment.expr.fixedTimeRange ?? timeRange)}`,
			),
		[tplSegments, timeRange],
	);
	const queries = useQueries({
		queries: dedup.unique.map(({ segment }) => {
			const range = segment.expr.fixedTimeRange ?? timeRange;
			return {
				...biApi.metrics.query.queryOptions({
					id: segment.expr.metricId,
					query: { timeRange: range },
				}),
				enabled: Boolean(segment.expr.metricId),
			};
		}),
	});
	const metricData: Record<number, MetricSource> = {};
	tplSegments.forEach(({ index }, i) => {
		const result = queries[dedup.mapping[i]]?.data;
		metricData[index] = { rows: result?.rows ?? [], total: result?.total ?? null };
	});
	const pendingQuery = queries.find((query) => query.isPending);
	const errorQuery = queries.find((query) => query.isError);
	return (
		<div className="flex h-full min-h-0 flex-col overflow-hidden">
			{errorQuery ? (
				<div className="flex shrink-0 items-center justify-between gap-2 border-b border-danger/20 bg-danger-soft px-2 py-1 text-[11px] text-danger-fg">
					<span className="truncate">变量查询失败：{toApiError(errorQuery.error).message}</span>
					<Button type="button" size="xs" variant="ghost" onClick={() => void errorQuery.refetch()}>
						重试
					</Button>
				</div>
			) : pendingQuery && tplSegments.length > 0 ? (
				<div className="flex shrink-0 items-center gap-1 border-b border-border px-2 py-1 text-[11px] text-muted-foreground">
					<Loader2 className="size-3 animate-spin" aria-hidden="true" />
					变量查询中…
				</div>
			) : null}
			<div className="min-h-0 flex-1 overflow-auto p-2">
				<PreviewText config={data} metricData={metricData} endTime={dateTextOf(timeRange.endTime)} />
			</div>
		</div>
	);
}

function ChartContent({
	type,
	data,
	timeRange,
}: {
	type: "line" | "bar" | "pie";
	data: LineData | BarData | PieData;
	timeRange: TimeRange;
}) {
	const metricId = data.metricId?.trim() ?? "";
	const query = useQuery({
		...biApi.metrics.query.queryOptions({
			id: metricId,
			query: { timeRange: data.fixedTimeRange ?? timeRange },
		}),
		enabled: Boolean(metricId),
	});
	const palette = useReportChartPalette();
	const isPie = type === "pie";
	const variants = useMemo(() => {
		if (isPie) {
			const first = data.variants?.[0];
			return [first ?? "current"];
		}
		return data.variants ?? ["current"];
	}, [data.variants, isPie]);
	const appearance = (data.appearance ?? {}) as ChartAppearance;
	const variantsKey = variants.join(",");
	const appearanceKey = JSON.stringify(appearance);
	const option = useMemo(() => {
		if (!query.data) return null;
		if (isPie) {
			return buildPieOption({
				rows: query.data.rows,
				variants: variantsKey.split(","),
				appearance: JSON.parse(appearanceKey) as ChartAppearance,
				palette,
			});
		}
		return buildBarLineOption({
			kind: type,
			rows: query.data.rows,
			variants: variantsKey.split(",").filter(Boolean),
			appearance: JSON.parse(appearanceKey) as ChartAppearance,
			palette,
		});
	}, [query.data, type, isPie, variantsKey, appearanceKey, palette]);

	if (!metricId) return <ComponentHint text="绑定指标后显示图表" />;
	if (query.isPending) return <ComponentHint text="加载中…" busy />;
	if (query.isError) {
		return <ComponentError message={toApiError(query.error).message} onRetry={() => void query.refetch()} />;
	}
	if (!query.data || query.data.rows.length === 0) return <ComponentHint text="无数据" />;
	if (!isPie && variants.length === 0) return <ComponentHint text="请选择至少一个值变体" />;
	if (!option) return <ComponentHint text="无数据" />;
	return (
		<div className="flex h-full min-h-0 overflow-hidden p-1">
			<ReportChart option={option} />
		</div>
	);
}

function DigitContent({ data, timeRange }: { data: DigitData; timeRange: TimeRange }) {
	const metricId = data.metricId?.trim() ?? "";
	const query = useQuery({
		...biApi.metrics.query.queryOptions({
			id: metricId,
			query: { timeRange: data.fixedTimeRange ?? timeRange },
		}),
		enabled: Boolean(metricId),
	});
	if (!metricId) return <ComponentHint text="绑定指标后显示指标卡" />;
	if (query.isPending) return <ComponentHint text="加载中…" busy />;
	if (query.isError) {
		return <ComponentError message={toApiError(query.error).message} onRetry={() => void query.refetch()} />;
	}
	if (!query.data) return <ComponentHint text="无数据" />;
	return <PreviewDigit config={data} rows={query.data.rows} total={query.data.total ?? null} metricName="" />;
}

function SheetContent({
	data,
	timeRange,
	editable,
	onPatchData,
}: {
	data: SheetData;
	timeRange: TimeRange;
	editable: boolean;
	onPatchData?: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	if (data.mode === "sheet") {
		return <SheetRefContent data={data} timeRange={timeRange} />;
	}
	return <SheetMetricContent data={data} timeRange={timeRange} editable={editable} onPatchData={onPatchData} />;
}

function SheetRefContent({ data, timeRange }: { data: SheetSheetData; timeRange: TimeRange }) {
	const sheetId = data.sheetId?.trim() ?? "";
	const query = useQuery({
		...biApi.sheets.detail.queryOptions(sheetId),
		enabled: Boolean(sheetId),
	});
	if (!sheetId) return <ComponentHint text="绑定 sheet 后显示表格" />;
	if (query.isPending) return <ComponentHint text="加载中…" busy />;
	if (query.isError || !query.data) {
		return <ComponentHint text="该 sheet 已删除或不可访问" />;
	}
	const sheet = query.data;
	return (
		<div className="flex h-full min-h-0 flex-col overflow-auto">
			<SheetPreviewView
				columns={sheet.config.columns}
				appearance={sheet.config.appearance}
				total={sheet.config.total}
				toolbar={false}
				timeRange={timeRange}
			/>
		</div>
	);
}

function SheetMetricContent({
	data,
	timeRange,
	editable,
	onPatchData,
}: {
	data: SheetMetricData;
	timeRange: TimeRange;
	editable: boolean;
	onPatchData?: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	const metricId = data.metricId?.trim() ?? "";
	const range = data.fixedTimeRange ?? timeRange;
	const query = useQuery({
		...biApi.metrics.query.queryOptions({
			id: metricId,
			query: { timeRange: range },
		}),
		enabled: Boolean(metricId),
	});
	const fields = Array.isArray(data.fields) && data.fields.length > 0 ? data.fields : createDefaultFields();

	function toggleFieldSort(field: string) {
		if (!editable || !onPatchData) return;
		onPatchData((draft) => {
			const currentFields = Array.isArray(draft.fields)
				? (draft.fields as PreviewFieldConfig[])
				: createDefaultFields();
			const cycle: Array<"none" | "asc" | "desc"> = ["none", "asc", "desc"];
			const target = currentFields.find((item) => item.field === field);
			const nextSort = cycle[(cycle.indexOf(target?.sort ?? "none") + 1) % cycle.length];
			draft.fields = currentFields.map((item) => ({
				...item,
				sort: item.field === field ? nextSort : "none",
			}));
		});
	}

	if (!metricId) return <ComponentHint text="绑定指标后显示表格" />;
	if (query.isPending) return <ComponentHint text="加载中…" busy />;
	if (query.isError) {
		return <ComponentError message={toApiError(query.error).message} onRetry={() => void query.refetch()} />;
	}
	const result = query.data;
	if (!result) return <ComponentHint text="无数据" />;
	return (
		<div className="flex h-full min-h-0 flex-col overflow-hidden p-1">
			<ReportSheetTable
				rows={result.rows}
				total={result.total}
				fields={fields}
				appearance={data.appearance}
				metricId={metricId}
				timeRange={range}
				editable={editable}
				onToggleSort={editable ? toggleFieldSort : undefined}
			/>
		</div>
	);
}

function ComponentContent({
	component,
	timeRange,
	editable,
	onPatchData,
}: {
	component: ReportComponentModel;
	timeRange: TimeRange;
	editable: boolean;
	onPatchData?: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	switch (component.type) {
		case "title":
			return <TitleContent data={component.data as TitleData} editable={editable} />;
		case "text":
			return <TextContent data={component.data as TextData} timeRange={timeRange} />;
		case "line":
		case "bar":
		case "pie":
			return (
				<ChartContent
					type={component.type}
					data={component.data as LineData | BarData | PieData}
					timeRange={timeRange}
				/>
			);
		case "digit":
			return <DigitContent data={component.data as DigitData} timeRange={timeRange} />;
		case "sheet":
			return (
				<SheetContent
					data={component.data as SheetData}
					timeRange={timeRange}
					editable={editable}
					onPatchData={onPatchData}
				/>
			);
	}
}

export function ReportComponent({
	component,
	timeRange,
	selected = false,
	editable = true,
	onSelect,
	onRemove,
	onDuplicate,
	onPatchData,
}: {
	component: ReportComponentModel;
	timeRange: TimeRange;
	selected?: boolean;
	editable?: boolean;
	onSelect?: (event: MouseEvent) => void;
	onRemove?: () => void;
	onDuplicate?: () => void;
	onPatchData?: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	const noChrome =
		!editable &&
		(component.type === "text" ||
			component.type === "title" ||
			(component.type === "sheet" && (component.data as SheetData).mode === "sheet"));
	const displayName = component.name || WIDGET_LABELS[component.type] || component.type;
	return (
		<div
			className={cn(
				"group relative flex h-full min-h-0 flex-col overflow-hidden transition-[border-color,box-shadow] duration-150 ease-brand",
				editable
					? cn(
							"rounded-[10px] border bg-card",
							selected
								? "border-primary shadow-raise-1 ring-2 ring-primary/30"
								: "border-border hover:border-primary/45",
						)
					: noChrome
						? ""
						: "rounded-[10px] border border-border bg-card",
			)}
		>
			{editable ? (
				<div className="flex h-8 shrink-0 cursor-move items-center justify-between gap-2 border-b border-border bg-secondary/40 px-2 select-none">
					<div className="flex min-w-0 items-center gap-1.5 text-xs font-medium text-foreground">
						<GripVertical className="size-3 shrink-0 text-muted-foreground" aria-hidden="true" />
						<span className="truncate">{displayName}</span>
					</div>
					<div
						className={cn(
							"flex shrink-0 items-center gap-0.5 transition-opacity duration-150 ease-brand",
							selected ? "opacity-100" : "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100",
						)}
					>
						<ActionIconButton
							label="复制组件"
							onClick={(event) => {
								event.stopPropagation();
								onDuplicate?.();
							}}
						>
							<Copy className="size-3" aria-hidden="true" />
						</ActionIconButton>
						<ActionIconButton
							label="删除组件"
							tone="danger"
							onClick={(event) => {
								event.stopPropagation();
								onRemove?.();
							}}
						>
							<X className="size-3" aria-hidden="true" />
						</ActionIconButton>
					</div>
				</div>
			) : null}
			{/* biome-ignore lint/a11y/noStaticElementInteractions: 画布内容点击用于选中组件，键盘多选/删除由画布容器统一处理 */}
			{/* biome-ignore lint/a11y/useKeyWithClickEvents: 选中态也可通过右侧面板与键盘操作完成，点击仅作鼠标辅助 */}
			<div
				className="min-h-0 flex-1"
				onClick={(event) => {
					if (!editable) return;
					event.stopPropagation();
					onSelect?.(event);
				}}
			>
				<ComponentContent component={component} timeRange={timeRange} editable={editable} onPatchData={onPatchData} />
			</div>
		</div>
	);
}
