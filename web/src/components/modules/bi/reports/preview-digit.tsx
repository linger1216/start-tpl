import type { PreviewRow } from "#/lib/api/bi";
import { readPreviewVariantValue as readPreviewVariant, toTextCssStyle, VARIANT_META } from "../shared/model";

import { type DigitData, formatReportDigitValue, reportGroupLabel } from "./model";

function slotAppearance(appearance: DigitData["digit1"]["appearance"], defaults: { fontSize: number; bold: boolean }) {
	return toTextCssStyle({
		...appearance,
		fontSize: appearance.fontSize ?? defaults.fontSize,
		bold: appearance.bold ?? defaults.bold,
	});
}

export function PreviewDigit({
	config,
	rows,
	total,
	metricName,
}: {
	config: DigitData;
	rows: PreviewRow[];
	total: PreviewRow | null;
	metricName: string;
}) {
	const row = total ?? rows[0] ?? null;
	const pickedLabel = total ? "合计" : row ? reportGroupLabel(row.group) : "";
	const sourceLabel = metricName || pickedLabel || "指标";
	const slot1 = config.digit1 ?? { variant: "current", appearance: {} };
	const slot2 = config.digit2 ?? { variant: "ly", appearance: {} };
	const label1 = slot1.label ?? VARIANT_META[slot1.variant]?.label ?? "指标值";
	const label2 = slot2.label ?? VARIANT_META[slot2.variant]?.label ?? "去年同期";
	const value1 = row ? formatReportDigitValue(readPreviewVariant(row, slot1.variant), slot1.variant) : "-";
	const value2 = row ? formatReportDigitValue(readPreviewVariant(row, slot2.variant), slot2.variant) : "-";
	const style1 = slotAppearance(slot1.appearance, { fontSize: 32, bold: true });
	const style2 = slotAppearance(slot2.appearance, { fontSize: 14, bold: false });

	return (
		<div className="flex h-full min-h-0 flex-col items-center justify-center overflow-hidden px-2 py-1.5 text-center">
			<div className="max-w-full truncate text-xs leading-tight text-muted-foreground">{label1}</div>
			<div className="max-w-full truncate font-mono leading-tight tracking-[-0.01em] tabular-nums" style={style1}>
				{slot1.prefix ?? ""}
				{value1}
				{slot1.suffix ?? ""}
			</div>
			<div className="mt-1 flex max-w-full items-center justify-center gap-1.5">
				<span className="truncate text-[11px] text-muted-foreground">{label2}</span>
				<span className="truncate font-mono tabular-nums" style={style2}>
					{slot2.prefix ?? ""}
					{value2}
					{slot2.suffix ?? ""}
				</span>
			</div>
			{config.description ? (
				<div className="mt-1 max-w-full truncate text-[11px] text-muted-foreground">{config.description}</div>
			) : (
				<div className="mt-0.5 max-w-full truncate text-[10px] text-muted-foreground/80">{sourceLabel}</div>
			)}
		</div>
	);
}
