/**
 * 演示外链 token:从 `?token=&user=` 安装到 sessionStorage,请求时通过
 * `X-Access-Token` 发给后端。token 本身就是一条长期会话。
 */
const TOKEN_KEY = "stacktpl.access_token";
const USER_KEY = "stacktpl.access_user";

let token: string | null = null;

function readStorage(key: string): string | null {
	try {
		return sessionStorage.getItem(key);
	} catch {
		return null;
	}
}

function writeStorage(key: string, value: string): boolean {
	try {
		sessionStorage.setItem(key, value);
		return true;
	} catch {
		return false;
	}
}

function removeStorage(key: string) {
	try {
		sessionStorage.removeItem(key);
	} catch {
		// 第三方 iframe 可能禁用 storage;忽略。
	}
}

/** 启动时调用:URL 参数优先,其次 sessionStorage。 */
export function installAccessTokenFromUrl() {
	const url = new URL(window.location.href);
	// 只把首页的 ?token= 当作外链 token;避免劫持 /reset-password?token= 等业务参数。
	const fromUrl = url.pathname === "/" ? (url.searchParams.get("token")?.trim() ?? "") : "";
	if (fromUrl) {
		token = fromUrl;
		const userId = url.searchParams.get("user")?.trim() ?? "";
		const stored = writeStorage(TOKEN_KEY, fromUrl);
		if (userId) writeStorage(USER_KEY, userId);
		// 只有写进 storage 才从地址栏拿掉;写失败时保留 URL,刷新还能恢复。
		if (stored) {
			url.searchParams.delete("token");
			url.searchParams.delete("user");
			window.history.replaceState(null, "", url.pathname + url.search + url.hash);
		}
		return;
	}
	token = readStorage(TOKEN_KEY);
}

export function currentAccessToken(): string | null {
	return token || readStorage(TOKEN_KEY);
}

/** 清除 token 与 URL 参数(切回管理员登录 / 退出时)。 */
export function clearAccessToken() {
	token = null;
	removeStorage(TOKEN_KEY);
	removeStorage(USER_KEY);
	const url = new URL(window.location.href);
	if (url.searchParams.has("token") || url.searchParams.has("user")) {
		url.searchParams.delete("token");
		url.searchParams.delete("user");
		window.history.replaceState(null, "", url.pathname + url.search + url.hash);
	}
}
