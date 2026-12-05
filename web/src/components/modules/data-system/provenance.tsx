import type { FieldSource } from "#/lib/api/data-system";

export function FieldProvenance({ source }: { source: FieldSource }) {
	if (source.kind === "manual") return <span>手工录入</span>;
	const position = [source.fileName, source.sheet, source.row ? `第 ${source.row} 行` : null]
		.filter(Boolean)
		.join(" · ");
	return (
		<div className="min-w-0 space-y-0.5 wrap-break-word">
			<div>{source.sourceName || "Excel 导入"}</div>
			{position ? <div className="text-xs text-muted-foreground">{position}</div> : null}
			{source.inputHeaders?.length || source.outputField ? (
				<div className="text-xs text-muted-foreground">
					{source.inputHeaders?.join("、")}
					{source.inputHeaders?.length && source.outputField ? " → " : null}
					{source.outputField}
				</div>
			) : null}
		</div>
	);
}
