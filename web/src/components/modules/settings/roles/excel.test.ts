import assert from "node:assert/strict";
import test from "node:test";
import { ROLE_EXCEL_COLUMNS, roleExcelRows } from "./excel.ts";

test("角色导出行把状态翻成中文并兜底备注", () => {
	const rows = [
		{ id: "r1", name: "管理员", sort: 10, status: 1, remark: "内置", memberCount: 1, createdAt: null, updatedAt: null },
		{ id: "r2", name: "访客", sort: 5, status: 0, remark: null, memberCount: 0, createdAt: null, updatedAt: null },
		{ id: "r3", name: "异常状态", sort: 2, status: 2, remark: "x", memberCount: 0, createdAt: null, updatedAt: null },
	];
	assert.deepEqual(roleExcelRows(rows), [
		{ name: "管理员", sort: "10", status: "启用", remark: "内置" },
		{ name: "访客", sort: "5", status: "停用", remark: "" },
		{ name: "异常状态", sort: "2", status: "停用", remark: "x" },
	]);
});

test("角色导出列契约覆盖名称、排序、状态与备注", () => {
	assert.deepEqual(
		ROLE_EXCEL_COLUMNS.map((column) => column.key),
		["name", "sort", "status", "remark"],
	);
	assert.deepEqual(
		ROLE_EXCEL_COLUMNS.map((column) => column.label),
		["角色名", "排序", "状态", "备注"],
	);
	assert.equal(ROLE_EXCEL_COLUMNS[0].required, true);
});
