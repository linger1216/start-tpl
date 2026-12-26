import assert from "node:assert/strict";
import test from "node:test";
import { clearAccessToken, currentAccessToken, installAccessTokenFromUrl } from "./access-token.ts";

type StorageMock = {
	getItem(key: string): string | null;
	setItem(key: string, value: string): void;
	removeItem(key: string): void;
};

function installBrowser(href: string, store = new Map<string, string>(), failWrite = false) {
	const location = { href };
	const replaced: string[] = [];
	const sessionStorage: StorageMock = {
		getItem(key) {
			return store.has(key) ? (store.get(key) as string) : null;
		},
		setItem(key, value) {
			if (failWrite) throw new Error("quota exceeded");
			store.set(key, value);
		},
		removeItem(key) {
			store.delete(key);
		},
	};
	const window = {
		location,
		history: {
			replaceState(_state: unknown, _title: string, url: string) {
				replaced.push(url);
				location.href = new URL(url, location.href).href;
			},
		},
	};
	const globals = globalThis as unknown as { window: typeof window; sessionStorage: StorageMock };
	globals.window = window;
	globals.sessionStorage = sessionStorage;
	return { store, location, replaced };
}

function resetToken() {
	installBrowser("http://localhost:3000/");
	clearAccessToken();
}

test("仅首页 URL 的 token 与 user 写入会话并清理地址栏", () => {
	resetToken();
	const { store, location, replaced } = installBrowser("http://localhost:3000/?token=abc&user=u1&keep=1");
	installAccessTokenFromUrl();
	assert.equal(currentAccessToken(), "abc");
	assert.deepEqual([...store.values()].sort(), ["abc", "u1"]);
	assert.equal(location.href, "http://localhost:3000/?keep=1");
	assert.equal(replaced.length, 1);
});

test("非首页路径不消费 token 参数", () => {
	resetToken();
	const href = "http://localhost:3000/reset-password?token=reset&user=u";
	const { store, location, replaced } = installBrowser(href);
	installAccessTokenFromUrl();
	assert.equal(currentAccessToken(), null);
	assert.equal(store.size, 0);
	assert.equal(location.href, href);
	assert.equal(replaced.length, 0);
});

test("无 URL token 时从会话恢复，清除同时移除地址参数", () => {
	resetToken();
	const store = new Map<string, string>();
	const first = installBrowser("http://localhost:3000/?token=abc&user=u1", store);
	installAccessTokenFromUrl();
	const tokenKey = [...store.entries()].find(([, value]) => value === "abc")?.[0];
	assert.ok(tokenKey);
	store.set(tokenKey, "restored");

	const second = installBrowser("http://localhost:3000/settings?token=x&user=u1&keep=1", store);
	installAccessTokenFromUrl();
	assert.equal(currentAccessToken(), "restored");
	assert.equal(second.location.href, "http://localhost:3000/settings?token=x&user=u1&keep=1");

	clearAccessToken();
	assert.equal(currentAccessToken(), null);
	assert.equal(store.size, 0);
	assert.equal(second.location.href, "http://localhost:3000/settings?keep=1");
	assert.equal(first.replaced.length, 1);
});

test("会话写入失败时保留地址栏参数并仍启用内存 token", () => {
	resetToken();
	const href = "http://localhost:3000/?token=abc&user=u1";
	const { store, location, replaced } = installBrowser(href, new Map(), true);
	installAccessTokenFromUrl();
	assert.equal(currentAccessToken(), "abc");
	assert.equal(store.size, 0);
	assert.equal(location.href, href);
	assert.equal(replaced.length, 0);
});
