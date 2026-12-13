/** REST 客户端:统一包络、错误与 401 广播。 */
import { currentAccessToken } from "#/lib/access-token";

export class ApiError extends Error {
	readonly code: number;
	readonly status: number;
	readonly traceId?: string;

	constructor(code: number, message: string, status: number, traceId?: string) {
		super(message);
		this.name = "ApiError";
		this.code = code;
		this.status = status;
		this.traceId = traceId;
	}
}

type RequestOptions = {
	query?: Record<string, string | number | boolean | undefined | null>;
	body?: unknown;
	signal?: AbortSignal;
};

type Envelope<T> = { code: number; message: string; data: T };

export async function apiRequest<T>(method: string, path: string, options: RequestOptions = {}): Promise<T> {
	const url = new URL(`/api/v1${path}`, window.location.origin);
	for (const [key, value] of Object.entries(options.query ?? {})) {
		if (value !== undefined && value !== null && value !== "") url.searchParams.set(key, String(value));
	}
	const headers: Record<string, string> = {};
	const accessToken = currentAccessToken();
	if (accessToken) headers["X-Access-Token"] = accessToken;
	let body: string | undefined;
	if (options.body !== undefined) {
		headers["Content-Type"] = "application/json";
		body = JSON.stringify(options.body);
	}
	let response: Response;
	try {
		response = await fetch(url, {
			method,
			credentials: "include",
			headers,
			body,
			signal: options.signal,
		});
	} catch (error) {
		// 主动取消不算故障(切换页面 / 关闭弹窗),交给调用方处理。
		if (error instanceof DOMException && error.name === "AbortError") throw error;
		throw new ApiError(0, navigator.onLine ? "网络请求失败,请稍后重试" : "当前处于离线状态,请检查网络连接", 0);
	}
	const payload = (await response.json().catch(() => null)) as Envelope<T> | null;
	if (!response.ok || !payload || payload.code !== 0) {
		if (response.status === 401) {
			window.dispatchEvent(new Event("api:unauthorized"));
		}
		throw new ApiError(
			payload?.code ?? response.status,
			payload?.message ?? `请求失败(${response.status})`,
			response.status,
			response.headers.get("X-Trace-Id") ?? undefined,
		);
	}
	return payload.data;
}
