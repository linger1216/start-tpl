import assert from "node:assert/strict";
import { test } from "node:test";
import type { DataMapping, DataPipeline, DataSource } from "../api/data-system.ts";
import { BACKUP_FORMAT, buildBackup, parseBackup } from "./backup.ts";

const row = { id: "x", status: 1 as const, share: 1 as const };

const sourceA: DataSource = {
	...row,
	id: "src-a",
	name: "在业企业",
	sourceType: "excel",
	config: { excel: { sheet: "Sheet1", headerRow: 1, dataStartRow: 2 }, fields: [{ key: "qi_ye", label: "企业" }] },
};
const sourceUnused: DataSource = { ...sourceA, id: "src-b", name: "闲置数据源" };
const sourceHTTP: DataSource = {
	...row,
	id: "src-http",
	name: "接口数据源",
	sourceType: "http",
	config: {
		fields: [{ key: "name", label: "姓名" }],
		http: { method: "GET", url: "https://example.com/rows" },
	},
};

const pipelineA: DataPipeline = {
	...row,
	id: "pipe-a",
	name: "企业治理",
	sourceId: "src-a",
	steps: [{ op: "trim", in: { value: "qi_ye" }, out: { value: "qi_ye" } }],
	fields: [{ key: "qi_ye", type: "text" }],
};
const pipelineHTTP: DataPipeline = {
	...pipelineA,
	id: "pipe-http",
	name: "接口治理",
	sourceId: "src-http",
};
const pipelineOrphan: DataPipeline = {
	...row,
	id: "pipe-b",
	name: "孤儿治理",
	sourceId: "src-missing",
	steps: [],
	fields: [],
};

const mappingA: DataMapping = {
	...row,
	id: "map-a",
	name: "企业映射",
	pipelineId: "pipe-a",
	targetSubjectType: "company",
	mapping: { matchStrategies: [], fieldMap: {}, onMissing: "create" },
};

test("全链路备份按名称引用,只带被引用的数据源", () => {
	const backup = buildBackup({
		scope: "chain",
		sources: [sourceA, sourceUnused],
		pipelines: [pipelineA, pipelineOrphan],
		mappings: [mappingA],
		exportedAt: "2026-12-07T00:00:00.000Z",
	});
	assert.equal(backup.format, BACKUP_FORMAT);
	assert.equal(backup.scope, "chain");
	assert.deepEqual(
		backup.sources.map((item) => item.name),
		["在业企业"],
	);
	assert.deepEqual(
		backup.pipelines.map((item) => [item.name, item.sourceName]),
		[["企业治理", "在业企业"]],
	);
	assert.deepEqual(
		backup.mappings.map((item) => [item.name, item.pipelineName]),
		[["企业映射", "企业治理"]],
	);
	assert.equal(backup.mappings[0].targetSubjectType, "company");
	assert.equal(backup.mappings[0].mapping.onMissing, "create");
});

test("全链路备份不导出接口源的治理与映射", () => {
	const backup = buildBackup({
		scope: "chain",
		sources: [sourceA, sourceHTTP],
		pipelines: [pipelineA, pipelineHTTP],
		mappings: [mappingA],
	});
	assert.deepEqual(
		backup.pipelines.map((item) => item.name),
		["企业治理"],
	);
});

test("只治理流程范围不带数据源与映射", () => {
	const backup = buildBackup({ scope: "pipeline", sources: [sourceA], pipelines: [pipelineA], mappings: [mappingA] });
	assert.deepEqual(backup.sources, []);
	assert.deepEqual(backup.mappings, []);
	assert.equal(backup.pipelines[0].sourceName, "在业企业");
});

test("解析自己导出的备份能还原引用", () => {
	const backup = buildBackup({ scope: "chain", sources: [sourceA], pipelines: [pipelineA], mappings: [mappingA] });
	const parsed = parseBackup(JSON.stringify(backup));
	assert.deepEqual(parsed, backup);
});

test("解析拒绝非备份 / 版本不符 / 缺治理流程", () => {
	assert.throws(() => parseBackup("{"), /不是有效的 JSON/);
	assert.throws(() => parseBackup(JSON.stringify({ format: "other", version: 1 })), /不是数据治理备份文件/);
	assert.throws(() => parseBackup(JSON.stringify({ format: BACKUP_FORMAT, version: 9, scope: "chain" })), /版本不支持/);
	assert.throws(
		() => parseBackup(JSON.stringify({ format: BACKUP_FORMAT, version: 1, scope: "chain" })),
		/缺少治理流程列表/,
	);
});

test("解析点名缺失的引用名称", () => {
	const broken = {
		format: BACKUP_FORMAT,
		version: 1,
		scope: "pipeline",
		exportedAt: "",
		sources: [],
		pipelines: [{ name: "企业治理", sourceName: "", steps: [], fields: [], share: 1, status: 1 }],
		mappings: [],
	};
	assert.throws(() => parseBackup(JSON.stringify(broken)), /治理流程「企业治理」的数据源名称不能为空/);
});
