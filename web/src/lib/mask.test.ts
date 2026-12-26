import assert from "node:assert/strict";
import test from "node:test";
import { maskValue } from "./mask.ts";

test("手机号与身份证按保留头尾打码", () => {
	assert.equal(maskValue("13812345678"), "138****5678");
	assert.equal(maskValue("310101199001011234"), "310******1234");
});

test("短值与空值按长度收敛", () => {
	assert.equal(maskValue(""), "");
	assert.equal(maskValue("   "), "");
	assert.equal(maskValue("1"), "*");
	assert.equal(maskValue("12"), "**");
	assert.equal(maskValue("123"), "1*3");
	assert.equal(maskValue("1234"), "1**4");
	assert.equal(maskValue("123456"), "1****6");
	assert.equal(maskValue("1234567"), "123*4567");
});
