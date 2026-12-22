/**
 * 报告画布配置模型 —— 嵌套 data 形状、默认值、旧版扁平结构归一化与序列化。
 *
 * 约定:
 *  - 画布配置存 `{ components, canvas, width, height }`;
 *  - 组件为 `{ id, name, x, y, w, h, type, data }`,data 形状对齐归档 schema;
 *  - 读取时兼容本项目旧版扁平结构(顶层 metricId / text / sheetId 等),写入时统一写回嵌套 data;
 *  - 未知字段保留在 `extra` 中并原样写回。
 */
import type { PreviewResult, PreviewRow, TimeRange } from "#/lib/api/bi";
import { newId } from "#/lib/ids";
import { formatLocalDate } from "#/lib/time";
import type {
	BorderAppearance,
	BorderStyle,
	ColumnAppearance,
	ColumnRankColor,
	ColumnRankConfig,
	DataAppearance,
	SheetAppearanceConfig,
	TextAppearance,
} from "../sheets/model";

export type {
	BorderAppearance,
	BorderStyle,
	ColumnAppearance,
	ColumnRankColor,
	ColumnRankConfig,
	DataAppearance,
	SheetAppearanceConfig,
	TextAppearance,
};

// ─── 基础枚举与常量 ────────────────────────────────────

export const COMPONENT_TYPES = ["title", "text", "line", "bar", "pie", "digit", "sheet"] as const;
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

export const METRIC_WIDGET_TYPES: readonly ComponentType[] = ["line", "bar", "pie", "digit"];

export const CANVAS_TYPES = ["grid", "dot", "white", "transparent"] as const;
export type CanvasType = (typeof CANVAS_TYPES)[number];

export const VARIANT_KEYS = ["current", "ly", "lp", "yoy", "mom", "share"] as const;
export type Variants = (typeof VARIANT_KEYS)[number];

export const VARIANT_META: Record<Variants, { label: string; isPercent: boolean }> = {
	current: { label: "指标值", isPercent: false },
	ly: { label: "去年同期", isPercent: false },
	lp: { label: "上个周期", isPercent: false },
	yoy: { label: "同比", isPercent: true },
	mom: { label: "环比", isPercent: true },
	share: { label: "占比", isPercent: true },
};

export const VARIANT_OPTIONS = VARIANT_KEYS.map((value) => ({
	value,
	label: VARIANT_META[value].label,
	isPercent: VARIANT_META[value].isPercent,
}));

export const COLUMN_KEYS = ["group", ...VARIANT_KEYS] as const;
export type ColumnKey = (typeof COLUMN_KEYS)[number];

export const COLUMN_OPTIONS: Array<{ value: ColumnKey; label: string }> = [
	{ value: "group", label: "分组" },
	...VARIANT_OPTIONS.map((option) => ({ value: option.value as ColumnKey, label: option.label })),
];

export const FILTER_OPS = ["=", "!=", ">", "<", ">=", "<="] as const;
export type FilterOp = (typeof FILTER_OPS)[number];

export const DRILLABLE_FIELDS: readonly string[] = ["current", "ly", "lp"];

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

export const DEFAULT_TABLE_APPEARANCE: SheetAppearanceConfig = {
	border: { style: "none", color: "#E4E4E7", size: 1 },
	header: { bold: true, fontSize: 12 },
	data: { fontSize: 12 },
	total: { bold: true, fontSize: 12 },
};

export function createDefaultFields(): PreviewFieldConfig[] {
	return DEFAULT_FIELDS.map((field) => ({
		...field,
		appearance: field.appearance ? { ...field.appearance } : {},
	}));
}

export function createDefaultTableAppearance(): SheetAppearanceConfig {
	return {
		border: { ...DEFAULT_TABLE_APPEARANCE.border },
		header: { ...DEFAULT_TABLE_APPEARANCE.header },
		data: { ...DEFAULT_TABLE_APPEARANCE.data },
		total: { ...DEFAULT_TABLE_APPEARANCE.total },
	};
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

export type Segment = TextSegment;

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

export type ComponentData = TitleData | TextData | LineData | BarData | PieData | DigitData | SheetData;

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

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

function asString(value: unknown): string | undefined {
	if (typeof value === "string") return value;
	if (typeof value === "number" && Number.isFinite(value)) return String(value);
	return undefined;
}

function asNumber(value: unknown): number | undefined {
	if (typeof value === "number" && Number.isFinite(value)) return value;
	if (typeof value === "string" && value.trim() !== "") {
		const parsed = Number(value);
		if (Number.isFinite(parsed)) return parsed;
	}
	return undefined;
}

function clampDimension(value: unknown, fallback: number, min: number): number {
	const parsed = asNumber(value);
	if (parsed === undefined) return fallback;
	return Math.max(min, Math.round(parsed));
}

export function isComponentType(value: unknown): value is ComponentType {
	return typeof value === "string" && (COMPONENT_TYPES as readonly string[]).includes(value);
}

export function isCanvasType(value: unknown): value is CanvasType {
	return typeof value === "string" && (CANVAS_TYPES as readonly string[]).includes(value);
}

export function isVariantKey(value: unknown): value is Variants {
	return typeof value === "string" && (VARIANT_KEYS as readonly string[]).includes(value);
}

export function isRatioVariant(variant: string): boolean {
	return variant === "yoy" || variant === "mom" || variant === "share";
}

export function variantLabel(variant: string): string {
	return isVariantKey(variant) ? VARIANT_META[variant].label : variant;
}

export function normalizeReportVariants(value: unknown, fallback: string[] = ["current"]): string[] {
	const list = Array.isArray(value) ? value.filter((item): item is string => typeof item === "string") : [];
	const selected = new Set(list.filter(isVariantKey));
	const ordered = VARIANT_KEYS.filter((key) => selected.has(key));
	if (ordered.length > 0) return ordered;
	return fallback.filter(isVariantKey);
}

/** 保留 variants 原始可选性: 未传入 undefined(渲染兜底 current), 空数组保持空数组(显示提示)。 */
export function readVariantsOption(value: unknown): string[] | undefined {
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

export function readTimeRange(raw: unknown): TimeRange | undefined {
	if (!isRecord(raw)) return undefined;
	const startTime = normalizeTimeText(raw.startTime);
	const endTime = normalizeTimeText(raw.endTime);
	if (!startTime || !endTime) return undefined;
	return { startTime, endTime };
}

export function sanitizeTimeRange(range: TimeRange | undefined | null): TimeRange | undefined {
	const start = normalizeTimeText(range?.startTime);
	const end = normalizeTimeText(range?.endTime);
	if (!start || !end) return undefined;
	return { startTime: start, endTime: end };
}

export function isCompleteTimeRange(range: TimeRange | undefined | null): range is TimeRange {
	return Boolean(sanitizeTimeRange(range));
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

// ─── 外观归一化 ────────────────────────────────────────

export function readTextAppearance(raw: unknown): TextAppearance {
	if (!isRecord(raw)) return {};
	const next: TextAppearance = {};
	if (typeof raw.bg === "string") next.bg = raw.bg;
	if (typeof raw.color === "string") next.color = raw.color;
	if (typeof raw.font === "string") next.font = raw.font;
	if (typeof raw.bold === "boolean") next.bold = raw.bold;
	if (typeof raw.italic === "boolean") next.italic = raw.italic;
	if (typeof raw.underline === "boolean") next.underline = raw.underline;
	if (raw.align === "left" || raw.align === "center" || raw.align === "right") next.align = raw.align;
	const fontSize = asNumber(raw.fontSize);
	if (fontSize !== undefined && fontSize > 0) next.fontSize = fontSize;
	return next;
}

function readRankColor(raw: unknown): ColumnRankColor | undefined {
	if (!isRecord(raw)) return undefined;
	const topN = Math.max(1, Math.round(asNumber(raw.topN) ?? 3));
	const next: ColumnRankColor = { topN };
	if (typeof raw.bgColor === "string") next.bgColor = raw.bgColor;
	if (typeof raw.textColor === "string") next.textColor = raw.textColor;
	return next;
}

export function readColumnAppearance(raw: unknown): ColumnAppearance {
	if (!isRecord(raw)) return {};
	const next: ColumnAppearance = {};
	const width = asNumber(raw.width);
	if (width !== undefined && width > 0) next.width = Math.max(60, Math.min(640, Math.round(width)));
	if (isRecord(raw.rankColor)) {
		const asc = readRankColor(raw.rankColor.asc);
		const desc = readRankColor(raw.rankColor.desc);
		if (asc || desc) {
			next.rankColor = {
				...(asc ? { asc } : {}),
				...(desc ? { desc } : {}),
			};
		}
	}
	return next;
}

export function readSheetAppearance(raw: unknown): SheetAppearanceConfig {
	const defaults = createDefaultTableAppearance();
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
	const borderSize = asNumber(borderRaw.size);
	if (borderSize !== undefined && borderSize > 0) border.size = borderSize;
	const dataText = readTextAppearance(raw.data);
	const data: DataAppearance = {
		...dataText,
		...(isRecord(raw.data) && typeof raw.data.zebra === "boolean" ? { zebra: raw.data.zebra } : {}),
	};
	return {
		border,
		header: readTextAppearance(raw.header),
		data,
		total: readTextAppearance(raw.total),
	};
}

// ─── 组件默认值 / 新建 ─────────────────────────────────

export function defaultsForType(type: ComponentType): { w: number; h: number } {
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

export function createDefaultDigitSlot(variant: Variants): DigitSlot {
	return { variant, appearance: {} };
}

export function createDefaultComponentData(type: ComponentType): ComponentData {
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

// ─── 读取旧版扁平结构 → 嵌套 data ──────────────────────

function normalizeSegment(raw: unknown): TextSegment | null {
	if (!isRecord(raw)) return null;
	if (raw.mode === "br") return { mode: "br" };
	if (raw.mode === "divider") return { mode: "divider" };
	if (raw.mode === "text") {
		return {
			mode: "text",
			content: typeof raw.content === "string" ? raw.content : "",
			...(isRecord(raw.appearance) ? { appearance: readTextAppearance(raw.appearance) } : {}),
		};
	}
	if (raw.mode === "time") {
		const unit = raw.unit === "month" || raw.unit === "day" ? raw.unit : "year";
		return {
			mode: "time",
			unit,
			...(isRecord(raw.appearance) ? { appearance: readTextAppearance(raw.appearance) } : {}),
		};
	}
	if (raw.mode === "tpl") {
		return {
			mode: "tpl",
			expr: normalizeTemplateExpr(raw.expr),
			...(isRecord(raw.appearance) ? { appearance: readTextAppearance(raw.appearance) } : {}),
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

export function normalizeTemplateExpr(raw: unknown): TemplateExpr {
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
	if (typeof record.positiveColor === "string") expr.positiveColor = record.positiveColor;
	if (typeof record.negativeColor === "string") expr.negativeColor = record.negativeColor;
	return expr;
}

function readSheetFields(rawFields: unknown, rawAppearance: unknown): PreviewFieldConfig[] {
	// 兼容归档老 schema: fields 可能是布尔对象或缺失
	const rawList = Array.isArray(rawFields) ? rawFields : null;
	const fields: PreviewFieldConfig[] = (rawList ?? DEFAULT_FIELDS).map((item) => {
		const record = isRecord(item) ? item : {};
		const field = typeof record.field === "string" ? record.field : "group";
		const next: PreviewFieldConfig = {
			...record,
			field,
			appearance: readColumnAppearance(record.appearance),
		};
		if (typeof record.label === "string") next.label = record.label;
		if (typeof record.visible === "boolean") next.visible = record.visible;
		if (typeof record.drillable === "boolean") next.drillable = record.drillable;
		if (record.sort === "asc" || record.sort === "desc" || record.sort === "none") next.sort = record.sort;
		return next;
	});

	// 迁移归档老形态: 表级 customs[] / widths[] 折叠进列级 appearance
	const legacyData = isRecord(rawAppearance) && isRecord(rawAppearance.data) ? rawAppearance.data : undefined;
	const legacyHeader = isRecord(rawAppearance) && isRecord(rawAppearance.header) ? rawAppearance.header : undefined;
	const customs = legacyData && Array.isArray(legacyData.customs) ? legacyData.customs : [];
	const widths = legacyHeader && Array.isArray(legacyHeader.widths) ? legacyHeader.widths : [];
	for (const field of fields) {
		const rule = customs.find((item) => isRecord(item) && item.field === field.field);
		if (isRecord(rule) && (rule.sort === "asc" || rule.sort === "desc")) {
			const dir = rule.sort;
			const topN = Math.max(1, Math.round(asNumber(rule.n) ?? 3));
			field.appearance = {
				...(field.appearance ?? {}),
				rankColor: {
					...(field.appearance?.rankColor ?? {}),
					[dir]: {
						topN,
						...(typeof rule.topColor === "string" ? { textColor: rule.topColor } : {}),
						...(typeof rule.bottomColor === "string" ? { bgColor: rule.bottomColor } : {}),
					},
				},
			};
		}
		const widthRule = widths.find((item) => isRecord(item) && item.field === field.field);
		if (isRecord(widthRule) && typeof widthRule.width === "number") {
			field.appearance = { ...(field.appearance ?? {}), width: widthRule.width };
		}
	}
	return fields;
}

function normalizeChartData(
	type: "line" | "bar" | "pie",
	dataRaw: Record<string, unknown>,
	record: Record<string, unknown>,
): LineData {
	const source = Object.keys(dataRaw).length > 0 ? dataRaw : record;
	const appearanceRaw = isRecord(dataRaw.appearance)
		? dataRaw.appearance
		: isRecord(record.appearance)
			? record.appearance
			: {};
	const appearance: ChartAppearance = { ...appearanceRaw };
	const result: LineData = {
		metricId: asString(source.metricId) ?? "",
		appearance,
	};
	const variants = readVariantsOption(source.variants);
	if (variants !== undefined) result.variants = variants;
	const fixedTimeRange = readTimeRange(source.fixedTimeRange);
	if (fixedTimeRange) result.fixedTimeRange = fixedTimeRange;
	if (type === "pie") {
		// pie 的 variants 保留数组形态(预览取第一个)
		if (result.variants === undefined && Array.isArray(source.variants)) result.variants = [];
	}
	return result;
}

function normalizeDigitData(dataRaw: Record<string, unknown>, record: Record<string, unknown>): DigitData {
	const source = Object.keys(dataRaw).length > 0 ? dataRaw : record;
	const legacyVariants = Array.isArray(record.variants)
		? record.variants
		: Array.isArray(dataRaw.variants)
			? dataRaw.variants
			: [];
	const legacyFirst =
		typeof legacyVariants[0] === "string" && isVariantKey(legacyVariants[0]) ? legacyVariants[0] : undefined;
	const legacyTopVariant =
		typeof record.variant === "string" && isVariantKey(record.variant) ? record.variant : undefined;
	const slot1Raw = isRecord(dataRaw.digit1) ? dataRaw.digit1 : {};
	const slot2Raw = isRecord(dataRaw.digit2) ? dataRaw.digit2 : {};
	const readSlot = (raw: Record<string, unknown>, fallbackVariant: Variants): DigitSlot => {
		const variant = typeof raw.variant === "string" && isVariantKey(raw.variant) ? raw.variant : fallbackVariant;
		const slot: DigitSlot = {
			variant,
			appearance: readTextAppearance(raw.appearance),
		};
		if (typeof raw.prefix === "string") slot.prefix = raw.prefix;
		if (typeof raw.suffix === "string") slot.suffix = raw.suffix;
		if (typeof raw.label === "string") slot.label = raw.label;
		return slot;
	};
	const data: DigitData = {
		metricId: asString(source.metricId) ?? "",
		digit1: readSlot(slot1Raw, legacyFirst ?? legacyTopVariant ?? "current"),
		digit2: readSlot(slot2Raw, "ly"),
	};
	const description = asString(source.description) ?? asString(record.description);
	if (description !== undefined) data.description = description;
	const fixedTimeRange = readTimeRange(source.fixedTimeRange);
	if (fixedTimeRange) data.fixedTimeRange = fixedTimeRange;
	return data;
}

function normalizeSheetData(dataRaw: Record<string, unknown>, record: Record<string, unknown>): SheetData {
	const dataHasMode = dataRaw.mode === "metric" || dataRaw.mode === "sheet";
	const legacySheetId = asString(record.sheetId);
	if (dataHasMode && dataRaw.mode === "sheet") {
		return { mode: "sheet", sheetId: asString(dataRaw.sheetId) ?? legacySheetId ?? "" };
	}
	if (!dataHasMode && "sheetId" in record && !dataRaw.metricId && !record.metricId) {
		return { mode: "sheet", sheetId: legacySheetId ?? "" };
	}
	const source = Object.keys(dataRaw).length > 0 ? dataRaw : record;
	const data: SheetMetricData = {
		mode: "metric",
		metricId: asString(source.metricId) ?? "",
		fields: readSheetFields(source.fields, source.appearance),
		appearance: readSheetAppearance(source.appearance),
	};
	const fixedTimeRange = readTimeRange(source.fixedTimeRange);
	if (fixedTimeRange) data.fixedTimeRange = fixedTimeRange;
	return data;
}

const LEGACY_FLAT_KEYS = new Set([
	"id",
	"name",
	"type",
	"x",
	"y",
	"w",
	"h",
	"data",
	"title",
	"text",
	"description",
	"metricId",
	"variants",
	"fixedTimeRange",
	"appearance",
	"sheetId",
	"variant",
	"digits",
	"digit1",
	"digit2",
	"mode",
	"fields",
]);

export function normalizeReportComponent(raw: unknown, index: number): ReportComponent {
	const record = isRecord(raw) ? raw : {};
	const dataRaw = isRecord(record.data) ? record.data : {};
	const type = isComponentType(record.type) ? record.type : "text";
	const extra: Record<string, unknown> = {};
	for (const [key, value] of Object.entries(record)) {
		if (!LEGACY_FLAT_KEYS.has(key)) extra[key] = value;
	}
	const size = defaultsForType(type);
	const data: ComponentData = (() => {
		switch (type) {
			case "title": {
				const title = asString(dataRaw.title) ?? asString(record.title) ?? "标题";
				const appearance = isRecord(dataRaw.appearance)
					? readTextAppearance(dataRaw.appearance)
					: readTextAppearance(record.appearance);
				return { title, appearance };
			}
			case "text": {
				const segmentsRaw = Array.isArray(dataRaw.segments) ? dataRaw.segments : null;
				let segments: TextSegment[];
				if (segmentsRaw) {
					segments = segmentsRaw.map(normalizeSegment).filter((segment): segment is TextSegment => segment !== null);
				} else {
					const legacyText = asString(dataRaw.text) ?? asString(record.text) ?? "";
					segments = [{ mode: "text", content: legacyText }];
				}
				if (segments.length === 0) segments = [{ mode: "text", content: "" }];
				const result: TextData = { segments };
				const indent = asNumber(dataRaw.indent);
				if (indent !== undefined) result.indent = Math.max(0, indent);
				const align = dataRaw.align;
				if (align === "left" || align === "center" || align === "right") result.align = align;
				return result;
			}
			case "line":
			case "bar":
			case "pie":
				return normalizeChartData(type, dataRaw, record);
			case "digit":
				return normalizeDigitData(dataRaw, record);
			case "sheet":
				return normalizeSheetData(dataRaw, record);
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

export function normalizeReportConfig(raw: unknown): ReportConfig {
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
	share?: number | boolean | null;
	status?: number | boolean | null;
	config?: unknown;
}): EditableReport {
	return {
		id: row.id,
		name: row.name ?? "",
		description: row.description ?? "",
		share: typeof row.share === "boolean" ? row.share : Number(row.share ?? 0) === 1,
		status: typeof row.status === "boolean" ? row.status : Number(row.status ?? 1) === 1,
		config: normalizeReportConfig(row.config),
	};
}

// ─── 序列化(写回嵌套 data) ──────────────────────────

function stripUndefined(value: unknown): unknown {
	if (Array.isArray(value)) return value.map(stripUndefined);
	if (isRecord(value)) {
		const out: Record<string, unknown> = {};
		for (const [key, entry] of Object.entries(value)) {
			if (entry === undefined) continue;
			out[key] = stripUndefined(entry);
		}
		return out;
	}
	return value;
}

function serializeTextAppearance(appearance: TextAppearance | undefined): TextAppearance | undefined {
	if (!appearance) return undefined;
	const cleaned = readTextAppearance(appearance);
	return Object.keys(cleaned).length > 0 ? cleaned : undefined;
}

function serializeSegment(segment: TextSegment): unknown {
	if (segment.mode === "text") {
		const out: Record<string, unknown> = { mode: "text", content: segment.content };
		const appearance = serializeTextAppearance(segment.appearance);
		if (appearance) out.appearance = appearance;
		return out;
	}
	if (segment.mode === "tpl") {
		const out: Record<string, unknown> = { mode: "tpl", expr: serializeTemplateExpr(segment.expr) };
		const appearance = serializeTextAppearance(segment.appearance);
		if (appearance) out.appearance = appearance;
		return out;
	}
	if (segment.mode === "time") {
		const out: Record<string, unknown> = { mode: "time", unit: segment.unit };
		const appearance = serializeTextAppearance(segment.appearance);
		if (appearance) out.appearance = appearance;
		return out;
	}
	return { mode: segment.mode };
}

function serializeTemplateExpr(expr: TemplateExpr): Record<string, unknown> {
	const out: Record<string, unknown> = {
		metricId: expr.metricId ?? "",
		pickX: expr.pickX === "total" ? "total" : "rows",
		pickY: (expr.pickY?.length ? expr.pickY : [{ key: "current" as ColumnKey }]).map((item: PickYItem) => ({
			key: item.key,
			...(item.prefix ? { prefix: item.prefix } : {}),
			...(item.suffix ? { suffix: item.suffix } : {}),
		})),
	};
	if (expr.topN !== undefined && expr.topN >= 1) out.topN = Math.round(expr.topN);
	if (expr.sort) out.sort = { by: expr.sort.by, dir: expr.sort.dir === "asc" ? "asc" : "desc" };
	if (expr.filter && expr.filter.length > 0) {
		out.filter = expr.filter.map((item) => ({
			key: item.key,
			op: item.op ?? "=",
			value: item.value,
		}));
	}
	if (expr.separator !== undefined) out.separator = expr.separator;
	if (expr.prefix !== undefined) out.prefix = expr.prefix;
	if (expr.suffix !== undefined) out.suffix = expr.suffix;
	const fixedTimeRange = sanitizeTimeRange(expr.fixedTimeRange);
	if (fixedTimeRange) out.fixedTimeRange = fixedTimeRange;
	if (expr.autoSign) out.autoSign = true;
	if (expr.autoColor) out.autoColor = true;
	if (expr.positiveColor) out.positiveColor = expr.positiveColor;
	if (expr.negativeColor) out.negativeColor = expr.negativeColor;
	return out;
}

function serializeSheetFields(fields: PreviewFieldConfig[] | undefined): unknown[] {
	const list = Array.isArray(fields) ? fields : DEFAULT_FIELDS;
	return list.map((field) => {
		const out: Record<string, unknown> = { ...field, field: field.field };
		if (field.appearance && Object.keys(field.appearance).length > 0) {
			out.appearance = readColumnAppearance(field.appearance);
		} else {
			out.appearance = {};
		}
		return stripUndefined(out);
	});
}

function serializeComponentData(component: ReportComponent): unknown {
	const { type, data } = component;
	switch (type) {
		case "title": {
			const title = data as TitleData;
			const out: Record<string, unknown> = {
				title: title.title ?? "",
				appearance: serializeTextAppearance(title.appearance) ?? {},
			};
			return out;
		}
		case "text": {
			const text = data as TextData;
			const out: Record<string, unknown> = {
				segments: (text.segments ?? []).map(serializeSegment),
			};
			if (text.indent !== undefined) out.indent = text.indent;
			if (text.align) out.align = text.align;
			return out;
		}
		case "line":
		case "bar":
		case "pie": {
			const chart = data as LineData;
			const out: Record<string, unknown> = {
				metricId: chart.metricId ?? "",
				appearance: stripUndefined(chart.appearance ?? {}),
			};
			if (chart.variants !== undefined) out.variants = chart.variants;
			else out.variants = [];
			const fixedTimeRange = sanitizeTimeRange(chart.fixedTimeRange);
			if (fixedTimeRange) out.fixedTimeRange = fixedTimeRange;
			return out;
		}
		case "digit": {
			const digit = data as DigitData;
			const serializeSlot = (slot: DigitSlot | undefined, fallback: Variants) => {
				const value = slot ?? { variant: fallback, appearance: {} };
				const out: Record<string, unknown> = {
					variant: isVariantKey(value.variant) ? value.variant : fallback,
					appearance: serializeTextAppearance(value.appearance) ?? {},
				};
				if (value.prefix !== undefined) out.prefix = value.prefix;
				if (value.suffix !== undefined) out.suffix = value.suffix;
				if (value.label !== undefined) out.label = value.label;
				return out;
			};
			const out: Record<string, unknown> = {
				metricId: digit.metricId ?? "",
				digit1: serializeSlot(digit.digit1, "current"),
				digit2: serializeSlot(digit.digit2, "ly"),
			};
			if (digit.description !== undefined) out.description = digit.description;
			const fixedTimeRange = sanitizeTimeRange(digit.fixedTimeRange);
			if (fixedTimeRange) out.fixedTimeRange = fixedTimeRange;
			return out;
		}
		case "sheet": {
			const sheet = data as SheetData;
			if (sheet.mode === "sheet") {
				return { mode: "sheet", sheetId: sheet.sheetId ?? "" };
			}
			const out: Record<string, unknown> = {
				mode: "metric",
				metricId: sheet.metricId ?? "",
				fields: serializeSheetFields(sheet.fields),
				appearance: readSheetAppearance(sheet.appearance),
			};
			const fixedTimeRange = sanitizeTimeRange(sheet.fixedTimeRange);
			if (fixedTimeRange) out.fixedTimeRange = fixedTimeRange;
			return out;
		}
	}
}

export function serializeReportComponent(component: ReportComponent): Record<string, unknown> {
	const extra = isRecord(component.extra) ? component.extra : {};
	return stripUndefined({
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

export type GridPosition = {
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

export type LayoutBox = { i: string; x: number; y: number; w: number; h: number };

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

export function parseDimension(raw: string, fallback: number): number {
	const parsed = Number(raw);
	if (!Number.isFinite(parsed) || !Number.isInteger(parsed)) return fallback;
	return parsed;
}

// ─── 数据读取 / 格式化 ─────────────────────────────────

export function readPreviewVariant(row: PreviewRow | null | undefined, variant: string): number | null {
	if (!row) return null;
	const value = (row as unknown as Record<string, unknown>)[variant];
	return typeof value === "number" && Number.isFinite(value) ? value : null;
}

export function rowValueOf(row: PreviewRow | null | undefined, key: ColumnKey): unknown {
	if (!row) return null;
	return (row as unknown as Record<string, unknown>)[key] ?? null;
}

/** 表格 / 文本模板用:百分比变体乘 100 保留 2 位并带 %,空值 "-";其余千分位整数。 */
export function formatReportCellValue(value: number | null | undefined, variant: string): string {
	if (value === null || value === undefined || Number.isNaN(value)) return "-";
	if (isRatioVariant(variant)) {
		const percent = value * 100;
		const formatted = percent.toLocaleString("zh-CN", {
			minimumFractionDigits: 2,
			maximumFractionDigits: 2,
		});
		return `${formatted}%`;
	}
	return value.toLocaleString("zh-CN", {
		minimumFractionDigits: 0,
		maximumFractionDigits: 2,
	});
}

/** 指标卡用:百分比变体乘 100 保留 1 位并带 %,其余千分位。 */
export function formatReportDigitValue(value: number | null | undefined, variant: string): string {
	if (value === null || value === undefined || Number.isNaN(value)) return "-";
	if (isRatioVariant(variant)) {
		const percent = value * 100;
		return `${percent.toLocaleString("zh-CN", { minimumFractionDigits: 1, maximumFractionDigits: 1 })}%`;
	}
	return value.toLocaleString("zh-CN", { minimumFractionDigits: 0, maximumFractionDigits: 2 });
}

export function reportGroupLabel(group: string | null | undefined): string {
	const text = (group ?? "").split("\u0000").join(" / ");
	return text || "（空分组）";
}

export function readDigitSource(result: PreviewResult | null | undefined): {
	row: PreviewRow | null;
	label: string;
} {
	if (!result) return { row: null, label: "" };
	if (result.total) return { row: result.total, label: "合计" };
	const first = result.rows[0];
	if (first) return { row: first, label: reportGroupLabel(first.group) };
	return { row: null, label: "" };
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

export const DEFAULT_SIGN_COLORS = {
	positive: "#22c55e",
	negative: "#ef4444",
	zero: "#6b7280",
} as const;

export function signColor(sign: number, positive?: string, negative?: string): string {
	if (sign > 0) return positive ?? DEFAULT_SIGN_COLORS.positive;
	if (sign < 0) return negative ?? DEFAULT_SIGN_COLORS.negative;
	return DEFAULT_SIGN_COLORS.zero;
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
