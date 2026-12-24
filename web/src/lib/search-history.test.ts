import assert from "node:assert/strict";
import test from "node:test";
import { readRecentSearches, readRecentVisits, recordRecentSearch, recordRecentVisit } from "./search-history.ts";

function installStorage(initial: Record<string, string> = {}) {
	const data = new Map(Object.entries(initial));
	const storage = {
		getItem(key: string) {
			return data.has(key) ? (data.get(key) as string) : null;
		},
		setItem(key: string, value: string) {
			data.set(key, value);
		},
	};
	(globalThis as unknown as { window: { localStorage: typeof storage } }).window = { localStorage: storage };
	return { data, storage };
}

test("最近访问按用户隔离、去重并保留最多 8 条", () => {
	const { storage } = installStorage();
	(globalThis as unknown as { window: { localStorage: typeof storage } }).window = { localStorage: storage };
	for (let i = 0; i < 10; i++) recordRecentVisit("user-a", `/p/${i}`, `页面 ${i}`);
	recordRecentVisit("user-a", "/p/5", "页面 5");
	assert.equal(readRecentVisits("user-a").length, 8);
	assert.equal(readRecentVisits("user-a")[0].path, "/p/5");
	assert.equal(readRecentVisits("user-b").length, 0);
	recordRecentVisit("", "/p/x", "无效");
	assert.equal(readRecentVisits("user-a")[0].path, "/p/5");
});

test("最近搜索按用户隔离、去重并保留最多 8 条", () => {
	const { storage } = installStorage();
	(globalThis as unknown as { window: { localStorage: typeof storage } }).window = { localStorage: storage };
	for (let i = 0; i < 10; i++) recordRecentSearch("u1", `关键字${i}`);
	recordRecentSearch("u1", "  关键字5  ");
	assert.equal(readRecentSearches("u1").length, 8);
	assert.equal(readRecentSearches("u1")[0].query, "关键字5");
	assert.equal(readRecentSearches("u2").length, 0);
	recordRecentSearch("u1", " ");
	assert.equal(readRecentSearches("u1")[0].query, "关键字5");
});

test("损坏的本地存储安全降级为空列表", () => {
	const { storage } = installStorage({ "admin:recent-visits:u1": "{bad json" });
	(globalThis as unknown as { window: { localStorage: typeof storage } }).window = { localStorage: storage };
	assert.deepEqual(readRecentVisits("u1"), []);
});

test("无 window 环境不抛错", () => {
	Reflect.deleteProperty(globalThis, "window");
	assert.deepEqual(readRecentVisits("u1"), []);
	recordRecentVisit("u1", "/p", "页面");
	recordRecentSearch("u1", "词");
});

test("本地存储写入失败时静默降级", () => {
	const storage = {
		getItem: () => null,
		setItem: () => {
			throw new Error("quota exceeded");
		},
	};
	(globalThis as unknown as { window: { localStorage: typeof storage } }).window = { localStorage: storage };
	assert.doesNotThrow(() => recordRecentVisit("u1", "/p", "页面"));
	assert.doesNotThrow(() => recordRecentSearch("u1", "词"));
});
