import assert from "node:assert/strict";
import test from "node:test";
import { toast } from "sonner";
import { toApiError, toastApiError, toastQueryError, trpcErrorCode } from "./error.ts";

test("错误码按 status、data.code、shape.data.code 依次识别", () => {
	assert.equal(trpcErrorCode({ status: 400 }), "BAD_REQUEST");
	assert.equal(trpcErrorCode({ status: 401 }), "UNAUTHORIZED");
	assert.equal(trpcErrorCode({ status: 403 }), "FORBIDDEN");
	assert.equal(trpcErrorCode({ status: 404 }), "NOT_FOUND");
	assert.equal(trpcErrorCode({ status: 409 }), "CONFLICT");
	assert.equal(trpcErrorCode({ status: 412 }), "PRECONDITION_FAILED");
	assert.equal(trpcErrorCode({ status: 429 }), "TOO_MANY_REQUESTS");
	assert.equal(trpcErrorCode({ status: 500 }), null);
	assert.equal(trpcErrorCode({ data: { code: "CONFLICT" } }), "CONFLICT");
	assert.equal(trpcErrorCode({ shape: { data: { code: "FORBIDDEN" } } }), "FORBIDDEN");
	assert.equal(trpcErrorCode(null), null);
	assert.equal(trpcErrorCode(undefined), null);
	assert.equal(trpcErrorCode("x"), null);
});

test("业务错误对象归一成带 code/msg/zodError 的 ApiError", () => {
	const error = toApiError({ data: { code: 40001, msg: "参数错误", zodError: { field: "name" } } });
	assert.equal(error.name, "ApiError");
	assert.equal(error.code, 40001);
	assert.equal(error.message, "参数错误");
	assert.deepEqual(error.data, { field: "name" });
	assert.equal(toApiError(error).code, 40001);
	const noMessage = toApiError({ data: { code: 7 } });
	assert.equal(noMessage.message, "未知错误");
	assert.equal(noMessage.data, null);
});

test("REST 业务错误对象保留顶层 code 与 message", () => {
	const restError = toApiError({ code: 123, status: 409, message: "冲突" });
	assert.equal(restError.code, 123);
	assert.equal(restError.message, "冲突");
	const blankMessage = toApiError({ data: { code: 7, msg: "   " } });
	assert.equal(blankMessage.message, "未知错误");
	const restBlank = toApiError({ code: 456, status: 400, message: "" });
	assert.equal(restBlank.code, 456);
	assert.equal(restBlank.message, "未知错误");
});

test("未知错误与 HTML 响应给出兜底文案", () => {
	const generic = toApiError(new Error("boom"));
	assert.equal(generic.code, 5000);
	assert.equal(generic.message, "boom");
	assert.equal(toApiError("plain").message, "plain");
	const html = toApiError(new Error("Unexpected token '<', \"<!DOCTYPE\"... is not valid JSON"));
	assert.equal(html.code, 5000);
	assert.match(html.message, /接口返回的是 HTML 而不是 JSON/);
});

test("toast 收尾统一走 ApiError 文案", () => {
	const mutableToast = toast as unknown as { error: (...args: unknown[]) => unknown };
	const original = mutableToast.error;
	const calls: unknown[][] = [];
	mutableToast.error = (...args: unknown[]) => {
		calls.push(args);
	};
	try {
		toastApiError({ data: { code: 1, msg: "保存失败" } });
		toastQueryError({ data: { code: 2, msg: "列表加载失败" } });
	} finally {
		mutableToast.error = original;
	}
	assert.deepEqual(calls, [["保存失败"], ["列表加载失败", { id: "query-error" }]]);
});
