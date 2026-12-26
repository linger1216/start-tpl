import assert from "node:assert/strict";
import test from "node:test";
import { RANDOM_PALETTE, stableIndex, TAG_HUE_TOKENS } from "./tag-color.ts";

test("同值稳定落在同一色板下标且不越界", () => {
	for (const key of ["", "张三", "tag-a", "user:123"]) {
		const index = stableIndex(key, RANDOM_PALETTE.length);
		assert.equal(index, stableIndex(key, RANDOM_PALETTE.length));
		assert.ok(index >= 0 && index < RANDOM_PALETTE.length);
	}
	assert.equal(stableIndex("", 8), 0);
	assert.equal(stableIndex("任意", 1), 0);
});

test("色板与 CSS 变量表一一对应且不重复", () => {
	assert.equal(RANDOM_PALETTE.length, TAG_HUE_TOKENS.length);
	assert.equal(new Set(RANDOM_PALETTE).size, RANDOM_PALETTE.length);
	assert.equal(new Set(TAG_HUE_TOKENS).size, TAG_HUE_TOKENS.length);
});
