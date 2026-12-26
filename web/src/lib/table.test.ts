import assert from "node:assert/strict";
import test from "node:test";
import { matchKeyword } from "./table.ts";

test("关键词匹配大小写不敏感、忽略首尾空白与空字段", () => {
	assert.equal(matchKeyword(["Hello", null, 12], "  h "), true);
	assert.equal(matchKeyword(["姓名", "13800000000"], "138"), true);
	assert.equal(matchKeyword(["a"], "z"), false);
	assert.equal(matchKeyword([null, undefined], ""), true);
	assert.equal(matchKeyword([null], "  "), true);
	assert.equal(matchKeyword([true], "true"), true);
});
