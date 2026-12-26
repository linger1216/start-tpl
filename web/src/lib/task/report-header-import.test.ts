import assert from "node:assert/strict";
import test from "node:test";
import { reportFieldsFromHeaders } from "./report-header-import.ts";

test("表头转字段跳过空值与超长标签并保留数字和布尔值", () => {
	const { fields, skippedLong } = reportFieldsFromHeaders(
		[" 姓名 ", "姓名", " 手机号 ", 123, true, null, undefined, "", "x".repeat(101)],
		["xing_ming"],
		(label) => (label === "姓名" ? "xing_ming" : label === "手机号" ? "2024手机_号" : ""),
	);
	assert.deepEqual(fields, [
		{ id: "xing_ming_2", label: "姓名" },
		{ id: "xing_ming_3", label: "姓名" },
		{ id: "field", label: "手机号" },
		{ id: "field_2", label: "123" },
		{ id: "field_3", label: "true" },
	]);
	assert.equal(skippedLong, 1);
});

test("非法或空标识落到 field 且重复时截断到 64 位", () => {
	const longBase = "a".repeat(70);
	const { fields } = reportFieldsFromHeaders(["甲", "乙", "丙"], [], (label) =>
		label === "甲" ? longBase : label === "乙" ? "2024_abc" : "",
	);
	assert.deepEqual(fields, [
		{ id: "a".repeat(64), label: "甲" },
		{ id: "field", label: "乙" },
		{ id: "field_2", label: "丙" },
	]);
	const duplicated = reportFieldsFromHeaders(["甲"], ["a".repeat(64)], () => longBase);
	assert.equal(duplicated.fields[0].id.length, 64);
	assert.ok(duplicated.fields[0].id.endsWith("_2"));
});
