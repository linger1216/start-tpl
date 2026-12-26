import assert from "node:assert/strict";
import test from "node:test";
import {
	buildTree,
	bySortThenLabel,
	bySortThenName,
	collectAncestorIds,
	collectDescendantIds,
	groupByParent,
} from "./tree.ts";

type Row = { id: string; parentId: string | null; sort: number; name: string };

test("buildTree 按父级分组、排序并记录深度与 byId", () => {
	const rows: Row[] = [
		{ id: "b", parentId: null, sort: 2, name: "乙" },
		{ id: "a", parentId: null, sort: 1, name: "甲" },
		{ id: "a2", parentId: "a", sort: 1, name: "甲二" },
		{ id: "a1", parentId: "a", sort: 0, name: "甲一" },
	];
	const { tree, byId } = buildTree(rows, { compare: bySortThenName });
	assert.deepEqual(
		tree.map((node) => node.id),
		["a", "b"],
	);
	assert.deepEqual(
		tree[0].children.map((node) => [node.id, node.depth]),
		[
			["a1", 1],
			["a2", 1],
		],
	);
	assert.equal(byId.get("a2")?.depth, 1);
	assert.equal(byId.get("b")?.depth, 0);
});

test("父节点缺失的孤儿提升为一级且根节点不重复", () => {
	const rows: Row[] = [
		{ id: "root", parentId: "", sort: 1, name: "根" },
		{ id: "child", parentId: "root", sort: 2, name: "子" },
		{ id: "orphan", parentId: "missing", sort: 3, name: "孤儿" },
	];
	const { tree } = buildTree(rows, { rootKey: "", compare: bySortThenName });
	assert.deepEqual(
		tree.map((node) => node.id),
		["root", "orphan"],
	);
	assert.deepEqual(
		tree[0].children.map((node) => node.id),
		["child"],
	);
	const grouped = groupByParent(rows, { rootKey: "", compare: bySortThenName, promoteOrphans: false });
	assert.deepEqual(
		grouped.roots.map((row) => row.id),
		["root"],
	);
});

test("同级排序按 sort 再按名称或标签", () => {
	const byName = [
		{ sort: 2, name: "b" },
		{ sort: 1, name: "b" },
		{ sort: 1, name: "a" },
	].sort(bySortThenName);
	assert.deepEqual(byName, [
		{ sort: 1, name: "a" },
		{ sort: 1, name: "b" },
		{ sort: 2, name: "b" },
	]);
	const byLabel = [
		{ sort: 2, label: "乙" },
		{ sort: 1, label: "乙" },
		{ sort: 1, label: "甲" },
	].sort(bySortThenLabel);
	assert.deepEqual(byLabel, [
		{ sort: 1, label: "甲" },
		{ sort: 1, label: "乙" },
		{ sort: 2, label: "乙" },
	]);
});

test("收集后代包含自身并做环保护", () => {
	const rows = [
		{ id: "a", parentId: null },
		{ id: "b", parentId: "a" },
		{ id: "c", parentId: "b" },
		{ id: "x", parentId: "y" },
		{ id: "y", parentId: "x" },
	];
	assert.deepEqual(collectDescendantIds(rows, ["a"]), ["a", "b", "c"]);
	assert.deepEqual(collectDescendantIds(rows, ["x"]), ["x", "y"]);
});

test("收集祖先不含自身并做环保护", () => {
	const rows = [
		{ id: "a", parentId: null },
		{ id: "b", parentId: "a" },
		{ id: "c", parentId: "b" },
		{ id: "x", parentId: "y" },
		{ id: "y", parentId: "x" },
	];
	assert.deepEqual(collectAncestorIds(rows, ["c"]), ["b", "a"]);
	assert.deepEqual(collectAncestorIds(rows, ["x"]), ["y"]);
	assert.deepEqual(collectAncestorIds(rows, ["a"]), []);
});
