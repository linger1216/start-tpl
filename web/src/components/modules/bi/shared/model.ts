/**
 * BI 表格(Sheet)/报告(Report)/指标(Metric)共用的前端模型:
 * 变体元数据、数值格式化、文本外观模型、容错读取器与 CSS 样式转换。
 *
 * 各模块原有的默认值/容错差异通过参数区分,存储形状与渲染输出保持一致:
 *  - 表格读取外观时文本外观缺字段回退默认值,数字只收 number;
 *  - 报告读取外观时容忍数字字符串、保留空字符串 rankColor、不合并文本默认值。
 */
import type { CSSProperties } from "react";

import type { PreviewRow, TimeRange } from "#/lib/api/bi";
import { formatLocalDate } from "#/lib/time";

// ─── 变体元数据 ────────────────────────────────────────────────────────

export const VARIANT_KEYS = ["current", "ly", "lp", "yoy", "mom", "share"] as const;
export type VariantKey = (typeof VARIANT_KEYS)[number];

export function isVariantKey(value: unknown): value is VariantKey {
	return typeof value === "string" && (VARIANT_KEYS as readonly string[]).includes(value);
}

export function isRatioVariant(variant: string): boolean {
	return variant === "yoy" || variant === "mom" || variant === "share";
}

/** 报告/指标卡文案(指标值 / 上个周期);表格列文案用 SHEET_VARIANT_META(本期 / 上期)。 */
export const VARIANT_META: Record<VariantKey, { label: string; isPercent: boolean }> = {
	current: { label: "指标值", isPercent: false },
	ly: { label: "去年同期", isPercent: false },
	lp: { label: "上个周期", isPercent: false },
	yoy: { label: "同比", isPercent: true },
	mom: { label: "环比", isPercent: true },
	share: { label: "占比", isPercent: true },
};

export const VARIANT_OPTIONS: Array<{ value: VariantKey; label: string; isPercent: boolean }> = VARIANT_KEYS.map(
	(value) => ({
		value,
		label: VARIANT_META[value].label,
		isPercent: VARIANT_META[value].isPercent,
	}),
);

export const SHEET_VARIANT_META: Record<VariantKey, { label: string; description: string; isPercent: boolean }> = {
	current: { label: "本期", description: "当前周期数值", isPercent: false },
	ly: { label: "去年同期", description: "去年同周期", isPercent: false },
	lp: { label: "上期", description: "上一周期", isPercent: false },
	yoy: { label: "同比", description: "同比变化率", isPercent: true },
	mom: { label: "环比", description: "环比变化率", isPercent: true },
	share: { label: "占比", description: "分组占比", isPercent: true },
};

export const SHEET_VARIANT_OPTIONS: Array<{
	value: VariantKey;
	label: string;
	description: string;
	isPercent: boolean;
}> = VARIANT_KEYS.map((value) => ({ value, ...SHEET_VARIANT_META[value] }));

export function variantLabel(variant: string): string {
	return isVariantKey(variant) ? VARIANT_META[variant].label : variant;
}

export const DRILLABLE_FIELDS: readonly string[] = ["current", "ly", "lp"];

// ─── 数值格式化 ────────────────────────────────────────────────────────

type BiNumberFormatOptions = {
	/** 空值占位符,默认 "-" */
	empty?: string;
	/** 最少小数位,默认 0 */
	minimumFractionDigits?: number;
	/** 最多小数位,默认等于 minimumFractionDigits */
	maximumFractionDigits?: number;
	/** 按 zh-CN 千分位本地化;false 用 toFixed(指标预览沿用的无千分位输出) */
	grouping?: boolean;
	/** 乘 100 并用百分比展示 */
	percent?: boolean;
	/** 正数带 "+" 号 */
	signed?: boolean;
	prefix?: string;
	/** 后缀缺省时:百分比为 "%",其余为空串 */
	suffix?: string;
};

/**
 * BI 数值/比率统一格式化。
 * 分组路径沿用 `toLocaleString("zh-CN")`;非分组路径沿用 `toFixed` + 手动符号,
 * 两种路径分别与报告/表格、指标预览的既有输出一致。
 */
export function formatBiNumber(value: number | null | undefined, options: BiNumberFormatOptions = {}): string {
	const {
		empty = "-",
		minimumFractionDigits = 0,
		maximumFractionDigits = minimumFractionDigits,
		grouping = true,
		percent = false,
		signed = false,
		prefix = "",
		suffix,
	} = options;
	if (value === null || value === undefined || Number.isNaN(value)) return empty;
	const scaled = percent ? value * 100 : value;
	const resolvedSuffix = suffix ?? (percent ? "%" : "");
	if (grouping) {
		const text = scaled.toLocaleString("zh-CN", { minimumFractionDigits, maximumFractionDigits });
		const signedText = signed && scaled > 0 ? `+${text}` : text;
		return `${prefix}${signedText}${resolvedSuffix}`;
	}
	const text = `${Math.abs(scaled).toFixed(maximumFractionDigits)}${resolvedSuffix}`;
	if (scaled === 0) return `${prefix}${text}`;
	const sign = scaled > 0 ? (signed ? "+" : "") : "-";
	return `${prefix}${sign}${text}`;
}

// ─── 外观模型与默认值 ──────────────────────────────────────────────────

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

type DataAppearance = TextAppearance & {
	zebra?: boolean;
};

export type BorderStyle = "solid" | "none" | "dashed" | "dotted";

type BorderAppearance = {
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

export const MIN_COLUMN_WIDTH = 60;
export const MAX_COLUMN_WIDTH = 640;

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

const DEFAULT_SIGN_COLORS = {
	positive: "#22c55e",
	negative: "#ef4444",
	zero: "#6b7280",
} as const;

export function signColor(sign: number, positive?: string, negative?: string): string {
	if (sign > 0) return positive ?? DEFAULT_SIGN_COLORS.positive;
	if (sign < 0) return negative ?? DEFAULT_SIGN_COLORS.negative;
	return DEFAULT_SIGN_COLORS.zero;
}

export function createDefaultSheetAppearance(): SheetAppearanceConfig {
	return {
		border: { style: "none", color: "#e4e7ec", size: 1 },
		header: { bg: "#f5f5f5", bold: true, align: "center", color: "#000000", fontSize: 12 },
		data: { bg: "#fafafa", bold: false, align: "center", color: "#000000", fontSize: 12, zebra: true },
		total: { bg: "transparent", bold: true, align: "center", color: "#000000", fontSize: 12 },
	};
}

const DEFAULT_TABLE_APPEARANCE: SheetAppearanceConfig = {
	border: { style: "none", color: "#E4E4E7", size: 1 },
	header: { bold: true, fontSize: 12 },
	data: { fontSize: 12 },
	total: { bold: true, fontSize: 12 },
};

export function createDefaultTableAppearance(): SheetAppearanceConfig {
	return {
		border: { ...DEFAULT_TABLE_APPEARANCE.border },
		header: { ...DEFAULT_TABLE_APPEARANCE.header },
		data: { ...DEFAULT_TABLE_APPEARANCE.data },
		total: { ...DEFAULT_TABLE_APPEARANCE.total },
	};
}

// ─── 容错读取基础 ──────────────────────────────────────────────────────

export function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function asString(value: unknown): string | undefined {
	if (typeof value === "string") return value;
	if (typeof value === "number" && Number.isFinite(value)) return String(value);
	return undefined;
}

function readFiniteNumber(value: unknown, acceptNumericStrings = false): number | undefined {
	if (typeof value === "number" && Number.isFinite(value)) return value;
	if (acceptNumericStrings && typeof value === "string" && value.trim() !== "") {
		const parsed = Number(value);
		if (Number.isFinite(parsed)) return parsed;
	}
	return undefined;
}

export function asNumber(value: unknown): number | undefined {
	return readFiniteNumber(value, true);
}

/** 预览行按变体名取值:非数值回退 null。表格与报告共用。 */
export function readPreviewVariantValue(row: PreviewRow | null | undefined, variant: string): number | null {
	if (!row) return null;
	const value = (row as unknown as Record<string, unknown>)[variant];
	return typeof value === "number" && Number.isFinite(value) ? value : null;
}

/** 未配置时间范围时的兜底查询区间:本月 1 号到今天(本地日期)。 */
export function defaultBiTimeRange(): TimeRange {
	const today = new Date();
	const monthStart = new Date(today.getFullYear(), today.getMonth(), 1);
	return { startTime: formatLocalDate(monthStart), endTime: formatLocalDate(today) };
}

// ─── 外观读取器 ────────────────────────────────────────────────────────

type AppearanceReadOptions = {
	/** 允许数字字符串(fontSize / border.size / width / topN) */
	acceptNumericStrings?: boolean;
	/** 文本外观缺字段时回退到 defaults(表格读取);报告不合并文本默认值 */
	mergeTextDefaults?: boolean;
	/** rankColor 的 bgColor/textColor 保留空字符串 */
	keepEmptyColors?: boolean;
};

/** 报告读取外观: 容忍数字字符串并保留 rankColor 空字符串。 */
export const REPORT_APPEARANCE_READ_OPTIONS: AppearanceReadOptions = {
	acceptNumericStrings: true,
	keepEmptyColors: true,
};

/** 表格读取外观: 文本外观缺字段回退表格默认值。 */
export const SHEET_APPEARANCE_READ_OPTIONS: AppearanceReadOptions = {
	mergeTextDefaults: true,
};

function isBorderStyle(value: unknown): value is BorderStyle {
	return value === "solid" || value === "none" || value === "dashed" || value === "dotted";
}

export function readBiTextAppearance(
	raw: unknown,
	fallback: TextAppearance = {},
	options: AppearanceReadOptions = {},
): TextAppearance {
	if (!isRecord(raw)) return { ...fallback };
	const next: TextAppearance = { ...fallback };
	if (typeof raw.bg === "string") next.bg = raw.bg;
	if (typeof raw.color === "string") next.color = raw.color;
	if (typeof raw.font === "string") next.font = raw.font;
	if (typeof raw.bold === "boolean") next.bold = raw.bold;
	if (typeof raw.italic === "boolean") next.italic = raw.italic;
	if (typeof raw.underline === "boolean") next.underline = raw.underline;
	if (raw.align === "left" || raw.align === "center" || raw.align === "right") next.align = raw.align;
	const fontSize = readFiniteNumber(raw.fontSize, options.acceptNumericStrings === true);
	if (fontSize !== undefined && fontSize > 0) next.fontSize = fontSize;
	return next;
}

function readRankColor(raw: unknown, options: AppearanceReadOptions): ColumnRankColor | undefined {
	if (!isRecord(raw)) return undefined;
	const parsedTopN = readFiniteNumber(raw.topN, options.acceptNumericStrings === true);
	const topN = parsedTopN === undefined ? 3 : Math.max(1, Math.round(parsedTopN));
	const keepEmptyColors = options.keepEmptyColors === true;
	const bgColor = typeof raw.bgColor === "string" && (keepEmptyColors || raw.bgColor !== "") ? raw.bgColor : undefined;
	const textColor =
		typeof raw.textColor === "string" && (keepEmptyColors || raw.textColor !== "") ? raw.textColor : undefined;
	return {
		topN,
		...(bgColor !== undefined ? { bgColor } : {}),
		...(textColor !== undefined ? { textColor } : {}),
	};
}

export function readBiColumnAppearance(raw: unknown, options: AppearanceReadOptions = {}): ColumnAppearance {
	if (!isRecord(raw)) return {};
	const appearance: ColumnAppearance = {};
	const width = readFiniteNumber(raw.width, options.acceptNumericStrings === true);
	if (width !== undefined && width > 0) {
		appearance.width = Math.max(MIN_COLUMN_WIDTH, Math.min(MAX_COLUMN_WIDTH, Math.round(width)));
	}
	if (isRecord(raw.rankColor)) {
		const asc = readRankColor(raw.rankColor.asc, options);
		const desc = readRankColor(raw.rankColor.desc, options);
		if (asc || desc) {
			appearance.rankColor = {
				...(asc ? { asc } : {}),
				...(desc ? { desc } : {}),
			};
		}
	}
	return appearance;
}

export function readBiSheetAppearance(
	raw: unknown,
	defaults: SheetAppearanceConfig,
	options: AppearanceReadOptions = {},
): SheetAppearanceConfig {
	if (!isRecord(raw)) return defaults;
	const borderRaw = isRecord(raw.border) ? raw.border : {};
	const border: BorderAppearance = { ...defaults.border };
	if (isBorderStyle(borderRaw.style)) border.style = borderRaw.style;
	if (typeof borderRaw.color === "string") border.color = borderRaw.color;
	const borderSize = readFiniteNumber(borderRaw.size, options.acceptNumericStrings === true);
	if (borderSize !== undefined && borderSize > 0) border.size = borderSize;
	const mergeTextDefaults = options.mergeTextDefaults === true;
	const dataText = readBiTextAppearance(raw.data, mergeTextDefaults ? defaults.data : {}, options);
	const zebra =
		isRecord(raw.data) && typeof raw.data.zebra === "boolean"
			? raw.data.zebra
			: mergeTextDefaults
				? defaults.data.zebra
				: undefined;
	const data: DataAppearance = zebra !== undefined ? { ...dataText, zebra } : dataText;
	return {
		border,
		header: readBiTextAppearance(raw.header, mergeTextDefaults ? defaults.header : {}, options),
		data,
		total: readBiTextAppearance(raw.total, mergeTextDefaults ? defaults.total : {}, options),
	};
}

// ─── 外观样式转换 ──────────────────────────────────────────────────────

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
