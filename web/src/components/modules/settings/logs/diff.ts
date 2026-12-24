/** 审计日志 before/after 快照的字段级差异（纯函数，便于单测）。 */

export type DiffRow = { key: string; before: unknown; after: unknown };

export function formatDiffValue(value: unknown) {
	if (value === undefined) return "（无）";
	if (typeof value === "string") return value || "（空）";
	if (value === null) return "null";
	return JSON.stringify(value);
}

function parseSnapshot(raw?: string | null) {
	try {
		const parsed = raw ? (JSON.parse(raw) as unknown) : {};
		return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? (parsed as Record<string, unknown>) : {};
	} catch {
		return {};
	}
}

export function parseDiffRows(beforeRaw?: string | null, afterRaw?: string | null): DiffRow[] {
	const before = parseSnapshot(beforeRaw);
	const after = parseSnapshot(afterRaw);
	return Array.from(new Set([...Object.keys(before), ...Object.keys(after)]))
		.filter((key) => JSON.stringify(before[key]) !== JSON.stringify(after[key]))
		.map((key) => ({ key, before: before[key], after: after[key] }));
}
