import assert from "node:assert/strict";
import test from "node:test";
import { formatDiffValue, parseDiffRows } from "./diff.ts";

test("字段差异只保留发生变化的 key", () => {
	const rows = parseDiffRows(
		JSON.stringify({ name: "旧", status: 1, unchanged: "同" }),
		JSON.stringify({ name: "新", status: 1, unchanged: "同", extra: true }),
	);
	assert.deepEqual(rows, [
		{ key: "name", before: "旧", after: "新" },
		{ key: "extra", before: undefined, after: true },
	]);
});

test("无效/非对象快照安全降级", () => {
	assert.deepEqual(parseDiffRows("bad", "also-bad"), []);
	assert.deepEqual(parseDiffRows("[1,2]", '{"a":1}'), [{ key: "a", before: undefined, after: 1 }]);
	assert.deepEqual(parseDiffRows(null, null), []);
});

test("差异值格式化", () => {
	assert.equal(formatDiffValue(undefined), "（无）");
	assert.equal(formatDiffValue(""), "（空）");
	assert.equal(formatDiffValue(null), "null");
	assert.equal(formatDiffValue(12), "12");
	assert.equal(formatDiffValue({ a: 1 }), '{"a":1}');
});
