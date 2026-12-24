/** 全局搜索历史与最近访问（localStorage，客户端本地偏好）。 */

export type RecentVisit = { path: string; label: string; visitedAt: number };
export type RecentSearch = { query: string; searchedAt: number };

const VISIT_KEY = "admin:recent-visits";
const SEARCH_KEY = "admin:recent-searches";
const LIMIT = 8;

function scopedKey(base: string, scope: string) {
	return `${base}:${scope || "anonymous"}`;
}

function readList<T>(key: string): T[] {
	if (typeof window === "undefined") return [];
	try {
		const raw = window.localStorage.getItem(key);
		if (!raw) return [];
		const parsed = JSON.parse(raw);
		return Array.isArray(parsed) ? (parsed as T[]) : [];
	} catch {
		return [];
	}
}

function writeList<T>(key: string, value: T[]) {
	if (typeof window === "undefined") return;
	try {
		window.localStorage.setItem(key, JSON.stringify(value));
	} catch {
		// 本地存储不可用时静默降级
	}
}

export function readRecentVisits(scope: string): RecentVisit[] {
	return readList<RecentVisit>(scopedKey(VISIT_KEY, scope)).slice(0, LIMIT);
}

export function recordRecentVisit(scope: string, path: string, label: string) {
	if (!scope || !path || !label) return;
	const key = scopedKey(VISIT_KEY, scope);
	const next = [
		{ path, label, visitedAt: Date.now() },
		...readList<RecentVisit>(key).filter((item) => item.path !== path),
	].slice(0, LIMIT);
	writeList(key, next);
}

export function readRecentSearches(scope: string): RecentSearch[] {
	return readList<RecentSearch>(scopedKey(SEARCH_KEY, scope)).slice(0, LIMIT);
}

export function recordRecentSearch(scope: string, query: string) {
	const trimmed = query.trim();
	if (!scope || !trimmed) return;
	const key = scopedKey(SEARCH_KEY, scope);
	const next = [
		{ query: trimmed, searchedAt: Date.now() },
		...readList<RecentSearch>(key).filter((item) => item.query !== trimmed),
	].slice(0, LIMIT);
	writeList(key, next);
}
