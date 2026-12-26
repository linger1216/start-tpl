/**
 * 错误归一化工具:把任意形态的错误(TRPCClientError / Error / 字符串 / unknown)
 * 统一转成 ApiError,便于上层统一 toast / 表单回显。
 *
 * 注:旧项目 envelope 包装已去掉,这里保留 ApiError 结构供 toApiError 使用。
 */

/** 归一后的错误形态(code 为业务错误码,msg 可展示,data 透传 zodError 等) */
class ApiError extends Error {
	code: number;
	data: unknown;
	constructor(code: number, msg: string, data: unknown = null) {
		super(msg);
		this.name = "ApiError";
		this.code = code;
		this.data = data;
	}
}

/**
 * 网络 / 解析 / 无法识别错误的**兜底码**。
 *
 * 故意与 tRPC 的错码表错开(`UNAUTHORIZED=16` / `FORBIDDEN=3` …),前端**不要**把 5000 当成 HTTP 500。
 */
const FALLBACK_CODE = 5000;
const FALLBACK_MSG = "未知错误";

/**
 * 「接口返回 HTML 而不是 JSON」的识别与翻译。
 *
 * 现场:走自定义域名(如 `https://xxx.localhost`,由本地代理/portless 之类转发)时,
 * `/api/trpc/*` 没被转发到应用,代理直接把它的 404/SPA 页面(HTML)返回给 fetch,
 * tRPC 解析 JSON 就抛 `Unexpected token '<', "<!DOCTYPE "... is not valid JSON` ——
 * 用户完全看不懂。这里翻译成「域名 / 代理没放行 POST /api/trpc」+ 具体怎么办。
 */
const HTML_RESPONSE_PATTERN = /unexpected token '<?'|is not valid json|<!doctype html/i;

/** 命中「拿到 HTML」时给出的可操作文案 */
const HTML_RESPONSE_HINT =
	"接口返回的是 HTML 而不是 JSON:当前访问的域名没有被转发到本应用(或代理没放行 POST /api/trpc)。本机开发请直接用 http://localhost:3000 打开;用自定义域名时,需把 /api/trpc 一并代理到 dev 服务。";

/**
 * tRPC 客户端错误的 `code`(取不到返回 null)。
 *
 * 三种取值口径都保留(`data.code` / `shape.data.code` / `httpStatus`)—— 这是实测出来的兼容层,
 * 只认一种会在某个版本上静默失效。调用方(详情页的 403/404 判据、填报的 CONFLICT 判据)都基于它。
 */
export function trpcErrorCode(error: unknown): string | null {
	// REST 客户端的 ApiError 带 HTTP status —— 映射成旧调用点认识的 tRPC 错码,
	// 这样 403/404/CONFLICT 的既有判据在迁移后仍然生效。
	const status = (error as { status?: unknown } | null | undefined)?.status;
	if (typeof status === "number") {
		switch (status) {
			case 400:
				return "BAD_REQUEST";
			case 401:
				return "UNAUTHORIZED";
			case 403:
				return "FORBIDDEN";
			case 404:
				return "NOT_FOUND";
			case 409:
				return "CONFLICT";
			case 412:
				return "PRECONDITION_FAILED";
			case 429:
				return "TOO_MANY_REQUESTS";
		}
	}
	const err = error as { data?: { code?: unknown }; shape?: { data?: { code?: unknown } } } | null | undefined;
	const code = err?.data?.code ?? err?.shape?.data?.code;
	return typeof code === "string" ? code : null;
}

/** 任意错误 → ApiError */
export function toApiError(e: unknown): ApiError {
	if (e instanceof ApiError) return e;

	// REST 客户端的 ApiError(code/status 在顶层,无 data 字段)—— 保留业务码与文案。
	if (e && typeof e === "object" && "code" in e) {
		const direct = e as { code?: unknown; message?: unknown; data?: unknown };
		if (typeof direct.code === "number") {
			const msg = typeof direct.message === "string" && direct.message.trim() ? direct.message : FALLBACK_MSG;
			return new ApiError(direct.code, msg, direct.data ?? null);
		}
	}

	// tRPC client 错误:tRPCClientError.message + tRPCClientError.data
	if (e && typeof e === "object" && "data" in e) {
		const data = (e as { data?: unknown }).data;
		if (data && typeof data === "object") {
			const d = data as { code?: unknown; msg?: unknown; zodError?: unknown };
			if (typeof d.code === "number") {
				const msg = typeof d.msg === "string" && d.msg.trim() ? d.msg : FALLBACK_MSG;
				return new ApiError(d.code, msg, d.zodError ?? null);
			}
		}
	}

	const message = e instanceof Error ? e.message || FALLBACK_MSG : String(e);
	return new ApiError(FALLBACK_CODE, HTML_RESPONSE_PATTERN.test(message) ? HTML_RESPONSE_HINT : message);
}

/**
 * 任意错误 → 「错误吐司」一键收尾。
 *
 * 把 22+ 处 `toastApiError(err)` 的样板合成一处,新增 / 改错误样式
 * 只需动这一处;写接口的 `onError` 也直接使用它。
 */
import { toast } from "sonner";

export function toastApiError(error: unknown): void {
	toast.error(toApiError(error).message);
}

/**
 * 查询失败的统一吐司。
 *
 * 页面各自的错误块只覆盖了部分查询;像统计卡、下拉选项这类后台请求失败时,
 * 页面会安静地显示 0 或空列表。这里用固定 id 合并连续失败,避免一次刷新弹出一串。
 */
export function toastQueryError(error: unknown): void {
	toast.error(toApiError(error).message, { id: "query-error" });
}
