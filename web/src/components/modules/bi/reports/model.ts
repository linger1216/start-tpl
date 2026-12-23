/**
 * 报告画布配置模型 —— 嵌套 data 形状、默认值、归一化与序列化。
 *
 * 约定:
 *  - 画布配置存 `{ components, canvas, width, height }`;
 *  - 组件为 `{ id, name, x, y, w, h, type, data }`,data 形状对齐归档 schema;
 *  - 读取时归一化嵌套 data 的形状/默认值,写入时统一序列化;
 *  - 未知字段保留在 `extra` 中并原样写回。
 */
import type { PreviewRow, TimeRange } from "#/lib/api/bi";
import { newId } from "#/lib/ids";
import { formatLocalDate } from "#/lib/time";
import {
	asNumber,
	asString,
	type ColumnAppearance,
	type ColumnRankColor,
	createDefaultTableAppearance,
	DRILLABLE_FIELDS,
	formatBiNumber,
	isRatioVariant,
	isRecord,
	isVariantKey,
	REPORT_APPEARANCE_READ_OPTIONS,
	readBiColumnAppearance,
	readBiSheetAppearance,
	readBiTextAppearance,
	type SheetAppearanceConfig,
	type TextAppearance,
	VARIANT_KEYS,
	VARIANT_OPTIONS,
	type VariantKey,
} from "../shared/model";

// ─── 基础枚举与常量 ────────────────────────────────────

const COMPONENT_TYPES = ["title", "text", "line", "bar", "pie", "digit", "sheet"] as const;
export type ComponentType = (typeof COMPONENT_TYPES)[number];

export const WIDGET_LABELS: Record<ComponentType, string> = {
	title: "标题",
	text: "文本框",
	line: "折线图",
	bar: "柱状图",
	pie: "饼图",
	digit: "指标卡",
	sheet: "表格",
};

export const WIDGET_DESCRIPTIONS: Record<ComponentType, string> = {
	title: "标题文字，可配置字体与对齐",
	text: "说明文字、时间与变量混排",
	line: "按分组展示趋势折线",
	bar: "按分组对比数值",
	pie: "按分组展示构成占比",
	digit: "大数字加副指标的指标卡",
	sheet: "绑定指标或引用已有报表",
};

const CANVAS_TYPES = ["grid", "dot", "white", "transparent"] as const;
export type CanvasType = (typeof CANVAS_TYPES)[number];

type Variants = VariantKey;

const COLUMN_KEYS = ["group", ...VARIANT_KEYS] as const;
export type ColumnKey = (typeof COLUMN_KEYS)[number];

export const COLUMN_OPTIONS: Array<{ value: ColumnKey; label: string }> = [
	{ value: "group", label: "分组" },
	...VARIANT_OPTIONS.map((option) => ({ value: option.value as ColumnKey, label: option.label })),
];

export const FILTER_OPS = ["=", "!=", ">", "<", ">=", "<="] as const;
export type FilterOp = (typeof FILTER_OPS)[number];

export const TEXT_ALIGN_OPTIONS = [
	{ value: "left", label: "左" },
	{ value: "center", label: "中" },
	{ value: "right", label: "右" },
] as const;

export const ROW_HEIGHT = 15;
export const GRID_GAP: readonly [number, number] = [4, 4] as const;
export const DEFAULT_CANVAS_WIDTH = 794;
export const DEFAULT_CANVAS_HEIGHT = 1123;

// ─── 默认字段 / 默认表格外观 ───────────────────────────

export type PreviewFieldConfig = {
	field: string;
	label?: string;
	visible?: boolean;
	drillable?: boolean;
	sort?: "none" | "asc" | "desc";
	appearance?: ColumnAppearance;
	[key: string]: unknown;
};

export const DEFAULT_FIELDS: PreviewFieldConfig[] = [
	{ field: "group", label: "分组", visible: true, sort: "none", appearance: {} },
	{ field: "current", label: "", visible: true, sort: "none", appearance: {} },
	{ field: "ly", label: "去年同期", visible: true, sort: "none", appearance: {} },
	{ field: "lp", label: "上个周期", visible: true, sort: "none", appearance: {} },
	{ field: "yoy", label: "同比%", visible: true, sort: "none", appearance: {} },
	{ field: "mom", label: "环比%", visible: true, sort: "none", appearance: {} },
	{ field: "share", label: "占比%", visible: true, sort: "none", appearance: {} },
];

export function createDefaultFields(): PreviewFieldConfig[] {
	return DEFAULT_FIELDS.map((field) => ({
		...field,
		appearance: field.appearance ? { ...field.appearance } : {},
	}));
}

// ─── 组件 data 形状 ────────────────────────────────────

export type PickYItem = {
	key: ColumnKey;
	prefix?: string;
	suffix?: string;
};

export type TemplateFilter = {
	key: ColumnKey;
	op?: FilterOp;
	value: string | number;
};

export type TemplateExpr = {
	metricId: string;
	pickX: "rows" | "total";
	pickY: PickYItem[];
	topN?: number;
	sort?: { by: ColumnKey; dir: "asc" | "desc" };
	filter?: TemplateFilter[];
	separator?: string;
	prefix?: string;
	suffix?: string;
	fixedTimeRange?: TimeRange;
	autoSign?: boolean;
	autoColor?: boolean;
	positiveColor?: string;
	negativeColor?: string;
};

export type TextSegment =
	| { mode: "text"; content: string; appearance?: TextAppearance }
	| { mode: "tpl"; expr: TemplateExpr; appearance?: TextAppearance }
	| { mode: "br" }
	| { mode: "divider" }
	| { mode: "time"; unit: "year" | "month" | "day"; appearance?: TextAppearance };

export type TitleData = {
	title: string;
	appearance: TextAppearance;
};

export type TextData = {
	indent?: number;
	align?: "left" | "center" | "right";
	segments: TextSegment[];
};

export type ChartAppearance = {
	legendBottom?: number;
	xRotate?: number;
	xInterval?: number;
	showAllXLabel?: boolean;
	horizontal?: boolean;
	stack?: boolean;
	showArea?: boolean;
	smooth?: boolean;
	roseType?: boolean;
	percent?: boolean;
};

export type LineData = {
	metricId: string;
	variants?: string[];
	fixedTimeRange?: TimeRange;
	appearance: ChartAppearance;
};

export type BarData = LineData;
export type PieData = LineData;

export type DigitSlot = {
	variant: Variants;
	prefix?: string;
	suffix?: string;
	label?: string;
	appearance: TextAppearance;
};

export type DigitData = {
	metricId: string;
	description?: string;
	fixedTimeRange?: TimeRange;
	digit1: DigitSlot;
	digit2: DigitSlot;
};

export type SheetMetricData = {
	mode: "metric";
	metricId: string;
	fixedTimeRange?: TimeRange;
	appearance?: SheetAppearanceConfig;
	fields?: PreviewFieldConfig[];
};

export type SheetSheetData = {
	mode: "sheet";
	sheetId: string;
};

export type SheetData = SheetMetricData | SheetSheetData;

type ComponentData = TitleData | TextData | LineData | BarData | PieData | DigitData | SheetData;

export type ReportComponent = {
	id: string;
	name: string;
	x: number;
	y: number;
	w: number;
	h: number;
	type: ComponentType;
	data: ComponentData;
	extra: Record<string, unknown>;
};

export type ReportConfig = {
	components: ReportComponent[];
	canvas: CanvasType;
	width: number;
	height: number;
};

export type EditableReport = {
	id: string | null;
	name: string;
	description: string;
	share: boolean;
	status: boolean;
	config: ReportConfig;
};

// ─── 类型守卫 / 小工具 ─────────────────────────────────

function clampDimension(value: unknown, fallback: number, min: number): number {
	const parsed = asNumber(value);
	if (parsed === undefined) return fallback;
	return Math.max(min, Math.round(parsed));
}

export function isComponentType(value: unknown): value is ComponentType {
	return typeof value === "string" && (COMPONENT_TYPES as readonly string[]).includes(value);
}

function isCanvasType(value: unknown): value is CanvasType {
	return typeof value === "string" && (CANVAS_TYPES as readonly string[]).includes(value);
}

/** 保留 variants 原始可选性: 未传入 undefined(渲染兜底 current), 空数组保持空数组(显示提示)。 */
function readVariantsOption(value: unknown): string[] | undefined {
	if (!Array.isArray(value)) return undefined;
	return [...new Set(value.filter((item): item is string => typeof item === "string" && isVariantKey(item)))];
}

// ─── 时间范围归一化 ────────────────────────────────────

function normalizeTimeText(value: unknown): string | undefined {
	if (value instanceof Date && !Number.isNaN(value.getTime())) return formatLocalDate(value);
	if (typeof value !== "string") return undefined;
	const text = value.trim();
	if (!text) return undefined;
	if (/^\d{4}-\d{2}-\d{2}$/.test(text)) return text;
	const parsed = new Date(text);
	if (Number.isNaN(parsed.getTime())) return text;
	return formatLocalDate(parsed);
}

function readTimeRange(raw: unknown): TimeRange | undefined {
	if (!isRecord(raw)) return undefined;
	const startTime = normalizeTimeText(raw.startTime);
	const endTime = normalizeTimeText(raw.endTime);
	if (!startTime || !endTime) return undefined;
	return { startTime, endTime };
}

export function timeRangeKey(range: TimeRange): string {
	return `${range.startTime}|${range.endTime}`;
}

export function dedupeBy<T, K>(items: readonly T[], keyFn: (item: T) => K): { unique: T[]; mapping: number[] } {
	const unique: T[] = [];
	const keyToIndex = new Map<K, number>();
	const mapping: number[] = [];
	for (const item of items) {
		const key = keyFn(item);
		let index = keyToIndex.get(key);
		if (index === undefined) {
			index = unique.length;
			unique.push(item);
			keyToIndex.set(key, index);
		}
		mapping.push(index);
	}
	return { unique, mapping };
}

// ─── 组件默认值 / 新建 ─────────────────────────────────

function defaultsForType(type: ComponentType): { w: number; h: number } {
	switch (type) {
		case "digit":
			return { w: 6, h: 5 };
		case "pie":
			return { w: 8, h: 8 };
		case "title":
			return { w: 8, h: 4 };
		case "text":
		case "bar":
		case "line":
			return { w: 12, h: 8 };
		case "sheet":
			return { w: 16, h: 10 };
	}
}

function createDefaultDigitSlot(variant: Variants): DigitSlot {
	return { variant, appearance: {} };
}

function createDefaultComponentData(type: ComponentType): ComponentData {
	switch (type) {
		case "title":
			return { title: "标题", appearance: { font: "system-ui, sans-serif" } };
		case "text":
			return { segments: [{ mode: "text", content: "" }] };
		case "line":
		case "bar":
		case "pie":
			return { metricId: "", variants: [], appearance: {} };
		case "digit":
			return {
				metricId: "",
				digit1: createDefaultDigitSlot("current"),
				digit2: createDefaultDigitSlot("ly"),
			};
		case "sheet":
			return {
				mode: "metric",
				metricId: "",
				fields: createDefaultFields(),
				appearance: createDefaultTableAppearance(),
			};
	}
}

export function createReportComponent(
	type: ComponentType,
	existing: readonly ReportComponent[] = [],
	position?: { x?: number; y?: number; cols?: number },
): ReportComponent {
	const size = defaultsForType(type);
	const bottom = existing.reduce((max, item) => Math.max(max, item.y + item.h), 0);
	const cols = position?.cols;
	return {
		id: newId(),
		name: WIDGET_LABELS[type],
		x: Math.max(0, Math.round(position?.x ?? 0)),
		y: Math.max(0, Math.round(position?.y ?? bottom)),
		w: cols ? Math.max(1, Math.min(size.w, cols)) : size.w,
		h: size.h,
		type,
		data: createDefaultComponentData(type),
		extra: {},
	};
}

export function duplicateReportComponent(source: ReportComponent): ReportComponent {
	return {
		...source,
		id: newId(),
		x: source.x,
		y: source.y + source.h,
		data: structuredClone(source.data),
		extra: structuredClone(source.extra ?? {}),
	};
}

export function createEmptyReport(): EditableReport {
	return {
		id: null,
		name: "",
		description: "",
		share: true,
		status: true,
		config: {
			components: [],
			canvas: "grid",
			width: DEFAULT_CANVAS_WIDTH,
			height: DEFAULT_CANVAS_HEIGHT,
		},
	};
}

// ─── 归一化嵌套 data ───────────────────────────────────

/** 片段外观可选: 归一化后为空时不写 appearance(与持久化形状一致)。 */
function readOptionalSegmentAppearance(raw: unknown): { appearance?: TextAppearance } {
	if (!isRecord(raw)) return {};
	const appearance = readBiTextAppearance(raw, {}, REPORT_APPEARANCE_READ_OPTIONS);
	return Object.keys(appearance).length > 0 ? { appearance } : {};
}

function normalizeSegment(raw: unknown): TextSegment | null {
	if (!isRecord(raw)) return null;
	if (raw.mode === "br") return { mode: "br" };
	if (raw.mode === "divider") return { mode: "divider" };
	if (raw.mode === "text") {
		return {
			mode: "text",
			content: typeof raw.content === "string" ? raw.content : "",
			...readOptionalSegmentAppearance(raw.appearance),
		};
	}
	if (raw.mode === "time") {
		const unit = raw.unit === "month" || raw.unit === "day" ? raw.unit : "year";
		return {
			mode: "time",
			unit,
			...readOptionalSegmentAppearance(raw.appearance),
		};
	}
	if (raw.mode === "tpl") {
		return {
			mode: "tpl",
			expr: normalizeTemplateExpr(raw.expr),
			...readOptionalSegmentAppearance(raw.appearance),
		};
	}
	return null;
}

function normalizePickY(raw: unknown): PickYItem[] {
	if (!Array.isArray(raw)) return [{ key: "current" }];
	const items: PickYItem[] = [];
	for (const item of raw) {
		if (!isRecord(item)) continue;
		const key = COLUMN_KEYS.includes(item.key as ColumnKey) ? (item.key as ColumnKey) : "current";
		items.push({
			key,
			...(typeof item.prefix === "string" && item.prefix ? { prefix: item.prefix } : {}),
			...(typeof item.suffix === "string" && item.suffix ? { suffix: item.suffix } : {}),
		});
	}
	return items.length > 0 ? items : [{ key: "current" }];
}

function normalizeTemplateExpr(raw: unknown): TemplateExpr {
	const record = isRecord(raw) ? raw : {};
	const pickY = normalizePickY(record.pickY);
	const filter = Array.isArray(record.filter)
		? record.filter
				.map((item): TemplateFilter | null => {
					if (!isRecord(item)) return null;
					const key = COLUMN_KEYS.includes(item.key as ColumnKey) ? (item.key as ColumnKey) : "group";
					const op = FILTER_OPS.includes(item.op as FilterOp) ? (item.op as FilterOp) : "=";
					const value =
						typeof item.value === "number" || typeof item.value === "string" ? item.value : String(item.value ?? "");
					return { key, op, value };
				})
				.filter((item): item is TemplateFilter => item !== null)
		: undefined;
	const sortRecord = isRecord(record.sort) ? record.sort : undefined;
	const sortBy =
		sortRecord && COLUMN_KEYS.includes(sortRecord.by as ColumnKey) ? (sortRecord.by as ColumnKey) : "current";
	const sortDir = sortRecord?.dir === "asc" ? "asc" : "desc";
	const topN = asNumber(record.topN);
	const fixedTimeRange = readTimeRange(record.fixedTimeRange);
	const expr: TemplateExpr = {
		metricId: asString(record.metricId) ?? "",
		pickX: record.pickX === "total" ? "total" : "rows",
		pickY,
	};
	if (topN !== undefined && topN >= 1) expr.topN = Math.round(topN);
	if (sortRecord && record.sort) expr.sort = { by: sortBy, dir: sortDir };
	if (filter && filter.length > 0) expr.filter = filter;
	if (typeof record.separator === "string") expr.separator = record.separator;
	if (typeof record.prefix === "string") expr.prefix = record.prefix;
	if (typeof record.suffix === "string") expr.suffix = record.suffix;
	if (fixedTimeRange) expr.fixedTimeRange = fixedTimeRange;
	if (record.autoSign === true) expr.autoSign = true;
	if (record.autoColor === true) expr.autoColor = true;
	if (typeof record.positiveColor === "string" && record.positiveColor) expr.positiveColor = record.positiveColor;
	if (typeof record.negativeColor === "string" && record.negativeColor) expr.negativeColor = record.negativeColor;
	return expr;
}

function readSheetFields(rawFields: unknown): PreviewFieldConfig[] {
	const rawList = Array.isArray(rawFields) ? rawFields : DEFAULT_FIELDS;
	return rawList.map((item) => {
		const record = isRecord(item) ? item : {};
		return {
			...record,
			field: typeof record.field === "string" ? record.field : "group",
			appearance: readBiColumnAppearance(record.appearance, REPORT_APPEARANCE_READ_OPTIONS),
		};
	});
}

function normalizeChartData(dataRaw: Record<string, unknown>): LineData {
	const appearance: ChartAppearance = isRecord(dataRaw.appearance) ? { ...dataRaw.appearance } : {};
	const result: LineData = {
		metricId: asString(dataRaw.metricId) ?? "",
		appearance,
	};
	const variants = readVariantsOption(dataRaw.variants);
	if (variants !== undefined) result.variants = variants;
	const fixedTimeRange = readTimeRange(dataRaw.fixedTimeRange);
	if (fixedTimeRange) result.fixedTimeRange = fixedTimeRange;
	return result;
}

function normalizeDigitData(dataRaw: Record<string, unknown>): DigitData {
	const readSlot = (raw: unknown, fallbackVariant: Variants): DigitSlot => {
		const slotRaw = isRecord(raw) ? raw : {};
		const slot: DigitSlot = {
			variant: isVariantKey(slotRaw.variant) ? slotRaw.variant : fallbackVariant,
			appearance: readBiTextAppearance(slotRaw.appearance, {}, REPORT_APPEARANCE_READ_OPTIONS),
		};
		if (typeof slotRaw.prefix === "string") slot.prefix = slotRaw.prefix;
		if (typeof slotRaw.suffix === "string") slot.suffix = slotRaw.suffix;
		if (typeof slotRaw.label === "string") slot.label = slotRaw.label;
		return slot;
	};
	const data: DigitData = {
		metricId: asString(dataRaw.metricId) ?? "",
		digit1: readSlot(dataRaw.digit1, "current"),
		digit2: readSlot(dataRaw.digit2, "ly"),
	};
	const description = asString(dataRaw.description);
	if (description !== undefined) data.description = description;
	const fixedTimeRange = readTimeRange(dataRaw.fixedTimeRange);
	if (fixedTimeRange) data.fixedTimeRange = fixedTimeRange;
	return data;
}

function normalizeSheetData(dataRaw: Record<string, unknown>): SheetData {
	if (dataRaw.mode === "sheet") {
		return { mode: "sheet", sheetId: asString(dataRaw.sheetId) ?? "" };
	}
	const data: SheetMetricData = {
		mode: "metric",
		metricId: asString(dataRaw.metricId) ?? "",
		fields: readSheetFields(dataRaw.fields),
		appearance: readBiSheetAppearance(
			dataRaw.appearance,
			createDefaultTableAppearance(),
			REPORT_APPEARANCE_READ_OPTIONS,
		),
	};
	const fixedTimeRange = readTimeRange(dataRaw.fixedTimeRange);
	if (fixedTimeRange) data.fixedTimeRange = fixedTimeRange;
	return data;
}

const COMPONENT_KEYS = new Set(["id", "name", "type", "x", "y", "w", "h", "data"]);

function normalizeReportComponent(raw: unknown, index: number): ReportComponent {
	const record = isRecord(raw) ? raw : {};
	const dataRaw = isRecord(record.data) ? record.data : {};
	const type = isComponentType(record.type) ? record.type : "text";
	const extra: Record<string, unknown> = {};
	for (const [key, value] of Object.entries(record)) {
		if (!COMPONENT_KEYS.has(key)) extra[key] = value;
	}
	const size = defaultsForType(type);
	const data: ComponentData = (() => {
		switch (type) {
			case "title":
				return {
					title: asString(dataRaw.title) ?? "标题",
					appearance: readBiTextAppearance(dataRaw.appearance, {}, REPORT_APPEARANCE_READ_OPTIONS),
				};
			case "text": {
				const segmentsRaw = Array.isArray(dataRaw.segments) ? dataRaw.segments : [];
				const segments = segmentsRaw
					.map(normalizeSegment)
					.filter((segment): segment is TextSegment => segment !== null);
				const result: TextData = { segments: segments.length > 0 ? segments : [{ mode: "text", content: "" }] };
				const indent = asNumber(dataRaw.indent);
				if (indent !== undefined) result.indent = Math.max(0, indent);
				const align = dataRaw.align;
				if (align === "left" || align === "center" || align === "right") result.align = align;
				return result;
			}
			case "line":
			case "bar":
			case "pie":
				return normalizeChartData(dataRaw);
			case "digit":
				return normalizeDigitData(dataRaw);
			case "sheet":
				return normalizeSheetData(dataRaw);
		}
	})();
	return {
		id: asString(record.id) ?? newId(),
		name: asString(record.name) ?? WIDGET_LABELS[type],
		x: Math.max(0, Math.round(asNumber(record.x) ?? 0)),
		y: Math.max(0, Math.round(asNumber(record.y) ?? index)),
		w: clampDimension(record.w, size.w, 1),
		h: clampDimension(record.h, size.h, 1),
		type,
		data,
		extra,
	};
}

function normalizeReportConfig(raw: unknown): ReportConfig {
	const record = isRecord(raw) ? raw : {};
	const components = Array.isArray(record.components)
		? record.components.map((item, index) => normalizeReportComponent(item, index))
		: [];
	const canvas: CanvasType = isCanvasType(record.canvas) ? record.canvas : "grid";
	const width = clampDimension(record.width, DEFAULT_CANVAS_WIDTH, 100);
	const height = clampDimension(record.height, DEFAULT_CANVAS_HEIGHT, 100);
	return { components, canvas, width, height };
}

export function normalizeReportRow(row: {
	id: string;
	name: string;
	description?: string | null;
	share?: number | null;
	status?: number | null;
	config?: unknown;
}): EditableReport {
	return {
		id: row.id,
		name: row.name ?? "",
		description: row.description ?? "",
		share: Number(row.share ?? 0) === 1,
		status: Number(row.status ?? 1) === 1,
		config: normalizeReportConfig(row.config),
	};
}

// ─── 序列化(写回嵌套 data) ──────────────────────────

/**
 * 持久化前的统一清理: 去掉 undefined,并把固定时间范围归一化(无效区间丢弃)。
 * 嵌套 data 在归一化阶段已对齐 schema,这里不再按组件类型镜像重建字段。
 */
function cleanPersistedValue(value: unknown, sanitizeTimeRanges = false): unknown {
	if (Array.isArray(value)) return value.map((entry) => cleanPersistedValue(entry, sanitizeTimeRanges));
	if (!isRecord(value)) return value;
	const out: Record<string, unknown> = {};
	for (const [key, entry] of Object.entries(value)) {
		if (entry === undefined) continue;
		const cleaned =
			sanitizeTimeRanges && key === "fixedTimeRange"
				? readTimeRange(entry)
				: cleanPersistedValue(entry, sanitizeTimeRanges);
		if (cleaned === undefined) continue;
		out[key] = cleaned;
	}
	return out;
}

const CHART_TYPES: ReadonlySet<ComponentType> = new Set(["line", "bar", "pie"]);

function serializeComponentData(component: ReportComponent): unknown {
	const data = cleanPersistedValue(component.data, true);
	if (!isRecord(data)) return data;
	// 引用报表模式只持久化 mode/sheetId,不写残余的 fields/appearance/时间范围。
	if (component.type === "sheet" && data.mode === "sheet") {
		return { mode: "sheet", sheetId: typeof data.sheetId === "string" ? data.sheetId : "" };
	}
	// 图表未配置 variants 时按既有存储写回 []; 归一化仍保留缺失状态供渲染兜底 current。
	if (CHART_TYPES.has(component.type)) {
		data.variants = Array.isArray(data.variants) ? data.variants : [];
	}
	return data;
}

function serializeReportComponent(component: ReportComponent): Record<string, unknown> {
	const extra = isRecord(component.extra) ? component.extra : {};
	return cleanPersistedValue({
		...extra,
		id: component.id,
		name: component.name ?? WIDGET_LABELS[component.type],
		x: Math.round(component.x),
		y: Math.round(component.y),
		w: Math.round(component.w),
		h: Math.round(component.h),
		type: component.type,
		data: serializeComponentData(component),
	}) as Record<string, unknown>;
}

export function serializeReportConfig(config: ReportConfig): {
	components: ReportComponent[];
	canvas: CanvasType;
	width: number;
	height: number;
} {
	return {
		components: config.components.map((component) => serializeReportComponent(component) as unknown as ReportComponent),
		canvas: config.canvas,
		width: Math.round(config.width),
		height: Math.round(config.height),
	};
}

/** JSON Tab / checksum 用:当前编辑器报告的可序列化快照。 */
export function snapshotReportState(report: EditableReport): Record<string, unknown> {
	return {
		id: report.id,
		name: report.name,
		description: report.description,
		share: report.share ? 1 : 0,
		status: report.status ? 1 : 0,
		config: serializeReportConfig(report.config),
	};
}

// ─── 画布几何 ──────────────────────────────────────────

export function gridCols(width: number): number {
	const stride = ROW_HEIGHT + GRID_GAP[0];
	return Math.max(1, Math.floor((width + GRID_GAP[0]) / stride));
}

export function gridRowCount(components: readonly ReportComponent[], minRows = 20): number {
	if (components.length === 0) return minRows;
	const maxBottom = components.reduce((max, item) => Math.max(max, (item.y ?? 0) + item.h), 0);
	return Math.max(minRows, maxBottom + 3);
}

export function gridHeightPx(rows: number): number {
	return ROW_HEIGHT * rows + GRID_GAP[1] * Math.max(0, rows - 1);
}

export function contentHeightPx(components: readonly ReportComponent[], minHeight = 0): number {
	const maxBottomRows = components.reduce((max, item) => Math.max(max, (item.y ?? 0) + item.h), 0);
	return Math.max(gridHeightPx(maxBottomRows), minHeight);
}

type GridPosition = {
	left: number;
	top: number;
	width: number;
	height: number;
};

/** 与 react-grid-layout 相同的位置计算公式,预览静态渲染与编辑器保持一致。 */
export function gridPositionOf(
	component: Pick<ReportComponent, "x" | "y" | "w" | "h">,
	configWidth: number,
): GridPosition {
	const cols = gridCols(configWidth);
	const colWidth = (configWidth - GRID_GAP[0] * (cols - 1)) / cols;
	const stridedCol = colWidth + GRID_GAP[0];
	const rowStride = ROW_HEIGHT + GRID_GAP[1];
	return {
		left: Math.round(stridedCol * (component.x ?? 0)),
		top: Math.round(rowStride * (component.y ?? 0)),
		width: Math.round(colWidth * component.w + Math.max(0, component.w - 1) * GRID_GAP[0]),
		height: Math.round(ROW_HEIGHT * component.h + Math.max(0, component.h - 1) * GRID_GAP[1]),
	};
}

export function snapLayout<T extends { x: number; y: number; w: number; h: number }>(layout: readonly T[]): T[] {
	return layout.map((item) => ({
		...item,
		x: Math.round(item.x),
		y: Math.round(item.y),
		w: Math.round(item.w),
		h: Math.round(item.h),
	}));
}

type LayoutBox = { i: string; x: number; y: number; w: number; h: number };

/** 解除布局重叠: 保持 movedIds 中点名的组件位置, 其余与它们重叠的组件依次向下推开。 */
export function resolveLayoutOverlaps<T extends LayoutBox>(items: readonly T[], movedIds: ReadonlySet<string>): T[] {
	const resolved = items.map((item) => ({ ...item }));
	const overlaps = (a: LayoutBox, b: LayoutBox) =>
		a.x < b.x + b.w && a.x + a.w > b.x && a.y < b.y + b.h && a.y + a.h > b.y;
	const placed = resolved.filter((item) => movedIds.has(item.i));
	const stationary = resolved.filter((item) => !movedIds.has(item.i)).sort((a, b) => a.y - b.y || a.x - b.x);
	for (const item of stationary) {
		let colliders = placed.filter((other) => overlaps(other, item));
		while (colliders.length > 0) {
			item.y = Math.max(...colliders.map((other) => other.y + other.h));
			colliders = placed.filter((other) => overlaps(other, item));
		}
		placed.push(item);
	}
	return resolved;
}

// ─── 数据读取 / 格式化 ─────────────────────────────────

/** 表格 / 文本模板用:百分比变体乘 100 保留 2 位并带 %,空值 "-";其余千分位整数。 */
export function formatReportCellValue(value: number | null | undefined, variant: string): string {
	const ratio = isRatioVariant(variant);
	return formatBiNumber(value, {
		empty: "-",
		percent: ratio,
		minimumFractionDigits: ratio ? 2 : 0,
		maximumFractionDigits: 2,
	});
}

/** 指标卡用:百分比变体乘 100 保留 1 位并带 %,其余千分位。 */
export function formatReportDigitValue(value: number | null | undefined, variant: string): string {
	const ratio = isRatioVariant(variant);
	return formatBiNumber(value, {
		empty: "-",
		percent: ratio,
		minimumFractionDigits: ratio ? 1 : 0,
		maximumFractionDigits: ratio ? 1 : 2,
	});
}

export function reportGroupLabel(group: string | null | undefined): string {
	const text = (group ?? "").split("\u0000").join(" / ");
	return text || "（空分组）";
}

export function isFieldDrillable(field: PreviewFieldConfig): boolean {
	if (typeof field.drillable === "boolean" && !field.drillable) return false;
	return DRILLABLE_FIELDS.includes(field.field);
}

export function rankForField(rows: readonly PreviewRow[], field: string, sort: "asc" | "desc"): number[] {
	const values = rows.map((row) => {
		const raw = (row as unknown as Record<string, unknown>)[field];
		if (raw === null || raw === undefined || raw === "") return Number.NaN;
		return Number(raw);
	});
	const order = rows
		.map((_, index) => index)
		.sort((a, b) => {
			const va = values[a];
			const vb = values[b];
			const aNaN = Number.isNaN(va);
			const bNaN = Number.isNaN(vb);
			if (aNaN && bNaN) return 0;
			if (aNaN) return 1;
			if (bNaN) return -1;
			return sort === "asc" ? va - vb : vb - va;
		});
	const ranks = new Array<number>(rows.length);
	order.forEach((rowIndex, rank) => {
		ranks[rowIndex] = Number.isNaN(values[rowIndex]) ? Number.POSITIVE_INFINITY : rank + 1;
	});
	return ranks;
}

export function resolveRankColorOverride(
	rule: ColumnRankColor | undefined,
	rank: number | undefined,
): { bg?: string; color?: string } {
	if (!rule || rank === undefined || rank <= 0 || rank > rule.topN) return {};
	return { bg: rule.bgColor, color: rule.textColor };
}

/** 把报告内可能出现的 Date / 字符串结束时间统一成 "YYYY-MM-DD" 供时间变量段使用。 */
export function dateTextOf(value: string | null | undefined): string {
	if (!value) return "";
	if (/^\d{4}-\d{2}-\d{2}/.test(value)) return value.slice(0, 10);
	const parsed = new Date(value);
	if (Number.isNaN(parsed.getTime())) return "";
	return formatLocalDate(parsed);
}

// ─── 列表页辅助 ────────────────────────────────────────

export function reportCanvasLabel(value: unknown): string {
	const canvas: CanvasType = isCanvasType(value) ? value : "grid";
	const labels: Record<CanvasType, string> = {
		grid: "网格",
		dot: "点阵",
		white: "纯白",
		transparent: "透明",
	};
	return labels[canvas];
}

export function reportComponentCount(row: { config?: unknown }): number {
	if (!isRecord(row.config)) return 0;
	return Array.isArray(row.config.components) ? row.config.components.length : 0;
}

export function sumReportComponentCount(rows: Array<{ config?: unknown }>): number {
	return rows.reduce((sum, row) => sum + reportComponentCount(row), 0);
}
