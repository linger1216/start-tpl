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
	/** FormData 走 multipart；其余按 JSON 序列化。 */
	body?: unknown;
	signal?: AbortSignal;
	/** 单次请求超时(毫秒),不传用默认 10s；大文件解析可放宽。 */
	timeoutMs?: number;
	/** 上传进度(0-100);传入时改用 XHR,因为 fetch 拿不到上传进度。 */
	onUploadProgress?: (percent: number) => void;
};

type Envelope<T> = { code: number; message: string; data: T };

/** 后端没起时请求可能挂在代理上;超过这个时间就按网络失败处理,别让页面一直 loading。 */
const REQUEST_TIMEOUT_MS = 10_000;

export async function apiRequest<T>(method: string, path: string, options: RequestOptions = {}): Promise<T> {
	const url = new URL(`/api/v1${path}`, window.location.origin);
	for (const [key, value] of Object.entries(options.query ?? {})) {
		if (value !== undefined && value !== null && value !== "") url.searchParams.set(key, String(value));
	}
	const headers: Record<string, string> = {};
	const accessToken = currentAccessToken();
	if (accessToken) headers["X-Access-Token"] = accessToken;
	let body: string | FormData | undefined;
	if (options.body !== undefined) {
		if (typeof FormData !== "undefined" && options.body instanceof FormData) {
			body = options.body;
		} else {
			headers["Content-Type"] = "application/json";
			body = JSON.stringify(options.body);
		}
	}
	if (options.onUploadProgress) {
		return sendWithProgress<T>(url, method, headers, body, options);
	}
	let response: Response;
	const timeout = AbortSignal.timeout(options.timeoutMs ?? REQUEST_TIMEOUT_MS);
	const signal = options.signal ? AbortSignal.any([options.signal, timeout]) : timeout;
	try {
		response = await fetch(url, {
			method,
			credentials: "include",
			headers,
			body,
			signal,
		});
	} catch (error) {
		// 主动取消不算故障(切换页面 / 关闭弹窗),交给调用方处理。
		if (error instanceof DOMException && error.name === "AbortError") throw error;
		if (error instanceof DOMException && error.name === "TimeoutError") {
			throw new ApiError(0, "请求超时,请确认后端服务已启动", 0);
		}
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

/** XHR 版本:只为上传进度存在,响应包络与错误口径和 fetch 版保持一致。 */
function sendWithProgress<T>(
	url: URL,
	method: string,
	headers: Record<string, string>,
	body: string | FormData | undefined,
	options: RequestOptions,
): Promise<T> {
	return new Promise((resolve, reject) => {
		const request = new XMLHttpRequest();
		request.open(method, url.toString());
		request.withCredentials = true;
		request.timeout = options.timeoutMs ?? REQUEST_TIMEOUT_MS;
		for (const [key, value] of Object.entries(headers)) request.setRequestHeader(key, value);
		request.upload.onprogress = (event) => {
			if (event.lengthComputable && event.total > 0) {
				options.onUploadProgress?.(Math.round((event.loaded / event.total) * 100));
			}
		};
		request.onerror = () => {
			reject(new ApiError(0, navigator.onLine ? "网络请求失败,请稍后重试" : "当前处于离线状态,请检查网络连接", 0));
		};
		request.onabort = () => reject(new DOMException("Aborted", "AbortError"));
		request.ontimeout = () => reject(new ApiError(0, "请求超时,请确认后端服务已启动", 0));
		request.onload = () => {
			const payload = (() => {
				try {
					return JSON.parse(request.responseText) as Envelope<T>;
				} catch {
					return null;
				}
			})();
			if (request.status < 200 || request.status >= 300 || !payload || payload.code !== 0) {
				if (request.status === 401) window.dispatchEvent(new Event("api:unauthorized"));
				reject(
					new ApiError(
						payload?.code ?? request.status,
						payload?.message ?? `请求失败(${request.status})`,
						request.status,
						request.getResponseHeader("X-Trace-Id") ?? undefined,
					),
				);
				return;
			}
			resolve(payload.data);
		};
		if (options.signal) {
			if (options.signal.aborted) request.abort();
			else options.signal.addEventListener("abort", () => request.abort(), { once: true });
		}
		options.onUploadProgress?.(0);
		request.send(body);
	});
}
