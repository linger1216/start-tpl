/**
 * 数组单元格 —— 表格里一行一项,默认只露前 3 项,剩下交给详情或悬停。
 *
 * 只认严格 JSON 数组:普通文本即使带方括号也按原样显示,避免把地址里的 `[` 误判成数组。
 * 原始数据与治理输出共用这一份解析与展示,别各写一遍。
 */

/** 解析原始文本里的严格 JSON 数组;不是数组或解析失败返回 null。 */
export function parseArrayCell(value: string): unknown[] | null {
	const trimmed = value.trim();
	if (!trimmed.startsWith("[")) return null;
	try {
		const parsed: unknown = JSON.parse(trimmed);
		return Array.isArray(parsed) ? parsed : null;
	} catch {
		return null;
	}
}

/** 单个数组元素的显示文本:字符串原样显示,其余按紧凑 JSON 展示。 */
export function arrayItemText(item: unknown): string {
	return typeof item === "string" ? item : (JSON.stringify(item) ?? String(item));
}

export function ArrayCellValue({ value, limit = 1 }: { value: string; limit?: number }) {
	const parsed = parseArrayCell(value);
	if (!parsed) {
		return (
			<span className="block min-w-0 truncate" title={value}>
				{value}
			</span>
		);
	}
	const counts = new Map<string, number>();
	const shown = parsed.slice(0, limit).map((item) => {
		const text = arrayItemText(item);
		const occurrence = counts.get(text) ?? 0;
		counts.set(text, occurrence + 1);
		return { key: `${text}#${occurrence}`, text };
	});
	const hidden = parsed.length - limit;
	return (
		<span className="flex min-w-0 items-center gap-1.5" title={value}>
			<span className="flex min-w-0 flex-1 flex-col gap-0.5">
				{shown.length === 0 ? <span className="text-muted-foreground">空数组</span> : null}
				{shown.map((item) => (
					<span key={item.key} className="block truncate" title={item.text}>
						{item.text}
					</span>
				))}
			</span>
			{hidden > 0 ? (
				<span
					className="shrink-0 rounded-full bg-secondary px-1.5 py-0.5 text-xs leading-none font-medium text-muted-foreground tabular-nums"
					title={`还有 ${hidden} 项`}
				>
					+{hidden}
				</span>
			) : null}
		</span>
	);
}
