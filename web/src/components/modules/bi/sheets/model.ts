/**
 * 表格报表(Sheet)的配置模型、归一化、列树纯函数与公式求值。
 *
 * 约定:
 *  - 列树容器(有 children)没有 mode;叶子列 mode ∈ group | metric | user | formula;
 *  - group 叶子通常用于显示行键;user 即归档里的「指定/手工数据列」;
 *  - 所有 appearance / total / searchTime 都做容错读取,兼容旧配置与空值。
 */
import type { SheetColumnConfig, SheetColumnFormat, SheetConfig, SheetTotalConfig, TimeRange } from "#/lib/api/bi";
import { newId } from "#/lib/ids";
import {
	type BorderStyle,
	createDefaultSheetAppearance,
	formatBiNumber,
	isRecord,
	isVariantKey,
	readBiColumnAppearance,
	readBiSheetAppearance,
	SHEET_APPEARANCE_READ_OPTIONS,
	SHEET_VARIANT_META,
	type SheetAppearanceConfig,
	type VariantKey,
} from "../shared/model";

export const DEFAULT_COLUMN_WIDTH = 220;
export const SHEET_ROWKEY_COLUMN_ID = "__rowkey__";

export type SheetColumnMode = "group" | "metric" | "user" | "formula";
export type SheetMetricVariant = VariantKey;
type SheetTotalStrategy = "SUM" | "AVG" | "COUNT" | "MAX" | "MIN" | "NONE";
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

type SheetEditableConfig = {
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

function createEmptySheetConfig(): SheetEditableConfig {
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

// ─── 类型判定 ──────────────────────────────────────────────────────────

function isSheetColumnMode(value: unknown): value is SheetColumnMode {
	return value === "group" || value === "metric" || value === "user" || value === "formula";
}

function isSheetMetricVariant(value: unknown): value is SheetMetricVariant {
	return isVariantKey(value);
}

function isSheetTotalStrategy(value: unknown): value is SheetTotalStrategy {
	return (
		value === "SUM" || value === "AVG" || value === "COUNT" || value === "MAX" || value === "MIN" || value === "NONE"
	);
}

/** 容器列判定只看 children 是否非空;叶子列没有 children(或为空)。 */
export function isGroupColumn(column: SheetColumnConfig): boolean {
	return Array.isArray(column.children) && column.children.length > 0;
}

// ─── 容错读取 ──────────────────────────────────────────────────────────

export function readMetricData(data: unknown): SheetMetricData {
	if (!isRecord(data)) return { id: "", variant: "current" };
	return {
		id: typeof data.id === "string" ? data.id : "",
		variant: isVariantKey(data.variant) ? data.variant : "current",
	};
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
	const startTime = typeof raw.startTime === "string" ? raw.startTime : "";
	const endTime = typeof raw.endTime === "string" ? raw.endTime : "";
	if (!startTime || !endTime) return undefined;
	return { startTime, endTime };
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
	const appearance = readBiColumnAppearance(raw.appearance);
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

	const mode: SheetColumnMode = isSheetColumnMode(raw.mode) ? raw.mode : "metric";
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
			base.data = readMetricData(raw.data);
			break;
		case "user":
			base.data = readUserData(raw.data);
			break;
		case "formula":
			base.data = readFormulaTokens(raw.data);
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
		appearance: readBiSheetAppearance(raw.appearance, createDefaultSheetAppearance(), SHEET_APPEARANCE_READ_OPTIONS),
	};
}

/** 数值显示格式化:百分比变体乘 100 保留 2 位并默认带 %;其余千分位整数;空值 `-`。 */
export function formatSheetCellValue(
	value: number | null | undefined,
	variant: SheetMetricVariant,
	format: SheetColumnFormat | undefined,
): string {
	const meta = SHEET_VARIANT_META[variant] ?? SHEET_VARIANT_META.current;
	const decimal = meta.isPercent ? 2 : 0;
	return formatBiNumber(value, {
		empty: "-",
		percent: meta.isPercent,
		minimumFractionDigits: decimal,
		maximumFractionDigits: decimal,
		prefix: format?.prefix,
		suffix: format?.suffix,
	});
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

function maxDepth(columns: SheetColumnConfig[]): number {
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

type FormulaValidation = { ok: boolean; error?: string };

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
