import type { PreviewRow } from "#/lib/api/bi";
import { type ColumnKey, formatReportCellValue, type TemplateExpr } from "./model";

function cellText(value: unknown): string {
	if (value === null || value === undefined) return "-";
	if (typeof value === "number") return value.toLocaleString("zh-CN");
	return String(value);
}

/** 取一行某列的展示文本 (分组原样; 数值/百分比按变体格式化, 缺值 "-") */
function cellOf(row: PreviewRow, key: ColumnKey): string {
	if (key === "group") return cellText((row as unknown as Record<string, unknown>).group);
	const value = (row as unknown as Record<string, unknown>)[key];
	return formatReportCellValue(typeof value === "number" ? value : null, key);
}

function matchOp(cellValue: unknown, op: string, target: string | number): boolean {
	const cellString = String(cellValue ?? "");
	const targetString = String(target);
	const cellNumber = Number(cellValue);
	const targetNumber = Number(target);
	switch (op) {
		case "!=":
			return cellString !== targetString;
		case ">":
			return cellNumber > targetNumber;
		case "<":
			return cellNumber < targetNumber;
		case ">=":
			return cellNumber >= targetNumber;
		case "<=":
			return cellNumber <= targetNumber;
		default:
			return cellString === targetString;
	}
}

/**
 * 求值文本变量段: 选行 (pickX=total 取合计行; rows 过滤->排序->截取 topN),
 * 每行按 pickY 列项顺序拼 prefix+值+suffix, 行间用 separator; 外包段级 prefix/suffix。
 * autoSign 覆盖段级 prefix 生成升降词; autoColor 基于 pickY[0] 首个数值 sign 染色。
 */
export function evalExpr(
	expr: TemplateExpr,
	rows: PreviewRow[],
	total: PreviewRow | null,
): { prefix: string; value: string; sign: number } {
	const pickX = expr.pickX ?? "rows";
	const pickY = expr.pickY && expr.pickY.length > 0 ? expr.pickY : [{ key: "current" as ColumnKey }];
	const topN = expr.topN && expr.topN > 0 ? Math.round(expr.topN) : 1;
	const prefix = expr.prefix ?? "";
	const suffix = expr.suffix ?? "";
	const separator = expr.separator ?? "";

	let selectedRows: PreviewRow[];
	if (pickX === "total") {
		selectedRows = total ? [total] : [];
	} else {
		let nextRows = rows;
		if (expr.filter && expr.filter.length > 0) {
			nextRows = nextRows.filter((row) =>
				expr.filter?.every((item) =>
					matchOp((row as unknown as Record<string, unknown>)[item.key], item.op ?? "=", item.value),
				),
			);
		}
		if (expr.sort) {
			const { by, dir } = expr.sort;
			nextRows = [...nextRows].sort((a, b) => {
				const av = (a as unknown as Record<string, unknown>)[by];
				const bv = (b as unknown as Record<string, unknown>)[by];
				if (typeof av === "string" || typeof bv === "string") {
					return dir === "desc"
						? String(bv ?? "").localeCompare(String(av ?? ""), "zh-CN")
						: String(av ?? "").localeCompare(String(bv ?? ""), "zh-CN");
				}
				const an = Number(av) || 0;
				const bn = Number(bv) || 0;
				return dir === "desc" ? bn - an : an - bn;
			});
		}
		selectedRows = nextRows.slice(0, topN);
	}

	const firstKey = pickY[0]?.key;
	const firstNum = firstKey
		? selectedRows
				.map((row) => (row as unknown as Record<string, unknown>)[firstKey])
				.find((value): value is number => typeof value === "number")
		: undefined;
	const sign = firstNum === undefined ? 0 : Math.sign(firstNum);
	const effectivePrefix = expr.autoSign ? (sign > 0 ? "上升" : sign < 0 ? "下降" : "持平") : prefix;

	const text =
		selectedRows.length === 0
			? "-"
			: selectedRows
					.map((row) =>
						pickY.map((item) => `${item.prefix ?? ""}${cellOf(row, item.key)}${item.suffix ?? ""}`).join(""),
					)
					.join(separator);

	return { prefix: effectivePrefix, value: text + suffix, sign };
}

/** 文本变量段摘要 (配置面板胶囊显示) */
export function summarizeTemplateExpr(expr: TemplateExpr, metricNameOf: (id: string) => string): string {
	const firstKey = expr.pickY?.[0]?.key;
	const columnLabel = firstKey === "group" ? "分组" : firstKey ? columnKeyLabel(firstKey) : "值";
	const parts = [metricNameOf(expr.metricId), columnLabel];
	if ((expr.pickY?.length ?? 0) > 1) parts.push(`${expr.pickY.length}列`);
	if (expr.topN && expr.topN > 1) parts.push(`top${expr.topN}`);
	if (expr.autoSign) parts.push("升降");
	return parts.join("·");
}

function columnKeyLabel(key: ColumnKey): string {
	switch (key) {
		case "group":
			return "分组";
		case "current":
			return "指标值";
		case "ly":
			return "去年同期";
		case "lp":
			return "上个周期";
		case "yoy":
			return "同比";
		case "mom":
			return "环比";
		case "share":
			return "占比";
	}
}
