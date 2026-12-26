import assert from "node:assert/strict";
import test from "node:test";
import { bagOf, isRecord, stableJson } from "./json.ts";

test("稳定序列化按键排序且保留数组顺序", () => {
	assert.equal(stableJson({ b: 1, a: { d: 2, c: 3 } }), '{"a":{"c":3,"d":2},"b":1}');
	assert.equal(stableJson([{ b: 1, a: 2 }, 3]), '[{"a":2,"b":1},3]');
	assert.equal(stableJson(null), "null");
	assert.equal(stableJson(undefined), "null");
	assert.equal(stableJson({ a: undefined }), '{"a":null}');
	assert.equal(stableJson("文本"), '"文本"');
	assert.equal(stableJson(1), "1");
});

test("对象判定与袋子读取不抛错", () => {
	assert.equal(isRecord({}), true);
	assert.equal(isRecord({ a: 1 }), true);
	for (const bad of [null, undefined, [], "x", 1, true]) {
		assert.equal(isRecord(bad), false, String(bad));
	}
	const record = { a: 1 };
	assert.equal(bagOf(record), record);
	assert.deepEqual(bagOf(null), {});
	assert.deepEqual(bagOf([1]), {});
	assert.deepEqual(bagOf("text"), {});
});
