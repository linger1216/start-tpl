import assert from "node:assert/strict";
import test from "node:test";
import { NOTICE_PATH_MAX, safeNoticePath } from "./notice-path.ts";

test("安全站内路径按白名单放行并规范化首尾空白", () => {
	assert.equal(safeNoticePath("/settings/users"), "/settings/users");
	assert.equal(safeNoticePath(" /data/raw/SRC-1_x.y "), "/data/raw/SRC-1_x.y");
	assert.equal(safeNoticePath("/a[0]"), "/a[0]");
	assert.equal(safeNoticePath("/"), "/");
});

test("拒绝协议相对、外链、脚本协议、查询串与超长路径", () => {
	for (const bad of [
		"//evil.example/path",
		"http://evil.example",
		"javascript:alert(1)",
		"data:text/html,x",
		"settings/users",
		"",
		"   ",
		"/a b",
		"/a?b=1",
		"/a#hash",
		`/${"a".repeat(NOTICE_PATH_MAX)}`,
	]) {
		assert.equal(safeNoticePath(bad), null, bad);
	}
	assert.equal(safeNoticePath(`/${"a".repeat(NOTICE_PATH_MAX - 1)}`), `/${"a".repeat(NOTICE_PATH_MAX - 1)}`);
});

test("非字符串输入一律拒绝", () => {
	for (const bad of [null, undefined, 123, true, {}, ["/a"]]) {
		assert.equal(safeNoticePath(bad), null, String(bad));
	}
});
