/**
 * 报表画布渲染模型:多级表头网格、行键推导、排序、公式求值、TopN 配色与显示文本。
 * 画布(SheetCanvas)与 Excel 导出共用这一份计算,避免两处漂移。
 */
import type { PreviewRow, SheetColumnConfig, SheetPreviewColumn, TimeRange } from "#/lib/api/bi";
import {
	collectLeafColumns,
	countLeaves,
	DEFAULT_COLUMN_WIDTH,
	evaluateFormulaTokens,
	formatSheetCellValue,
	isGroupColumn,
	readColumnAppearance,
	readFormulaTokens,
	readMetricData,
	readSearchTime,
	readUserData,
	SHEET_ROWKEY_COLUMN_ID,
	SHEET_VARIANT_META,
	type SheetMetricVariant,
} from "./model";

export type SheetPreviewMap = Record<string, PreviewRow[]>;
export type SheetTotalsMap = Record<string, PreviewRow>;

export type SheetHeaderPlacement = {
	row: number;
	col: number;
	rowSpan: number;
	colSpan: number;
	column: SheetColumnConfig;
};

export type SheetHeaderGrid = {
	totalRows: number;
	totalCols: number;
	placements: SheetHeaderPlacement[];
};

export type SheetRankOverride = { bg?: string; color?: string };
export type SheetRankMap = Map<string, Map<string, SheetRankOverride>>;

function createSyntheticRowKeyColumn(): SheetColumnConfig {
	return {
		id: SHEET_ROWKEY_COLUMN_ID,
		label: "分组",
		mode: "group",
		data: {},
		appearance: { width: DEFAULT_COLUMN_WIDTH },
	};
}

/** 列树用于渲染的视图树:没有分组叶子但存在指标列时,自动补一列只读行键列。 */
export function buildSheetViewTree(columns: SheetColumnConfig[]): {
	tree: SheetColumnConfig[];
	hasSyntheticRowKey: boolean;
} {
	const leaves = collectLeafColumns(columns);
	const hasGroupLeaf = leaves.some((column) => column.mode === "group");
	const hasMetricLeaf = leaves.some((column) => column.mode === "metric");
	if (!hasGroupLeaf && hasMetricLeaf) {
		return { tree: [createSyntheticRowKeyColumn(), ...columns], hasSyntheticRowKey: true };
	}
	return { tree: columns, hasSyntheticRowKey: false };
}

/** 表头网格:group 容器横跨子叶 colSpan,叶节点竖跨到底 rowSpan。 */
export function buildSheetHeaderGrid(columns: SheetColumnConfig[]): SheetHeaderGrid {
	const totalRows = Math.max(1, maxTreeDepth(columns) + 1);
	const totalCols = countLeaves(columns);
	const placements: SheetHeaderPlacement[] = [];

	const place = (list: SheetColumnConfig[], depth: number, startCol: number): number => {
		let cursor = startCol;
		for (const column of list) {
			if (isGroupColumn(column)) {
				const span = countLeaves(column.children ?? []);
				placements.push({ row: depth, col: cursor, rowSpan: 1, colSpan: span, column });
				place(column.children ?? [], depth + 1, cursor);
				cursor += span;
			} else {
				placements.push({
					row: depth,
					col: cursor,
					rowSpan: totalRows - depth,
					colSpan: 1,
					column,
				});
				cursor += 1;
			}
		}
		return cursor - startCol;
	};
	if (columns.length > 0) place(columns, 0, 0);
	return { totalRows, totalCols, placements };
}

function maxTreeDepth(columns: SheetColumnConfig[]): number {
	let depth = 0;
	for (const column of columns) {
		if (isGroupColumn(column)) depth = Math.max(depth, 1 + maxTreeDepth(column.children ?? []));
	}
	return depth;
}

export function getSheetColumnWidth(column: SheetColumnConfig): number {
	return readColumnAppearance(column.appearance).width ?? DEFAULT_COLUMN_WIDTH;
}

/** 收集预览请求:只发已绑定指标的叶子列;列级时间优先于全局时间。 */
export function buildSheetPreviewSpecs(columns: SheetColumnConfig[], userTimeRange: TimeRange): SheetPreviewColumn[] {
	const specs: SheetPreviewColumn[] = [];
	for (const column of collectLeafColumns(columns)) {
		if (column.mode !== "metric") continue;
		const metricId = readMetricData(column.data).id.trim();
		if (!metricId) continue;
		const timeRange = readSearchTime(column.searchTime) ?? userTimeRange;
		if (!timeRange.startTime || !timeRange.endTime) continue;
		specs.push({ columnId: column.id, metricId, timeRange });
	}
	return specs;
}

export function getPreviewVariantValue(row: PreviewRow | undefined, variant: SheetMetricVariant): number | null {
	if (!row) return null;
	const value = row[variant];
	return typeof value === "number" && Number.isFinite(value) ? value : null;
}

function parseNumeric(value: unknown): number | null {
	if (typeof value === "number") return Number.isFinite(value) ? value : null;
	if (typeof value === "string") {
		const trimmed = value.trim();
		if (!trimmed) return null;
		const parsed = Number(trimmed);
		return Number.isFinite(parsed) ? parsed : null;
	}
	return null;
}

export type SheetValueResolver = {
	rowValue: (columnId: string, rowKey: string) => number | null;
	totalValue: (columnId: string) => number | null;
};

/** 按列 id / 行键解析原始数值(不格式化),公式列引用其他叶子列递归求值。 */
export function createSheetValueResolver(
	leaves: SheetColumnConfig[],
	previewRows: SheetPreviewMap,
	totals: SheetTotalsMap,
): SheetValueResolver {
	const byId = new Map(leaves.map((column) => [column.id, column]));
	const rowCache = new Map<string, number | null>();
	const totalCache = new Map<string, number | null>();

	const rowValueInner = (columnId: string, rowKey: string, visiting: Set<string>): number | null => {
		const cacheKey = `${columnId}\u0001${rowKey}`;
		if (rowCache.has(cacheKey)) return rowCache.get(cacheKey) ?? null;
		const column = byId.get(columnId);
		if (!column || visiting.has(columnId)) return null;
		visiting.add(columnId);
		let value: number | null = null;
		if (column.mode === "metric") {
			const metricId = readMetricData(column.data).id;
			if (metricId) {
				const rows = previewRows[column.id];
				const row = rows?.find((item) => item.group === rowKey) ?? (rows && rows.length === 1 ? rows[0] : undefined);
				value = getPreviewVariantValue(row, readMetricData(column.data).variant);
			}
		} else if (column.mode === "user") {
			const userData = readUserData(column.data);
			value = parseNumeric(userData.values[rowKey]);
		} else if (column.mode === "formula") {
			const tokens = readFormulaTokens(column.data);
			value = evaluateFormulaTokens(tokens, (refId) => rowValueInner(refId, rowKey, visiting));
		}
		visiting.delete(columnId);
		rowCache.set(cacheKey, value);
		return value;
	};

	const totalValueInner = (columnId: string, visiting: Set<string>): number | null => {
		if (totalCache.has(columnId)) return totalCache.get(columnId) ?? null;
		const column = byId.get(columnId);
		if (!column || visiting.has(columnId)) return null;
		visiting.add(columnId);
		let value: number | null = null;
		if (column.mode === "metric") {
			const metricId = readMetricData(column.data).id;
			if (metricId) {
				value = getPreviewVariantValue(totals[column.id], readMetricData(column.data).variant);
			}
		} else if (column.mode === "user") {
			const userData = readUserData(column.data);
			value = parseNumeric(userData.total);
		} else if (column.mode === "formula") {
			const tokens = readFormulaTokens(column.data);
			value = evaluateFormulaTokens(tokens, (refId) => totalValueInner(refId, visiting));
		}
		visiting.delete(columnId);
		totalCache.set(columnId, value);
		return value;
	};

	return {
		rowValue: (columnId, rowKey) => rowValueInner(columnId, rowKey, new Set()),
		totalValue: (columnId) => totalValueInner(columnId, new Set()),
	};
}

/** 行键 = 所有已绑定指标列的 group 并集(保持首次出现顺序)。 */
export function deriveSheetRowKeys(leaves: SheetColumnConfig[], previewRows: SheetPreviewMap): string[] {
	const keys: string[] = [];
	const seen = new Set<string>();
	for (const column of leaves) {
		if (column.mode !== "metric") continue;
		if (!readMetricData(column.data).id.trim()) continue;
		const rows = previewRows[column.id];
		if (!Array.isArray(rows)) continue;
		for (const row of rows) {
			const key = typeof row.group === "string" ? row.group : "";
			if (seen.has(key)) continue;
			seen.add(key);
			keys.push(key);
		}
	}
	return keys;
}

export function sortSheetRowKeys(
	leaves: SheetColumnConfig[],
	rowKeys: string[],
	resolver: SheetValueResolver,
): string[] {
	const sortColumns = leaves.filter(
		(column) =>
			(column.mode === "metric" || column.mode === "user" || column.mode === "formula") &&
			(column.sort === "asc" || column.sort === "desc"),
	);
	if (sortColumns.length === 0) return rowKeys;
	return [...rowKeys].sort((first, second) => {
		for (const column of sortColumns) {
			const a = resolver.rowValue(column.id, first);
			const b = resolver.rowValue(column.id, second);
			if (a === null && b === null) continue;
			if (a === null) return 1;
			if (b === null) return -1;
			if (a === b) continue;
			return column.sort === "desc" ? b - a : a - b;
		}
		return 0;
	});
}

/** 列级 TopN 配色:desc 命中优先,asc 只在未被覆盖时生效。 */
export function computeSheetRankMap(
	leaves: SheetColumnConfig[],
	rowKeys: string[],
	resolver: SheetValueResolver,
): SheetRankMap {
	const map: SheetRankMap = new Map();
	for (const column of leaves) {
		const rankColor = readColumnAppearance(column.appearance).rankColor;
		if (!rankColor) continue;
		const overrides = new Map<string, SheetRankOverride>();
		const rows = rowKeys
			.map((rowKey) => ({ rowKey, value: resolver.rowValue(column.id, rowKey) }))
			.filter((item): item is { rowKey: string; value: number } => typeof item.value === "number");
		if (rankColor.desc) {
			const top = [...rows].sort((a, b) => b.value - a.value).slice(0, rankColor.desc.topN);
			for (const item of top) {
				overrides.set(item.rowKey, { bg: rankColor.desc.bgColor, color: rankColor.desc.textColor });
			}
		}
		if (rankColor.asc) {
			const bottom = [...rows].sort((a, b) => a.value - b.value).slice(0, rankColor.asc.topN);
			for (const item of bottom) {
				if (overrides.has(item.rowKey)) continue;
				overrides.set(item.rowKey, { bg: rankColor.asc.bgColor, color: rankColor.asc.textColor });
			}
		}
		if (overrides.size > 0) map.set(column.id, overrides);
	}
	return map;
}

export function displaySheetRowKey(rowKey: string): string {
	if (!rowKey) return "（全部）";
	return rowKey.split("\u0000").join(" / ");
}

function displayGroupCellText(
	rowKey: string,
	groupColumns: SheetColumnConfig[],
	columnId: string,
	isTotal: boolean,
): string {
	if (isTotal) return groupColumns[0]?.id === columnId ? "合计" : "-";
	const index = groupColumns.findIndex((column) => column.id === columnId);
	if (index < 0) return "-";
	if (groupColumns.length === 1) return displaySheetRowKey(rowKey);
	const parts = rowKey.split("\u0000");
	if (parts.length === groupColumns.length) return parts[index] || "（空）";
	if (index === 0) return displaySheetRowKey(rowKey);
	return "-";
}

export function renderSheetBodyCellText(
	column: SheetColumnConfig,
	rowKey: string,
	groupColumns: SheetColumnConfig[],
	resolver: SheetValueResolver,
): string {
	if (column.id === SHEET_ROWKEY_COLUMN_ID) return displaySheetRowKey(rowKey);
	if (column.mode === "group") return displayGroupCellText(rowKey, groupColumns, column.id, false);
	if (column.mode === "user") {
		const userData = readUserData(column.data);
		const value = userData.values[rowKey];
		return value === undefined || value === null || value === "" ? "-" : String(value);
	}
	const value = resolver.rowValue(column.id, rowKey);
	if (value === null) return "-";
	if (column.mode === "metric") {
		const variant = readMetricData(column.data).variant;
		return formatSheetCellValue(value, variant, column.format);
	}
	return formatSheetCellValue(value, "current", column.format);
}

export function renderSheetTotalCellText(
	column: SheetColumnConfig,
	groupColumns: SheetColumnConfig[],
	resolver: SheetValueResolver,
): string {
	if (column.id === SHEET_ROWKEY_COLUMN_ID || column.mode === "group") {
		return displayGroupCellText("", groupColumns, column.id, true);
	}
	if (column.mode === "user") {
		const userData = readUserData(column.data);
		return userData.total !== undefined && userData.total !== "" ? userData.total : "-";
	}
	const value = resolver.totalValue(column.id);
	if (value === null) return "-";
	if (column.mode === "metric") {
		const variant = readMetricData(column.data).variant;
		return formatSheetCellValue(value, variant, column.format);
	}
	return formatSheetCellValue(value, "current", column.format);
}

export function isMetricColumnDrillable(column: SheetColumnConfig): boolean {
	if (column.mode !== "metric") return false;
	const metricData = readMetricData(column.data);
	if (!metricData.id.trim()) return false;
	if (metricData.variant === "current" || metricData.variant === "ly" || metricData.variant === "lp") return true;
	return false;
}

export function sheetVariantLabel(variant: SheetMetricVariant): string {
	return SHEET_VARIANT_META[variant]?.label ?? variant;
}

export type SheetViewData = {
	tree: SheetColumnConfig[];
	viewLeaves: SheetColumnConfig[];
	actualLeaves: SheetColumnConfig[];
	groupColumns: SheetColumnConfig[];
	headerGrid: SheetHeaderGrid;
	rowKeys: string[];
	rankMap: SheetRankMap;
	resolver: SheetValueResolver;
	hasSyntheticRowKey: boolean;
};

/** 画布/导出共用的完整视图数据。 */
export function buildSheetViewData(
	columns: SheetColumnConfig[],
	previewRows: SheetPreviewMap,
	totals: SheetTotalsMap,
): SheetViewData {
	const actualLeaves = collectLeafColumns(columns);
	const { tree, hasSyntheticRowKey } = buildSheetViewTree(columns);
	const viewLeaves = collectLeafColumns(tree);
	const groupColumns = viewLeaves.filter((column) => column.mode === "group");
	const resolver = createSheetValueResolver(actualLeaves, previewRows, totals);
	const rawRowKeys = deriveSheetRowKeys(actualLeaves, previewRows);
	const rowKeys = sortSheetRowKeys(actualLeaves, rawRowKeys, resolver);
	const rankMap = computeSheetRankMap(actualLeaves, rowKeys, resolver);
	return {
		tree,
		viewLeaves,
		actualLeaves,
		groupColumns,
		headerGrid: buildSheetHeaderGrid(tree),
		rowKeys,
		rankMap,
		resolver,
		hasSyntheticRowKey,
	};
}
