/**
 * 表格报表(Sheet)的配置模型、归一化、列树纯函数与公式求值。
 *
 * 约定:
 *  - 列树容器(有 children)没有 mode;叶子列 mode ∈ group | metric | user | formula;
 *  - group 叶子通常用于显示行键;user 即归档里的「指定/手工数据列」;
 *  - 所有 appearance / total / searchTime 都做容错读取,兼容旧配置与空值。
 */
import type { CSSProperties } from "react";

import type { SheetColumnConfig, SheetColumnFormat, SheetConfig, SheetTotalConfig, TimeRange } from "#/lib/api/bi";
import { newId } from "#/lib/ids";
import { formatLocalDate } from "#/lib/time";

export const DEFAULT_COLUMN_WIDTH = 220;
export const MIN_COLUMN_WIDTH = 60;
export const MAX_COLUMN_WIDTH = 640;
export const SHEET_ROWKEY_COLUMN_ID = "__rowkey__";

export type SheetColumnMode = "group" | "metric" | "user" | "formula";
export type SheetMetricVariant = "current" | "ly" | "lp" | "yoy" | "mom" | "share";
export type SheetTotalStrategy = "SUM" | "AVG" | "COUNT" | "MAX" | "MIN" | "NONE";
export type SheetSortValue = "asc" | "desc";

export type SheetFormulaToken =
	| { type: "ref"; columnId: string }
	| { type: "op"; operator: "+" | "-" | "*" | "/" }
	| { type: "num"; value: number };

export type SheetMetricData = {
	id: string;
	variant: SheetMetricVariant;
};

export type SheetUserData = {
	values: Record<string, string | number>;
	total?: string;
	groupMappingId?: string;
};

export type TextAppearance = {
	bg?: string;
	bold?: boolean;
	italic?: boolean;
	underline?: boolean;
	align?: "left" | "center" | "right";
	color?: string;
	fontSize?: number;
	font?: string;
};

export type DataAppearance = TextAppearance & {
	zebra?: boolean;
};

export type BorderStyle = "solid" | "none" | "dashed" | "dotted";

export type BorderAppearance = {
	style?: BorderStyle;
	color?: string;
	size?: number;
};

export type SheetAppearanceConfig = {
	border: BorderAppearance;
	header: TextAppearance;
	data: DataAppearance;
	total: TextAppearance;
};

export type ColumnRankColor = {
	topN: number;
	bgColor?: string;
	textColor?: string;
};

export type ColumnRankConfig = {
	asc?: ColumnRankColor;
	desc?: ColumnRankColor;
};

export type ColumnAppearance = {
	width?: number;
	rankColor?: ColumnRankConfig;
};

export type SheetEditableConfig = {
	columns: SheetColumnConfig[];
	total: SheetTotalConfig;
	appearance: SheetAppearanceConfig;
};

export type EditableSheet = {
	id: string | null;
	name: string;
	description: string;
	share: boolean;
	status: boolean;
	config: SheetEditableConfig;
};

export const SHEET_VARIANT_OPTIONS: Array<{
	value: SheetMetricVariant;
	label: string;
	description: string;
	isPercent: boolean;
}> = [
	{ value: "current", label: "本期", description: "当前周期数值", isPercent: false },
	{ value: "ly", label: "去年同期", description: "去年同周期", isPercent: false },
	{ value: "lp", label: "上期", description: "上一周期", isPercent: false },
	{ value: "yoy", label: "同比", description: "同比变化率", isPercent: true },
	{ value: "mom", label: "环比", description: "环比变化率", isPercent: true },
	{ value: "share", label: "占比", description: "分组占比", isPercent: true },
];

export const SHEET_VARIANT_META: Record<
	SheetMetricVariant,
	{ label: string; description: string; isPercent: boolean }
> = {
	current: { label: "本期", description: "当前周期数值", isPercent: false },
	ly: { label: "去年同期", description: "去年同周期", isPercent: false },
	lp: { label: "上期", description: "上一周期", isPercent: false },
	yoy: { label: "同比", description: "同比变化率", isPercent: true },
	mom: { label: "环比", description: "环比变化率", isPercent: true },
	share: { label: "占比", description: "分组占比", isPercent: true },
};

export const SHEET_TOTAL_STRATEGY_OPTIONS: Array<{ value: SheetTotalStrategy; label: string }> = [
	{ value: "SUM", label: "求和" },
	{ value: "AVG", label: "平均" },
	{ value: "COUNT", label: "计数" },
	{ value: "MAX", label: "最大" },
	{ value: "MIN", label: "最小" },
	{ value: "NONE", label: "不合计" },
];

export const DEFAULT_TOTAL_STRATEGIES: Record<SheetMetricVariant, SheetTotalStrategy> = {
	current: "SUM",
	ly: "SUM",
	lp: "SUM",
	yoy: "NONE",
	mom: "NONE",
	share: "NONE",
};

export const SHEET_COLUMN_MODE_OPTIONS: Array<{ value: Exclude<SheetColumnMode, "group">; label: string }> = [
	{ value: "metric", label: "指标列" },
	{ value: "user", label: "手工数据列" },
	{ value: "formula", label: "公式列" },
];

export const SHEET_SORT_OPTIONS: Array<{ value: "" | SheetSortValue; label: string }> = [
	{ value: "", label: "不排序" },
	{ value: "asc", label: "升序" },
	{ value: "desc", label: "降序" },
];

export const SHEET_BORDER_STYLE_OPTIONS: Array<{ value: BorderStyle; label: string }> = [
	{ value: "none", label: "无边框" },
	{ value: "solid", label: "实线" },
	{ value: "dashed", label: "虚线" },
	{ value: "dotted", label: "点线" },
];

export const SHEET_FONT_OPTIONS: Array<{ value: string; label: string }> = [
	{ value: "", label: "默认字体" },
	{ value: "system-ui, sans-serif", label: "系统无衬线" },
	{ value: "serif", label: "衬线" },
	{ value: "monospace", label: "等宽" },
	{ value: '"PingFang SC", "Microsoft YaHei", sans-serif', label: "苹方 / 雅黑" },
	{ value: '"SimSun", "Songti SC", serif', label: "宋体" },
	{ value: '"KaiTi", "STKaiti", serif', label: "楷体" },
];

export const DEFAULT_RANK_DESC: ColumnRankColor = { topN: 3, bgColor: "#22c55e", textColor: "#ffffff" };
export const DEFAULT_RANK_ASC: ColumnRankColor = { topN: 3, bgColor: "#ef4444", textColor: "#ffffff" };

export function createDefaultSheetAppearance(): SheetAppearanceConfig {
	return {
		border: { style: "none", color: "#e4e7ec", size: 1 },
		header: { bg: "#f5f5f5", bold: true, align: "center", color: "#000000", fontSize: 12 },
		data: { bg: "#fafafa", bold: false, align: "center", color: "#000000", fontSize: 12, zebra: true },
		total: { bg: "transparent", bold: true, align: "center", color: "#000000", fontSize: 12 },
	};
}

export function createEmptySheetConfig(): SheetEditableConfig {
	return {
		columns: [
			{
				id: newId(),
				label: "分组",
				mode: "group",
				data: {},
				appearance: { width: DEFAULT_COLUMN_WIDTH },
			},
		],
		total: { enabled: true, strategies: { ...DEFAULT_TOTAL_STRATEGIES } },
		appearance: createDefaultSheetAppearance(),
	};
}

export function createEditableSheet(): EditableSheet {
	return {
		id: null,
		name: "",
		description: "",
		share: true,
		status: true,
		config: createEmptySheetConfig(),
	};
}

export function createMetricLeafColumn(label = "新列"): SheetColumnConfig {
	return {
		id: newId(),
		label,
		mode: "metric",
		data: { id: "", variant: "current" } satisfies SheetMetricData,
		appearance: {},
	};
}

export function createMetricColumnFromMetric(
	name: string,
	metricId: string,
	variant: SheetMetricVariant = "current",
): SheetColumnConfig {
	return {
		id: newId(),
		label: name,
		mode: "metric",
		data: { id: metricId, variant } satisfies SheetMetricData,
		appearance: {},
	};
}

export function defaultSheetTimeRange(): TimeRange {
	const today = new Date();
	const monthStart = new Date(today.getFullYear(), today.getMonth(), 1);
	return { startTime: formatLocalDate(monthStart), endTime: formatLocalDate(today) };
}

// ─── 类型判定 ──────────────────────────────────────────────────────────

export function isSheetColumnMode(value: unknown): value is SheetColumnMode {
	return value === "group" || value === "metric" || value === "user" || value === "formula";
}

export function isSheetMetricVariant(value: unknown): value is SheetMetricVariant {
	return (
		value === "current" || value === "ly" || value === "lp" || value === "yoy" || value === "mom" || value === "share"
	);
}

export function isSheetTotalStrategy(value: unknown): value is SheetTotalStrategy {
	return (
		value === "SUM" || value === "AVG" || value === "COUNT" || value === "MAX" || value === "MIN" || value === "NONE"
	);
}

/** 容器列判定只看 children 是否非空;叶子列没有 children(或为空)。 */
export function isGroupColumn(column: SheetColumnConfig): boolean {
	return Array.isArray(column.children) && column.children.length > 0;
}

export function isGroupLeafColumn(column: SheetColumnConfig): boolean {
	return !isGroupColumn(column) && column.mode === "group";
}

// ─── 容错读取 ──────────────────────────────────────────────────────────

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

const LEGACY_VARIANT_MAP: Record<string, SheetMetricVariant> = {
	value: "current",
	current: "current",
	ly: "ly",
	lp: "lp",
	yoy: "yoy",
	mom: "mom",
	share: "share",
	yoy_value: "yoy",
	mom_value: "mom",
	yoy_rate: "yoy",
	mom_rate: "mom",
};

export function readMetricData(data: unknown): SheetMetricData {
	if (typeof data === "string") return { id: data, variant: "current" };
	if (!isRecord(data)) return { id: "", variant: "current" };
	const id = typeof data.id === "string" ? data.id : typeof data.metricId === "string" ? data.metricId : "";
	const rawVariant = typeof data.variant === "string" ? data.variant : "current";
	const variant = LEGACY_VARIANT_MAP[rawVariant] ?? (isSheetMetricVariant(rawVariant) ? rawVariant : "current");
	return { id, variant };
}

export function readUserData(data: unknown): SheetUserData {
	if (!isRecord(data)) return { values: {} };
	const values: Record<string, string | number> = {};
	if (isRecord(data.values)) {
		for (const [key, value] of Object.entries(data.values)) {
			if (typeof value === "string" || (typeof value === "number" && Number.isFinite(value))) {
				values[key] = value;
			}
		}
	}
	const rawTotal = data.total;
	const total =
		typeof rawTotal === "string"
			? rawTotal
			: typeof rawTotal === "number" && Number.isFinite(rawTotal)
				? String(rawTotal)
				: undefined;
	const groupMappingId = typeof data.groupMappingId === "string" ? data.groupMappingId : undefined;
	return {
		values,
		...(total !== undefined ? { total } : {}),
		...(groupMappingId ? { groupMappingId } : {}),
	};
}

export function readFormulaTokens(data: unknown): SheetFormulaToken[] {
	if (!Array.isArray(data)) return [];
	const tokens: SheetFormulaToken[] = [];
	for (const item of data) {
		if (!isRecord(item)) continue;
		if (item.type === "ref" && typeof item.columnId === "string") {
			tokens.push({ type: "ref", columnId: item.columnId });
		} else if (
			item.type === "op" &&
			(item.operator === "+" || item.operator === "-" || item.operator === "*" || item.operator === "/")
		) {
			tokens.push({ type: "op", operator: item.operator });
		} else if (item.type === "num" && typeof item.value === "number" && Number.isFinite(item.value)) {
			tokens.push({ type: "num", value: item.value });
		}
	}
	return tokens;
}

export function readColumnFormat(raw: unknown): SheetColumnFormat | undefined {
	if (!isRecord(raw)) return undefined;
	const prefix = typeof raw.prefix === "string" ? raw.prefix : undefined;
	const suffix = typeof raw.suffix === "string" ? raw.suffix : undefined;
	if (!prefix && !suffix) return undefined;
	return {
		...(prefix ? { prefix } : {}),
		...(suffix ? { suffix } : {}),
	};
}

export function readSearchTime(raw: unknown): TimeRange | undefined {
	if (!isRecord(raw)) return undefined;
	if (raw.mode === "user") return undefined;
	const startTime = typeof raw.startTime === "string" ? raw.startTime : "";
	const endTime = typeof raw.endTime === "string" ? raw.endTime : "";
	if (!startTime || !endTime) return undefined;
	return { startTime, endTime };
}

function readTextAppearance(raw: unknown, fallback: TextAppearance): TextAppearance {
	if (!isRecord(raw)) return { ...fallback };
	const next: TextAppearance = { ...fallback };
	if (typeof raw.bg === "string") next.bg = raw.bg;
	if (typeof raw.color === "string") next.color = raw.color;
	if (typeof raw.font === "string") next.font = raw.font;
	if (typeof raw.bold === "boolean") next.bold = raw.bold;
	if (typeof raw.italic === "boolean") next.italic = raw.italic;
	if (typeof raw.underline === "boolean") next.underline = raw.underline;
	if (raw.align === "left" || raw.align === "center" || raw.align === "right") next.align = raw.align;
	if (typeof raw.fontSize === "number" && Number.isFinite(raw.fontSize) && raw.fontSize > 0) {
		next.fontSize = raw.fontSize;
	}
	return next;
}

export function readSheetAppearance(raw: unknown): SheetAppearanceConfig {
	const defaults = createDefaultSheetAppearance();
	if (!isRecord(raw)) return defaults;
	const borderRaw = isRecord(raw.border) ? raw.border : {};
	const border: BorderAppearance = { ...defaults.border };
	if (
		borderRaw.style === "solid" ||
		borderRaw.style === "none" ||
		borderRaw.style === "dashed" ||
		borderRaw.style === "dotted"
	) {
		border.style = borderRaw.style;
	}
	if (typeof borderRaw.color === "string") border.color = borderRaw.color;
	if (typeof borderRaw.size === "number" && Number.isFinite(borderRaw.size) && borderRaw.size > 0) {
		border.size = borderRaw.size;
	}
	const dataRaw = readTextAppearance(raw.data, defaults.data);
	const data: DataAppearance = {
		...dataRaw,
		zebra: isRecord(raw.data) && typeof raw.data.zebra === "boolean" ? raw.data.zebra : defaults.data.zebra,
	};
	return {
		border,
		header: readTextAppearance(raw.header, defaults.header),
		data,
		total: readTextAppearance(raw.total, defaults.total),
	};
}

function readRankColor(raw: unknown): ColumnRankColor | undefined {
	if (!isRecord(raw)) return undefined;
	const topN = typeof raw.topN === "number" && Number.isFinite(raw.topN) ? Math.max(1, Math.round(raw.topN)) : 3;
	const bgColor = typeof raw.bgColor === "string" ? raw.bgColor : undefined;
	const textColor = typeof raw.textColor === "string" ? raw.textColor : undefined;
	return {
		topN,
		...(bgColor ? { bgColor } : {}),
		...(textColor ? { textColor } : {}),
	};
}

export function readColumnAppearance(raw: unknown): ColumnAppearance {
	if (!isRecord(raw)) return {};
	const appearance: ColumnAppearance = {};
	if (typeof raw.width === "number" && Number.isFinite(raw.width) && raw.width > 0) {
		appearance.width = Math.max(MIN_COLUMN_WIDTH, Math.min(MAX_COLUMN_WIDTH, Math.round(raw.width)));
	}
	if (isRecord(raw.rankColor)) {
		const asc = readRankColor(raw.rankColor.asc);
		const desc = readRankColor(raw.rankColor.desc);
		if (asc || desc) {
			appearance.rankColor = {
				...(asc ? { asc } : {}),
				...(desc ? { desc } : {}),
			};
		}
	}
	return appearance;
}

export function readTotalConfig(raw: unknown): SheetTotalConfig {
	const enabled = isRecord(raw) ? Boolean(raw.enabled) : false;
	const strategies: Record<string, string> = { ...DEFAULT_TOTAL_STRATEGIES };
	if (isRecord(raw) && isRecord(raw.strategies)) {
		for (const [key, value] of Object.entries(raw.strategies)) {
			const variant = key.toLowerCase();
			const strategy = typeof value === "string" ? value.toUpperCase() : "";
			if (isSheetMetricVariant(variant) && isSheetTotalStrategy(strategy)) {
				strategies[variant] = strategy;
			}
		}
	}
	return { enabled, strategies };
}

function normalizeColumnConfig(raw: unknown): SheetColumnConfig | null {
	if (!isRecord(raw)) return null;
	const id = typeof raw.id === "string" && raw.id ? raw.id : newId();
	const label = typeof raw.label === "string" ? raw.label : "未命名列";
	const hadChildrenKey = "children" in raw && Array.isArray(raw.children);
	const childList = hadChildrenKey
		? ((raw.children as unknown[]).map(normalizeColumnConfig).filter(Boolean) as SheetColumnConfig[])
		: [];
	const appearance = readColumnAppearance(raw.appearance);
	const searchTime = readSearchTime(raw.searchTime);

	if (childList.length > 0) {
		return {
			id,
			label,
			children: childList,
			...(searchTime ? { searchTime } : {}),
			appearance,
		};
	}
	if (hadChildrenKey && !raw.mode) return null;

	const rawMode = raw.mode;
	const mode: SheetColumnMode = rawMode === "specified" ? "user" : isSheetColumnMode(rawMode) ? rawMode : "metric";
	const base: SheetColumnConfig = {
		id,
		label,
		mode,
		appearance,
	};
	if (searchTime) base.searchTime = searchTime;
	const format = readColumnFormat(raw.format);
	if (format) base.format = format;
	if (raw.sort === "asc" || raw.sort === "desc") base.sort = raw.sort;
	switch (mode) {
		case "metric":
			base.data = readMetricData(raw.data ?? { metricId: raw.metricId, variant: raw.variant });
			break;
		case "user":
			base.data = readUserData(raw.data ?? { values: raw.values });
			break;
		case "formula":
			base.data = readFormulaTokens(raw.data ?? raw.expression);
			break;
		case "group":
			base.data = {};
			break;
	}
	return base;
}

export function normalizeSheetConfig(raw: unknown): SheetEditableConfig {
	const fallback = createEmptySheetConfig();
	if (!isRecord(raw)) return fallback;
	const columns = Array.isArray(raw.columns)
		? (raw.columns.map(normalizeColumnConfig).filter(Boolean) as SheetColumnConfig[])
		: [];
	return {
		columns,
		total: readTotalConfig(raw.total),
		appearance: readSheetAppearance(raw.appearance),
	};
}

/** 数值显示格式化:百分比变体乘 100 保留 2 位并默认带 %;其余千分位整数;空值 `-`。 */
export function formatSheetCellValue(
	value: number | null | undefined,
	variant: SheetMetricVariant,
	format: SheetColumnFormat | undefined,
): string {
	if (value === null || value === undefined || Number.isNaN(value)) return "-";
	const meta = SHEET_VARIANT_META[variant] ?? SHEET_VARIANT_META.current;
	const decimal = meta.isPercent ? 2 : 0;
	const displayValue = meta.isPercent ? value * 100 : value;
	const formatted = displayValue.toLocaleString("zh-CN", {
		minimumFractionDigits: decimal,
		maximumFractionDigits: decimal,
	});
	const prefix = format?.prefix ?? "";
	const suffix = format?.suffix ?? (meta.isPercent ? "%" : "");
	return `${prefix}${formatted}${suffix}`;
}

/** 编辑态配置 → 接口入参形状(只挑服务端约定的字段,保持外观对象完整)。 */
export function serializeSheetConfig(config: SheetEditableConfig): SheetConfig {
	return {
		columns: config.columns,
		total: config.total,
		appearance: config.appearance as unknown as Record<string, unknown>,
	};
}

// ─── 列树遍历 / 纯函数 ─────────────────────────────────────────────────

export function findColumn(columnId: string, columns: SheetColumnConfig[]): SheetColumnConfig | undefined {
	for (const column of columns) {
		if (column.id === columnId) return column;
		if (isGroupColumn(column)) {
			const found = findColumn(columnId, column.children ?? []);
			if (found) return found;
		}
	}
	return undefined;
}

export function collectLeafColumns(columns: SheetColumnConfig[]): SheetColumnConfig[] {
	const leaves: SheetColumnConfig[] = [];
	const visit = (list: SheetColumnConfig[]) => {
		for (const column of list) {
			if (isGroupColumn(column)) visit(column.children ?? []);
			else leaves.push(column);
		}
	};
	visit(columns);
	return leaves;
}

export function countLeaves(columns: SheetColumnConfig[]): number {
	let total = 0;
	for (const column of columns) {
		total += isGroupColumn(column) ? countLeaves(column.children ?? []) : 1;
	}
	return total;
}

export function maxDepth(columns: SheetColumnConfig[]): number {
	let depth = 0;
	for (const column of columns) {
		if (isGroupColumn(column)) depth = Math.max(depth, 1 + maxDepth(column.children ?? []));
	}
	return depth;
}

/** 列表页/状态栏用:实际叶子列数量。 */
export function countSheetLeafColumns(columns: SheetColumnConfig[]): number {
	return collectLeafColumns(columns).length;
}

/** 表头层数(单层 = 1)。 */
export function sheetHeaderDepth(columns: SheetColumnConfig[]): number {
	return Math.max(1, maxDepth(columns) + 1);
}

export function findColumnParent(
	columnId: string,
	columns: SheetColumnConfig[],
	parent: SheetColumnConfig | null = null,
): SheetColumnConfig | null | undefined {
	for (const column of columns) {
		if (column.id === columnId) return parent;
		if (isGroupColumn(column)) {
			const found = findColumnParent(columnId, column.children ?? [], column);
			if (found !== undefined) return found;
		}
	}
	return undefined;
}

/** 删除节点;父级分组因删除子列变空时一并剪掉,避免出现空容器。 */
export function removeColumnFromTree(columns: SheetColumnConfig[], columnId: string): SheetColumnConfig[] {
	const next: SheetColumnConfig[] = [];
	for (const column of columns) {
		if (column.id === columnId) continue;
		if (isGroupColumn(column)) {
			const children = removeColumnFromTree(column.children ?? [], columnId);
			if (children.length > 0) next.push({ ...column, children });
			continue;
		}
		next.push(column);
	}
	return next;
}

// ─── 列模式切换数据迁移 ────────────────────────────────────────────────

export function createColumnModeData(prev: SheetColumnConfig, mode: Exclude<SheetColumnMode, "group">): unknown {
	if (mode === "metric") {
		const prevData = prev.mode === "metric" ? readMetricData(prev.data) : { id: "", variant: "current" as const };
		return { id: prevData.id, variant: prevData.variant } satisfies SheetMetricData;
	}
	if (mode === "user") {
		const prevData = prev.mode === "user" ? readUserData(prev.data) : { values: {} };
		return {
			values: { ...prevData.values },
			...(prevData.total !== undefined ? { total: prevData.total } : {}),
			...(prevData.groupMappingId ? { groupMappingId: prevData.groupMappingId } : {}),
		} satisfies SheetUserData;
	}
	return prev.mode === "formula" ? [...readFormulaTokens(prev.data)] : ([] as SheetFormulaToken[]);
}

// ─── 公式校验 / 求值 ───────────────────────────────────────────────────

export type FormulaValidation = { ok: boolean; error?: string };

export function validateFormulaTokens(
	tokens: SheetFormulaToken[],
	allowedColumnIds: Iterable<string>,
): FormulaValidation {
	if (tokens.length === 0) return { ok: false, error: "公式不能为空" };
	const allowed = new Set(allowedColumnIds);
	let expectOperand = true;
	for (let index = 0; index < tokens.length; index += 1) {
		const token = tokens[index];
		if (token.type === "op") {
			if (expectOperand) return { ok: false, error: "运算符位置错误" };
			expectOperand = true;
			continue;
		}
		if (!expectOperand) return { ok: false, error: "运算符位置错误" };
		if (token.type === "ref") {
			if (!allowed.has(token.columnId)) return { ok: false, error: "公式引用了不可用的列" };
		} else if (!Number.isFinite(token.value)) {
			return { ok: false, error: "数字无效" };
		}
		expectOperand = false;
	}
	if (expectOperand) return { ok: false, error: "公式不能以运算符结尾" };
	return { ok: true };
}

/** 先乘除后加减;除零返回 null,空公式/引用缺失返回 null。 */
export function evaluateFormulaTokens(
	tokens: SheetFormulaToken[],
	resolveReference: (columnId: string) => number | null,
): number | null {
	if (tokens.length === 0) return null;
	const operands: number[] = [];
	const operators: Array<"+" | "-" | "*" | "/"> = [];
	let expectOperand = true;
	for (const token of tokens) {
		if (token.type === "op") {
			if (expectOperand) return null;
			operators.push(token.operator);
			expectOperand = true;
			continue;
		}
		if (!expectOperand) return null;
		let value: number | null;
		if (token.type === "num") value = Number.isFinite(token.value) ? token.value : null;
		else value = resolveReference(token.columnId);
		if (value === null || !Number.isFinite(value)) return null;
		operands.push(value);
		expectOperand = false;
	}
	if (expectOperand || operators.length !== operands.length - 1) return null;

	const values = [...operands];
	const pending = [...operators];
	for (let index = 0; index < pending.length; ) {
		const operator = pending[index];
		if (operator === "*" || operator === "/") {
			const left = values[index];
			const right = values[index + 1];
			if (operator === "/" && right === 0) return null;
			const computed = operator === "*" ? left * right : left / right;
			if (!Number.isFinite(computed)) return null;
			values.splice(index, 2, computed);
			pending.splice(index, 1);
			continue;
		}
		index += 1;
	}
	let accumulator = values[0];
	for (let index = 0; index < pending.length; index += 1) {
		const right = values[index + 1];
		accumulator = pending[index] === "+" ? accumulator + right : accumulator - right;
		if (!Number.isFinite(accumulator)) return null;
	}
	return Number.isFinite(accumulator) ? accumulator : null;
}

export function describeFormulaTokens(tokens: SheetFormulaToken[], labelOf: (columnId: string) => string): string {
	return tokens
		.map((token) => {
			if (token.type === "ref") return `[${labelOf(token.columnId)}]`;
			if (token.type === "num") return String(token.value);
			const labels: Record<string, string> = { "+": "+", "-": "−", "*": "×", "/": "÷" };
			return labels[token.operator] ?? token.operator;
		})
		.join(" ");
}

// ─── 外观样式 ──────────────────────────────────────────────────────────

export const ALIGN_CLASS: Record<string, string> = {
	left: "text-left",
	center: "text-center",
	right: "text-right",
};

export function toTextCssStyle(appearance: TextAppearance | undefined): CSSProperties {
	if (!appearance) return {};
	const style: CSSProperties = {};
	if (appearance.bg) style.backgroundColor = appearance.bg;
	if (appearance.color) style.color = appearance.color;
	if (appearance.bold !== undefined) style.fontWeight = appearance.bold ? 700 : 400;
	if (appearance.italic) style.fontStyle = "italic";
	if (appearance.underline) style.textDecoration = "underline";
	if (appearance.align) style.textAlign = appearance.align;
	if (appearance.fontSize !== undefined) style.fontSize = `${appearance.fontSize}px`;
	if (appearance.font) style.fontFamily = appearance.font;
	return style;
}

export function toBorderCssStyle(border: BorderAppearance | undefined): CSSProperties {
	if (!border || !border.style || border.style === "none") return { borderWidth: 0 };
	return {
		borderStyle: border.style,
		borderWidth: `${border.size ?? 1}px`,
		borderColor: border.color ?? "#e4e7ec",
	};
}
