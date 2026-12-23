import { ArrowDown, ArrowUp, ArrowUpDown } from "lucide-react";
import { useMemo, useState } from "react";

import type { PreviewRow, TimeRange } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import {
	createDefaultTableAppearance,
	REPORT_APPEARANCE_READ_OPTIONS,
	readBiColumnAppearance,
	readBiSheetAppearance,
	type SheetAppearanceConfig,
	toBorderCssStyle,
	toTextCssStyle,
} from "../shared/model";
import { MetricDetailDialog } from "../sheets/metric-detail-dialog";
import {
	createDefaultFields,
	DEFAULT_FIELDS,
	formatReportCellValue,
	isFieldDrillable,
	type PreviewFieldConfig,
	rankForField,
	resolveRankColorOverride,
} from "./model";

function zebraBackground(base: string | undefined): string {
	if (base && base !== "transparent") return `color-mix(in srgb, ${base} 94%, var(--foreground))`;
	return "color-mix(in srgb, var(--card) 96%, var(--foreground))";
}

function fieldLabelOf(field: PreviewFieldConfig): string {
	if (field.label?.trim()) return field.label;
	return DEFAULT_FIELDS.find((item) => item.field === field.field)?.label || field.field;
}

function sortRowsByField(rows: PreviewRow[], sortField: string, sortDir: "asc" | "desc"): PreviewRow[] {
	return [...rows].sort((a, b) => {
		const va = (a as unknown as Record<string, unknown>)[sortField];
		const vb = (b as unknown as Record<string, unknown>)[sortField];
		if (va === null || va === undefined) return vb === null || vb === undefined ? 0 : 1;
		if (vb === null || vb === undefined) return -1;
		if (typeof va === "number" && typeof vb === "number") {
			return sortDir === "desc" ? vb - va : va - vb;
		}
		const sa = String(va);
		const sb = String(vb);
		return sortDir === "desc" ? sb.localeCompare(sa, "zh-CN") : sa.localeCompare(sb, "zh-CN");
	});
}

/** 报告内嵌的指标表格: 字段顺序/别名/显隐/排序/TopN 配色/表级外观/合计行/下钻。 */
export function ReportSheetTable({
	rows,
	total,
	fields,
	appearance,
	metricId,
	timeRange,
	editable = false,
	onToggleSort,
}: {
	rows: PreviewRow[];
	total?: PreviewRow | null;
	fields: PreviewFieldConfig[] | undefined;
	appearance: SheetAppearanceConfig | undefined;
	metricId?: string;
	timeRange?: TimeRange;
	editable?: boolean;
	onToggleSort?: (field: string) => void;
}) {
	const [drill, setDrill] = useState<{ field: string; group: string } | null>(null);
	const resolvedFields = Array.isArray(fields) && fields.length > 0 ? fields : createDefaultFields();
	const visibleFields = useMemo(() => resolvedFields.filter((field) => field.visible !== false), [resolvedFields]);
	const resolvedAppearance = useMemo(
		() => readBiSheetAppearance(appearance, createDefaultTableAppearance(), REPORT_APPEARANCE_READ_OPTIONS),
		[appearance],
	);

	const sortField = useMemo(
		() => visibleFields.find((field) => field.sort === "asc" || field.sort === "desc"),
		[visibleFields],
	);

	const sortedRows = useMemo(() => {
		if (!sortField?.sort || sortField.sort === "none") return rows;
		return sortRowsByField(rows, sortField.field, sortField.sort);
	}, [rows, sortField]);

	const rankByField = useMemo(() => {
		const map = new Map<string, { desc?: number[]; asc?: number[] }>();
		for (const field of visibleFields) {
			const rankColor = readBiColumnAppearance(field.appearance, REPORT_APPEARANCE_READ_OPTIONS).rankColor;
			if (!rankColor) continue;
			const entry: { desc?: number[]; asc?: number[] } = {};
			if (rankColor.desc) entry.desc = rankForField(sortedRows, field.field, "desc");
			if (rankColor.asc) entry.asc = rankForField(sortedRows, field.field, "asc");
			if (entry.desc || entry.asc) map.set(field.field, entry);
		}
		return map;
	}, [sortedRows, visibleFields]);

	if (visibleFields.length === 0) {
		return (
			<div className="grid h-full place-items-center px-3 text-center text-xs text-muted-foreground">
				所有列均已隐藏，请在右侧开启至少一列
			</div>
		);
	}

	const borderStyle = toBorderCssStyle(resolvedAppearance.border);
	const headerStyle = toTextCssStyle(resolvedAppearance.header);
	const dataStyle = toTextCssStyle(resolvedAppearance.data);
	const totalStyle = toTextCssStyle(resolvedAppearance.total);
	const dataBaseBg =
		resolvedAppearance.data.bg && resolvedAppearance.data.bg !== "transparent" ? resolvedAppearance.data.bg : undefined;

	function openDrill(field: string, group: string) {
		if (!metricId) return;
		setDrill({ field, group });
	}

	function renderCell(field: PreviewFieldConfig, row: PreviewRow, rowIndex: number, isTotal: boolean) {
		const value = (row as unknown as Record<string, unknown>)[field.field];
		const text =
			field.field === "group"
				? isTotal
					? "合计"
					: String(value ?? "")
							.split("\u0000")
							.join(" / ") || "（空分组）"
				: formatReportCellValue(typeof value === "number" ? value : null, field.field);
		const rankColor = readBiColumnAppearance(field.appearance, REPORT_APPEARANCE_READ_OPTIONS).rankColor;
		const rankEntry = rankByField.get(field.field);
		let override: { bg?: string; color?: string } = {};
		if (!isTotal && rankColor && rankEntry) {
			const descHit =
				rankColor.desc && rankEntry.desc && rowIndex >= 0
					? resolveRankColorOverride(rankColor.desc, rankEntry.desc[rowIndex])
					: undefined;
			const ascHit =
				rankColor.asc && rankEntry.asc && rowIndex >= 0
					? resolveRankColorOverride(rankColor.asc, rankEntry.asc[rowIndex])
					: undefined;
			const picked = descHit?.bg || descHit?.color ? descHit : ascHit?.bg || ascHit?.color ? ascHit : undefined;
			if (picked) override = picked;
		}
		const baseStyle = isTotal ? totalStyle : dataStyle;
		const style = {
			...baseStyle,
			...borderStyle,
			...(override.bg
				? { backgroundColor: override.bg }
				: !isTotal && resolvedAppearance.data.zebra && rowIndex % 2 === 1
					? { backgroundColor: zebraBackground(dataBaseBg) }
					: {}),
			...(override.color ? { color: override.color } : {}),
		};
		const drillable = isFieldDrillable(field) && Boolean(metricId);
		const content = drillable ? (
			<button
				type="button"
				className="max-w-full truncate text-left underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
				title={`查看 ${text} 分组明细`}
				onClick={() => openDrill(field.field, isTotal ? "" : String(row.group ?? ""))}
			>
				{text}
			</button>
		) : (
			<span className="block break-words">{text}</span>
		);
		return (
			<td
				key={field.field}
				className={cn(
					"px-2 py-1.5 align-middle text-xs",
					field.field !== "group" && "tabular-nums",
					isTotal ? "font-medium" : undefined,
				)}
				style={style}
			>
				{content}
			</td>
		);
	}

	return (
		<>
			<div className="min-h-0 overflow-auto">
				<table className="w-full border-collapse" style={{ tableLayout: "fixed", width: "100%" }}>
					<colgroup>
						{visibleFields.map((field) => {
							const width = readBiColumnAppearance(field.appearance, REPORT_APPEARANCE_READ_OPTIONS).width;
							return <col key={field.field} style={width ? { width: `${width}px` } : undefined} />;
						})}
					</colgroup>
					<thead>
						<tr>
							{visibleFields.map((field) => {
								const active = sortField?.field === field.field ? sortField.sort : "none";
								const ariaSort = active === "asc" ? "ascending" : active === "desc" ? "descending" : "none";
								const Icon = active === "asc" ? ArrowUp : active === "desc" ? ArrowDown : ArrowUpDown;
								return (
									<th
										key={field.field}
										scope="col"
										aria-sort={editable ? ariaSort : undefined}
										className={cn(
											"px-2 py-1.5 text-xs font-medium",
											editable ? "cursor-pointer select-none" : undefined,
										)}
										style={{ ...headerStyle, ...borderStyle, textAlign: resolvedAppearance.header.align ?? "left" }}
									>
										{editable && onToggleSort ? (
											<button
												type="button"
												className="inline-flex max-w-full items-center gap-1 text-left underline-offset-2 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
												title="点击切换排序: 无 → 升序 → 降序"
												onClick={() => onToggleSort(field.field)}
											>
												<span className="truncate">{fieldLabelOf(field)}</span>
												<Icon className="size-3 shrink-0" aria-hidden="true" />
											</button>
										) : (
											<span className="block truncate">{fieldLabelOf(field)}</span>
										)}
									</th>
								);
							})}
						</tr>
					</thead>
					<tbody>
						{sortedRows.length === 0 ? (
							<tr>
								<td colSpan={visibleFields.length} className="px-3 py-8 text-center text-xs text-muted-foreground">
									所选时间范围内没有查询到数据
								</td>
							</tr>
						) : (
							sortedRows.map((row, rowIndex) => (
								<tr key={row.group || `row-${rowIndex}`}>
									{visibleFields.map((field) => renderCell(field, row, rowIndex, false))}
								</tr>
							))
						)}
					</tbody>
					{total ? (
						<tfoot>
							<tr>{visibleFields.map((field) => renderCell(field, total, -1, true))}</tr>
						</tfoot>
					) : null}
				</table>
			</div>
			{drill && metricId ? (
				<MetricDetailDialog
					open
					onOpenChange={(open) => {
						if (!open) setDrill(null);
					}}
					metricId={metricId}
					groupValue={drill.group}
					variant={drill.field === "ly" || drill.field === "lp" ? drill.field : "current"}
					timeRange={timeRange}
				/>
			) : null}
		</>
	);
}
