/**
 * 数组单元格 —— 表格里一行一项,默认只露前 3 项,剩下交给详情或悬停。
 *
 * 只认严格 JSON 数组:普通文本即使带方括号也按原样显示,避免把地址里的 `[` 误判成数组。
 * 原始数据与治理输出共用这一份渲染,别各写一遍。
 */
function arrayItems(value: string): string[] | null {
	const trimmed = value.trim();
	if (!trimmed.startsWith("[")) return null;
	try {
		const parsed: unknown = JSON.parse(trimmed);
		if (!Array.isArray(parsed)) return null;
		return parsed.map((item) => (typeof item === "string" ? item : JSON.stringify(item)));
	} catch {
		return null;
	}
}

export function ArrayCellValue({ value, limit = 3 }: { value: string; limit?: number }) {
	const items = arrayItems(value);
	if (!items) {
		return (
			<span className="block min-w-0 truncate" title={value}>
				{value}
			</span>
		);
	}
	const shown = items.slice(0, limit);
	return (
		<span className="flex min-w-0 flex-col gap-0.5" title={value}>
			{shown.length === 0 ? <span className="text-muted-foreground">空数组</span> : null}
			{shown.map((item) => (
				<span key={item} className="block truncate" title={item}>
					{item}
				</span>
			))}
			{items.length > limit ? (
				<span className="text-xs text-muted-foreground">还有 {items.length - limit} 项</span>
			) : null}
		</span>
	);
}
