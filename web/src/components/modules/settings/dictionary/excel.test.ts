import assert from "node:assert/strict";
import test from "node:test";
import { DICT_EXCEL_COLUMNS, dictExcelRows } from "./excel.ts";

test("字典行摊平：每个字典项一行，无字典项的字典占一行", () => {
	const rows = [
		{
			id: "d1",
			code: "gender",
			name: "性别",
			remark: null,
			status: 1,
			createTime: null,
			updateTime: null,
			items: [
				{ label: "男", value: "1" },
				{ label: "女", value: "0" },
			],
		},
		{
			id: "d2",
			code: "empty",
			name: "空字典",
			remark: "备注",
			status: 1,
			createTime: null,
			updateTime: null,
			items: [],
		},
	];
	assert.deepEqual(dictExcelRows(rows), [
		{ code: "gender", name: "性别", remark: "", label: "男", value: "1" },
		{ code: "gender", name: "性别", remark: "", label: "女", value: "0" },
		{ code: "empty", name: "空字典", remark: "备注", label: "", value: "" },
	]);
});

test("字典导出列契约覆盖编码、名称、项与备注", () => {
	assert.deepEqual(
		DICT_EXCEL_COLUMNS.map((column) => column.key),
		["code", "name", "label", "value", "remark"],
	);
	assert.deepEqual(
		DICT_EXCEL_COLUMNS.map((column) => column.label),
		["字典编码", "字典名称", "字典项名称", "字典项取值", "备注"],
	);
	assert.equal(DICT_EXCEL_COLUMNS[0].required, true);
});
