/**
 * 表格报表 Excel 导出 —— 使用项目已有的 xlsx,保留多级表头合并、数据行、合计行、
 * 显示文本(前缀/后缀/百分比)与列宽。
 */
import type { PreviewRow, SheetColumnConfig, SheetTotalConfig } from "#/lib/api/bi";
import {
	buildSheetViewData,
	getSheetColumnWidth,
	renderSheetBodyCellText,
	renderSheetTotalCellText,
} from "./sheet-view";

function sanitizeSheetFileName(name: string): string {
	const cleaned = name.trim().replace(/[\\/:*?"<>|]/g, "_");
	return cleaned || "未命名报表";
}

export async function exportSheetExcel({
	fileName,
	columns,
	rows,
	totals,
	total,
}: {
	fileName: string;
	columns: SheetColumnConfig[];
	rows: Record<string, PreviewRow[]>;
	totals: Record<string, PreviewRow>;
	total: SheetTotalConfig;
}): Promise<void> {
	const view = buildSheetViewData(columns, rows, totals);
	const { headerGrid, viewLeaves, rowKeys, groupColumns, resolver } = view;
	if (viewLeaves.length === 0) throw new Error("当前没有可导出的列");

	const matrix: Array<Array<string | number | null>> = Array.from({ length: headerGrid.totalRows }, () =>
		Array<string | number | null>(viewLeaves.length).fill(null),
	);
	const merges: Array<{ s: { r: number; c: number }; e: { r: number; c: number } }> = [];

	for (const placement of headerGrid.placements) {
		if (placement.row >= headerGrid.totalRows || placement.col >= viewLeaves.length) continue;
		matrix[placement.row][placement.col] = placement.column.label.trim() || "未命名列";
		if (placement.rowSpan > 1 || placement.colSpan > 1) {
			merges.push({
				s: { r: placement.row, c: placement.col },
				e: {
					r: placement.row + placement.rowSpan - 1,
					c: placement.col + placement.colSpan - 1,
				},
			});
		}
	}

	for (const rowKey of rowKeys) {
		matrix.push(viewLeaves.map((column) => renderSheetBodyCellText(column, rowKey, groupColumns, resolver)));
	}

	if (total.enabled && rowKeys.length > 0) {
		matrix.push(viewLeaves.map((column) => renderSheetTotalCellText(column, groupColumns, resolver)));
	}

	const XLSX = await import("xlsx");
	const sheet = XLSX.utils.aoa_to_sheet(matrix);
	if (merges.length > 0) sheet["!merges"] = merges;
	sheet["!cols"] = viewLeaves.map((column) => ({
		wch: Math.max(10, Math.min(60, Math.round(getSheetColumnWidth(column) / 7.5))),
	}));
	const book = XLSX.utils.book_new();
	XLSX.utils.book_append_sheet(book, sheet, "报表");
	XLSX.writeFile(book, `${sanitizeSheetFileName(fileName)}.xlsx`);
}
