import assert from "node:assert/strict";
import test from "node:test";
import { asParaType, formatParaJson, isParaType, PARA_TYPE, PARA_VALUE_MAX, validateParaValue } from "./para-spec.ts";

test("参数类型识别与未知值回落文本", () => {
	for (const type of [1, 2, 3, 4, 5]) {
		assert.equal(isParaType(type), true);
	}
	assert.equal(asParaType(PARA_TYPE.JSON), PARA_TYPE.JSON);
	assert.equal(asParaType("4"), PARA_TYPE.STRING);
	assert.equal(asParaType(99), PARA_TYPE.STRING);
});

test("按类型校验参数值", () => {
	assert.equal(validateParaValue(PARA_TYPE.INT, " 12 "), null);
	assert.equal(validateParaValue(PARA_TYPE.INT, "-1"), "不能为负数");
	assert.equal(validateParaValue(PARA_TYPE.INT, "1.5"), "这个参数要填整数");
	assert.equal(validateParaValue(PARA_TYPE.BOOL, "true"), null);
	assert.equal(validateParaValue(PARA_TYPE.BOOL, "TRUE"), "这个参数只能填 true / false");
	assert.equal(validateParaValue(PARA_TYPE.JSON, '{"a":1}'), null);
	assert.equal(validateParaValue(PARA_TYPE.JSON, "{a}"), "不是合法的 JSON");
	assert.equal(validateParaValue(PARA_TYPE.ENUM, ""), "请选择枚举值");
	assert.equal(validateParaValue(PARA_TYPE.ENUM, "x"), null);
	assert.equal(validateParaValue(PARA_TYPE.STRING, "anything"), null);
	assert.equal(
		validateParaValue(PARA_TYPE.STRING, "a".repeat(PARA_VALUE_MAX + 1)),
		`参数值太长(最多 ${PARA_VALUE_MAX} 字符)`,
	);
});

test("格式化 JSON 只调整结构空白并保留原文精度", () => {
	assert.equal(formatParaJson('{"a":1,"b":[1,2]}'), '{\n  "a": 1,\n  "b": [\n    1,\n    2\n  ]\n}');
	assert.equal(formatParaJson('{"a":{},"b":[]}'), '{\n  "a": {},\n  "b": []\n}');
	assert.equal(formatParaJson(' ["a,b:c", "x\\"y"] '), '[\n  "a,b:c",\n  "x\\"y"\n]');
	assert.equal(formatParaJson('{"big":12345678901234567890}'), '{\n  "big": 12345678901234567890\n}');
	assert.throws(() => formatParaJson("{bad"));
});
