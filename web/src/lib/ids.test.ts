import assert from "node:assert/strict";
import test from "node:test";
import { newId } from "./ids.ts";

test("内部主键为 21 位 URL 安全随机串且不重复", () => {
	const first = newId();
	const second = newId();
	assert.equal(first.length, 21);
	assert.match(first, /^[A-Za-z0-9_-]+$/);
	assert.notEqual(first, second);
	for (let index = 0; index < 20; index++) {
		assert.equal(newId().length, 21);
	}
});
