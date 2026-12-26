import assert from "node:assert/strict";
import test from "node:test";
import { joinMultiValue, splitMultiValue } from "./multi-value.ts";

test("数组与分隔符文本拆成去空列表", () => {
	assert.deepEqual(splitMultiValue([" a ", "", "b"]), ["a", "b"]);
	assert.deepEqual(splitMultiValue("张三、李四,王五;赵六，钱七|孙八"), [
		"张三",
		"李四",
		"王五",
		"赵六",
		"钱七",
		"孙八",
	]);
	assert.deepEqual(splitMultiValue(null), []);
	assert.deepEqual(splitMultiValue(undefined), []);
	assert.deepEqual(splitMultiValue(" , ; "), []);
	assert.deepEqual(splitMultiValue(0), ["0"]);
});

test("多值展示按顿号或自定义分隔符连接", () => {
	assert.equal(joinMultiValue(["A", "", "B"]), "A、B");
	assert.equal(joinMultiValue("A,B; C", " / "), "A / B / C");
	assert.equal(joinMultiValue(null), "");
});
