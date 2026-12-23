/**
 * 自定义制表画布 —— 编辑态(表头重命名/增删列/拖宽/排序/选中)与只读预览共用。
 *
 * 布局:table-layout: fixed + colgroup 精确列宽,表宽 = 列宽之和;外层由调用方提供滚动容器。
 * 数据:外部未传 rows/totals 时内部按 biApi.sheets.preview 查询(列级时间优先于全局)。
 */

import { useQuery } from "@tanstack/react-query";
import { ArrowDown, ArrowUp, ArrowUpDown, Check, GripVertical, Plus, Trash2, X } from "lucide-react";
import { type CSSProperties, useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import {
	biApi,
	type MetricRow,
	type PreviewRow,
	type SheetColumnConfig,
	type SheetTotalConfig,
	type TimeRange,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { cn } from "#/lib/utils";
import {
	ALIGN_CLASS,
	createDefaultSheetAppearance,
	MAX_COLUMN_WIDTH,
	MIN_COLUMN_WIDTH,
	readBiSheetAppearance,
	SHEET_APPEARANCE_READ_OPTIONS,
	type SheetAppearanceConfig,
	toBorderCssStyle,
	toTextCssStyle,
} from "../shared/model";
import { MetricDetailDialog } from "./metric-detail-dialog";
import {
	DEFAULT_COLUMN_WIDTH,
	readMetricData,
	readSearchTime,
	SHEET_ROWKEY_COLUMN_ID,
	type SheetMetricVariant,
} from "./model";
import {
	buildSheetPreviewSpecs,
	buildSheetViewData,
	getSheetColumnWidth,
	isMetricColumnDrillable,
	renderSheetBodyCellText,
	renderSheetTotalCellText,
} from "./sheet-view";

const SWITCH_BUTTON_CLASS =
	"absolute z-30 flex size-4 items-center justify-center rounded-full bg-primary text-primary-foreground shadow-raise-1 transition-[opacity,background-color] duration-150 ease-brand hover:bg-primary/90 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary";

function zebraBackground(baseBg: string | undefined): string {
	if (baseBg && baseBg !== "transparent") {
		return `color-mix(in srgb, ${baseBg} 94%, var(--foreground))`;
	}
	return "color-mix(in srgb, var(--paper-raised) 96%, var(--foreground))";
}

export function SheetCanvas({
	columns,
	appearance,
	total,
	userTimeRange,
	metrics,
	rows: externalRows,
	totals: externalTotals,
	loading: externalLoading,
	error: externalError,
	onRetry,
	readonly = false,
	selectedId = null,
	onSelect,
	onAddSibling,
	onAddChild,
	onDelete,
	patchColumn,
}: {
	columns: SheetColumnConfig[];
	appearance?: SheetAppearanceConfig | Record<string, unknown>;
	total: SheetTotalConfig;
	userTimeRange: TimeRange;
	metrics?: MetricRow[];
	rows?: Record<string, PreviewRow[]>;
	totals?: Record<string, PreviewRow>;
	loading?: boolean;
	error?: string | null;
	onRetry?: () => void;
	readonly?: boolean;
	selectedId?: string | null;
	onSelect?: (columnId: string | null) => void;
	onAddSibling?: (columnId: string) => void;
	onAddChild?: (columnId: string) => void;
	onDelete?: (columnId: string) => void;
	patchColumn?: (columnId: string, recipe: (draft: SheetColumnConfig) => void) => void;
}) {
	const resolvedAppearance = useMemo(
		() => readBiSheetAppearance(appearance, createDefaultSheetAppearance(), SHEET_APPEARANCE_READ_OPTIONS),
		[appearance],
	);
	const specs = useMemo(() => buildSheetPreviewSpecs(columns, userTimeRange), [columns, userTimeRange]);
	const hasExternalRows = externalRows !== undefined;
	const previewQuery = useQuery({
		...biApi.sheets.preview.queryOptions({ columns: specs, total }),
		enabled: !hasExternalRows && specs.length > 0,
	});
	const previewRows = externalRows ?? previewQuery.data?.rows ?? {};
	const totalsMap = externalTotals ?? previewQuery.data?.totals ?? {};
	const loading = externalLoading ?? (!hasExternalRows && specs.length > 0 && previewQuery.isLoading);
	const queryError = !hasExternalRows && previewQuery.isError ? toApiError(previewQuery.error).message : null;
	const error = externalError ?? queryError;
	const retry = onRetry ?? (() => void previewQuery.refetch());

	const viewData = useMemo(
		() => buildSheetViewData(columns, previewRows, totalsMap),
		[columns, previewRows, totalsMap],
	);
	const { viewLeaves, groupColumns, headerGrid, rowKeys, rankMap, resolver } = viewData;

	const canvasRef = useRef<HTMLDivElement | null>(null);
	useEffect(() => {
		if (!selectedId || readonly) return;
		const selector = `[data-sheet-column-id="${selectedId.replace(/["\\]/g, "\\$&")}"]`;
		canvasRef.current?.querySelector<HTMLElement>(selector)?.scrollIntoView({ block: "nearest", inline: "nearest" });
	}, [selectedId, readonly]);

	// 列宽实时拖拽
	const [liveWidths, setLiveWidths] = useState<Record<string, number>>({});
	const resizeRef = useRef<{
		onMove: ((event: MouseEvent) => void) | null;
		onUp: ((event: MouseEvent) => void) | null;
	}>({ onMove: null, onUp: null });

	const widthOf = useCallback(
		(column: SheetColumnConfig) => liveWidths[column.id] ?? getSheetColumnWidth(column),
		[liveWidths],
	);

	const handleResizeStart = useCallback(
		(columnId: string, startX: number, startWidth: number) => {
			let lastWidth = startWidth;
			const onMove = (event: MouseEvent) => {
				lastWidth = Math.max(
					MIN_COLUMN_WIDTH,
					Math.min(MAX_COLUMN_WIDTH, Math.round(startWidth + (event.clientX - startX))),
				);
				setLiveWidths((previous) => ({ ...previous, [columnId]: lastWidth }));
			};
			const onUp = () => {
				document.removeEventListener("mousemove", onMove);
				document.removeEventListener("mouseup", onUp);
				resizeRef.current.onMove = null;
				resizeRef.current.onUp = null;
				setLiveWidths((previous) => {
					if (!(columnId in previous)) return previous;
					const next = { ...previous };
					delete next[columnId];
					return next;
				});
				patchColumn?.(columnId, (draft) => {
					draft.appearance = { ...(draft.appearance ?? {}), width: lastWidth };
				});
			};
			resizeRef.current.onMove = onMove;
			resizeRef.current.onUp = onUp;
			document.addEventListener("mousemove", onMove);
			document.addEventListener("mouseup", onUp);
		},
		[patchColumn],
	);

	useEffect(
		() => () => {
			if (resizeRef.current.onMove) document.removeEventListener("mousemove", resizeRef.current.onMove);
			if (resizeRef.current.onUp) document.removeEventListener("mouseup", resizeRef.current.onUp);
		},
		[],
	);

	const [detailDialog, setDetailDialog] = useState<{
		metricId: string;
		metricName?: string;
		groupValue: string;
		variant: SheetMetricVariant;
		timeRange?: TimeRange;
	} | null>(null);

	const totalWidth = useMemo(() => viewLeaves.reduce((sum, column) => sum + widthOf(column), 0), [viewLeaves, widthOf]);
	const headerRows = useMemo(
		() =>
			Array.from({ length: headerGrid.totalRows }, (_, row) =>
				headerGrid.placements.filter((placement) => placement.row === row),
			),
		[headerGrid],
	);

	if (columns.length === 0) {
		return (
			<div className="px-4 py-10 text-center text-sm text-muted-foreground">
				尚未配置任何列，请从左侧指标库添加或点击「添加列」。
			</div>
		);
	}

	const borderStyle = toBorderCssStyle(resolvedAppearance.border);
	const dataTextStyle = toTextCssStyle(resolvedAppearance.data);
	delete dataTextStyle.backgroundColor;
	const totalTextStyle = toTextCssStyle(resolvedAppearance.total);
	const dataBaseBg =
		resolvedAppearance.data.bg && resolvedAppearance.data.bg !== "transparent" ? resolvedAppearance.data.bg : undefined;
	const dataAlign = resolvedAppearance.data.align ?? "center";
	const totalAlign = resolvedAppearance.total.align ?? "center";
	const showTotal = Boolean(total.enabled);
	const hasData = rowKeys.length > 0;
	const hasMetricSpec = specs.length > 0;

	const openDrilldown = (column: SheetColumnConfig, groupKey: string) => {
		if (!isMetricColumnDrillable(column)) return;
		const metricData = readMetricData(column.data);
		const metric = metrics?.find((item) => item.id === metricData.id);
		setDetailDialog({
			metricId: metricData.id,
			metricName: metric?.name ?? column.label,
			groupValue: groupKey,
			variant: metricData.variant,
			timeRange: readSearchTime(column.searchTime) ?? userTimeRange,
		});
	};

	return (
		// biome-ignore lint/a11y/noStaticElementInteractions: 点击表格空白处清除列选中,列头与按钮各自处理选择
		// biome-ignore lint/a11y/useKeyWithClickEvents: 取消选择属于鼠标辅助行为,键盘可通过 Esc/点击列头重新选择
		<div ref={canvasRef} className="inline-flex flex-col" onClick={() => onSelect?.(null)}>
			<table
				className="border-collapse bg-card text-xs"
				style={{ tableLayout: "fixed", width: totalWidth > 0 ? `${totalWidth}px` : undefined }}
			>
				<colgroup>
					{viewLeaves.map((column) => (
						<col key={column.id} style={{ width: `${widthOf(column)}px` }} />
					))}
				</colgroup>
				<thead>
					{headerRows.map((rowPlacements) => (
						<tr key={rowPlacements.map((placement) => placement.column.id).join("-") || "header-row"}>
							{rowPlacements.map((placement) => {
								const column = placement.column;
								return (
									<SheetHeaderCell
										key={column.id}
										column={column}
										colSpan={placement.colSpan}
										rowSpan={placement.rowSpan}
										width={widthOf(column)}
										readonly={readonly}
										selectedId={selectedId}
										appearance={resolvedAppearance}
										borderStyle={borderStyle}
										onSelect={onSelect}
										onAddSibling={onAddSibling}
										onAddChild={onAddChild}
										onDelete={onDelete}
										onResizeStart={handleResizeStart}
										patchColumn={patchColumn}
									/>
								);
							})}
						</tr>
					))}
				</thead>
				<tbody>
					{loading ? (
						<tr>
							<td
								colSpan={Math.max(1, viewLeaves.length)}
								className="px-3 py-8 text-center text-xs text-muted-foreground"
							>
								正在查询数据…
							</td>
						</tr>
					) : error ? (
						<tr>
							<td colSpan={Math.max(1, viewLeaves.length)} className="px-3 py-4">
								<Alert variant="danger" title="预览查询失败">
									{error}
									<Button type="button" size="xs" variant="outline" className="mt-2" onClick={retry}>
										重试
									</Button>
								</Alert>
							</td>
						</tr>
					) : !hasMetricSpec ? (
						<tr>
							<td
								colSpan={Math.max(1, viewLeaves.length)}
								className="px-3 py-8 text-center text-xs text-muted-foreground"
							>
								请先添加并绑定指标列，选择时间范围后查看数据。
							</td>
						</tr>
					) : !hasData ? (
						<tr>
							<td
								colSpan={Math.max(1, viewLeaves.length)}
								className="px-3 py-8 text-center text-xs text-muted-foreground"
							>
								所选时间范围内没有查询到数据。
							</td>
						</tr>
					) : (
						<>
							{rowKeys.map((rowKey, rowIndex) => (
								<tr key={rowKey || "__empty_group__"}>
									{viewLeaves.map((column) => {
										const override = rankMap.get(column.id)?.get(rowKey);
										const bg =
											override?.bg ??
											(resolvedAppearance.data.zebra && rowIndex % 2 === 1 ? zebraBackground(dataBaseBg) : dataBaseBg);
										const drillable = isMetricColumnDrillable(column);
										const style: CSSProperties = {
											...dataTextStyle,
											...borderStyle,
											...(bg ? { backgroundColor: bg } : {}),
											...(override?.color ? { color: override.color } : {}),
										};
										const text = renderSheetBodyCellText(column, rowKey, groupColumns, resolver);
										const numeric = column.mode === "metric" || column.mode === "formula" || column.mode === "user";
										return (
											<td
												key={column.id}
												className={cn(
													"px-2 py-1.5 align-middle",
													ALIGN_CLASS[dataAlign] ?? "text-center",
													numeric && "tabular-nums",
													drillable && "cursor-pointer hover:underline",
												)}
												style={style}
												title={drillable ? "点击查看分组明细" : text}
												role={drillable ? "button" : undefined}
												tabIndex={drillable ? 0 : undefined}
												onKeyDown={
													drillable
														? (event) => {
																if (event.key === "Enter" || event.key === " ") {
																	event.preventDefault();
																	openDrilldown(column, rowKey);
																}
															}
														: undefined
												}
												onClick={
													drillable
														? (event) => {
																event.stopPropagation();
																openDrilldown(column, rowKey);
															}
														: undefined
												}
											>
												<span className="block break-words">{text}</span>
											</td>
										);
									})}
								</tr>
							))}
							{showTotal ? (
								<tr className="bg-secondary/40">
									{viewLeaves.map((column) => {
										const drillable = isMetricColumnDrillable(column);
										const style: CSSProperties = {
											...totalTextStyle,
											...borderStyle,
										};
										const text = renderSheetTotalCellText(column, groupColumns, resolver);
										return (
											<td
												key={column.id}
												className={cn(
													"border-t border-border px-2 py-1.5 align-middle",
													ALIGN_CLASS[totalAlign] ?? "text-center",
													"tabular-nums",
													drillable && "cursor-pointer hover:underline",
												)}
												style={style}
												title={drillable ? "点击查看分组明细" : text}
												role={drillable ? "button" : undefined}
												tabIndex={drillable ? 0 : undefined}
												onKeyDown={
													drillable
														? (event) => {
																if (event.key === "Enter" || event.key === " ") {
																	event.preventDefault();
																	openDrilldown(column, "");
																}
															}
														: undefined
												}
												onClick={
													drillable
														? (event) => {
																event.stopPropagation();
																openDrilldown(column, "");
															}
														: undefined
												}
											>
												<span className="block break-words">{text}</span>
											</td>
										);
									})}
								</tr>
							) : null}
						</>
					)}
				</tbody>
			</table>

			{detailDialog ? (
				<MetricDetailDialog
					open
					onOpenChange={(open) => {
						if (!open) setDetailDialog(null);
					}}
					metricId={detailDialog.metricId}
					metricName={detailDialog.metricName}
					groupValue={detailDialog.groupValue}
					variant={detailDialog.variant}
					timeRange={detailDialog.timeRange}
				/>
			) : null}
		</div>
	);
}

function SheetHeaderCell({
	column,
	colSpan,
	rowSpan,
	width,
	readonly,
	selectedId,
	appearance,
	borderStyle,
	onSelect,
	onAddSibling,
	onAddChild,
	onDelete,
	onResizeStart,
	patchColumn,
}: {
	column: SheetColumnConfig;
	colSpan: number;
	rowSpan: number;
	width: number;
	readonly: boolean;
	selectedId: string | null;
	appearance: SheetAppearanceConfig;
	borderStyle: CSSProperties;
	onSelect?: (columnId: string | null) => void;
	onAddSibling?: (columnId: string) => void;
	onAddChild?: (columnId: string) => void;
	onDelete?: (columnId: string) => void;
	onResizeStart: (columnId: string, startX: number, startWidth: number) => void;
	patchColumn?: (columnId: string, recipe: (draft: SheetColumnConfig) => void) => void;
}) {
	const isSynthetic = column.id === SHEET_ROWKEY_COLUMN_ID;
	const isContainer = Array.isArray(column.children) && column.children.length > 0;
	const isGroupLeaf = column.mode === "group";
	const editable = !readonly && !isSynthetic;
	const isSelected = editable && selectedId === column.id;
	const align = appearance.header.align ?? "center";
	const justifyContent = align === "left" ? "justify-start" : align === "right" ? "justify-end" : "justify-center";

	const [renameEditing, setRenameEditing] = useState(false);
	const [editValue, setEditValue] = useState(column.label);
	const cancelEditRef = useRef(false);

	const commitRename = () => {
		const nextLabel = editValue.trim();
		if (nextLabel && nextLabel !== column.label) {
			patchColumn?.(column.id, (draft) => {
				draft.label = nextLabel;
			});
		}
		setRenameEditing(false);
	};

	const headerStyle: CSSProperties = {
		...toTextCssStyle(appearance.header),
		...borderStyle,
	};

	const actionVisibility = isSelected
		? "opacity-100"
		: "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100";

	const sortCycle = column.sort === "desc" ? "asc" : column.sort === "asc" ? "" : "desc";

	return (
		<th
			scope="col"
			data-sheet-column-id={column.id}
			colSpan={colSpan > 1 ? colSpan : undefined}
			rowSpan={rowSpan > 1 ? rowSpan : undefined}
			className={cn(
				"group relative px-2 py-1.5 align-middle text-xs",
				editable && "cursor-pointer",
				ALIGN_CLASS[align] ?? "text-center",
				isSelected && (isContainer ? "ring-2 ring-primary ring-inset" : "ring-1 ring-primary ring-inset"),
			)}
			style={headerStyle}
			onClick={
				editable
					? (event) => {
							if ((event.target as HTMLElement).closest("button, input, [data-no-select]")) return;
							event.stopPropagation();
							onSelect?.(column.id);
						}
					: undefined
			}
		>
			{editable && renameEditing ? (
				<div className="flex items-center justify-center gap-1" data-no-select>
					<Input
						value={editValue}
						aria-label="列名称"
						className="h-6 min-w-0 flex-1 px-1 text-xs"
						onClick={(event) => event.stopPropagation()}
						onMouseDown={(event) => event.stopPropagation()}
						onChange={(event) => setEditValue(event.target.value)}
						onBlur={() => {
							if (cancelEditRef.current) {
								cancelEditRef.current = false;
								return;
							}
							commitRename();
						}}
						onKeyDown={(event) => {
							event.stopPropagation();
							if (event.key === "Enter") {
								commitRename();
							} else if (event.key === "Escape") {
								cancelEditRef.current = true;
								setRenameEditing(false);
							}
						}}
						ref={(node) => {
							if (node && document.activeElement !== node) node.focus();
						}}
					/>
					<button
						type="button"
						title="保存列名"
						aria-label="保存列名"
						onClick={(event) => {
							event.stopPropagation();
							commitRename();
						}}
						className="inline-flex size-5 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
					>
						<Check className="size-3" aria-hidden="true" />
					</button>
					<button
						type="button"
						title="取消重命名"
						aria-label="取消重命名"
						onClick={(event) => {
							event.stopPropagation();
							cancelEditRef.current = true;
							setRenameEditing(false);
						}}
						className="inline-flex size-5 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
					>
						<X className="size-3" aria-hidden="true" />
					</button>
				</div>
			) : (
				<div className={cn("flex w-full min-w-0 items-center gap-0.5", justifyContent, editable && "px-10")}>
					{/* biome-ignore lint/a11y/noStaticElementInteractions: 双击进入列名重命名是表头的快捷操作,右侧属性面板提供可访问的名称输入 */}
					<span
						className={cn("min-w-0 truncate", editable && "cursor-text")}
						title={editable ? `${column.label}（双击重命名）` : column.label}
						onDoubleClick={
							editable
								? (event) => {
										event.stopPropagation();
										setEditValue(column.label);
										cancelEditRef.current = false;
										setRenameEditing(true);
									}
								: undefined
						}
					>
						{column.label || "未命名列"}
					</span>
					{editable && !isContainer && !isGroupLeaf ? (
						<button
							type="button"
							data-no-select
							title={
								column.sort === "desc"
									? "当前降序，点击切换升序"
									: column.sort === "asc"
										? "当前升序，点击取消排序"
										: "点击降序排序"
							}
							aria-label="切换排序"
							onClick={(event) => {
								event.stopPropagation();
								patchColumn?.(column.id, (draft) => {
									draft.sort = sortCycle || undefined;
								});
							}}
							className={cn(
								"inline-flex size-4 shrink-0 items-center justify-center rounded-sm transition-colors hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary",
								column.sort ? "text-primary" : "text-muted-foreground",
							)}
						>
							{column.sort === "desc" ? (
								<ArrowDown className="size-3" aria-hidden="true" />
							) : column.sort === "asc" ? (
								<ArrowUp className="size-3" aria-hidden="true" />
							) : (
								<ArrowUpDown className="size-3" aria-hidden="true" />
							)}
						</button>
					) : null}
				</div>
			)}

			{editable && !renameEditing ? (
				<>
					<button
						type="button"
						data-no-select
						title="添加同级列"
						aria-label="添加同级列"
						onClick={(event) => {
							event.stopPropagation();
							onAddSibling?.(column.id);
						}}
						className={cn(SWITCH_BUTTON_CLASS, "top-1/2 right-2 -translate-y-1/2", actionVisibility)}
					>
						<Plus className="size-3" aria-hidden="true" />
					</button>
					<button
						type="button"
						data-no-select
						title="添加子列"
						aria-label="添加子列"
						onClick={(event) => {
							event.stopPropagation();
							onAddChild?.(column.id);
						}}
						className={cn(SWITCH_BUTTON_CLASS, "top-1/2 left-2 -translate-y-1/2", actionVisibility)}
					>
						<Plus className="size-3" aria-hidden="true" />
					</button>
					<button
						type="button"
						data-no-select
						title="删除列"
						aria-label="删除列"
						onClick={(event) => {
							event.stopPropagation();
							onDelete?.(column.id);
						}}
						className={cn(
							"absolute top-1/2 right-7 z-20 flex size-4 -translate-y-1/2 items-center justify-center rounded-md text-destructive transition-opacity duration-150 hover:bg-destructive/10 focus-visible:opacity-100 focus-visible:outline-2 focus-visible:outline-primary",
							actionVisibility,
						)}
					>
						<Trash2 className="size-3" aria-hidden="true" />
					</button>
				</>
			) : null}

			{editable && !isContainer && !renameEditing ? (
				<div
					className={cn(
						"absolute top-0 right-0 z-20 flex h-full w-2 cursor-col-resize items-center justify-center transition-opacity duration-150",
						actionVisibility,
					)}
					title="拖动调整列宽"
					aria-hidden="true"
					onMouseDown={(event) => {
						event.preventDefault();
						event.stopPropagation();
						onResizeStart(column.id, event.clientX, width || DEFAULT_COLUMN_WIDTH);
					}}
				>
					<GripVertical className="size-3 text-muted-foreground" />
				</div>
			) : null}
		</th>
	);
}
