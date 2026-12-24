import assert from "node:assert/strict";
import { test } from "node:test";
import type { DataMapping, DataPipeline, DataSource } from "../api/data-system.ts";
import { BACKUP_FORMAT, backupFileName, buildBackup, parseBackup, planRestore, restoreKindLabels } from "./backup.ts";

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

test("备份文件名带范围与导出时刻", () => {
	const date = new Date(2026, 0, 2, 3, 4);
	assert.equal(backupFileName("chain", date), "数据治理备份-全链路-20260102-0304.json");
	assert.equal(backupFileName("pipeline", date), "数据治理备份-治理流程-20260102-0304.json");
});

test("恢复预演区分新建、覆盖与引用缺失", () => {
	const backup = buildBackup({
		scope: "chain",
		sources: [sourceA],
		pipelines: [pipelineA, { ...pipelineA, id: "pipe-x", name: "缺源流程", sourceId: "src-a" }],
		mappings: [mappingA, { ...mappingA, id: "map-x", name: "缺流程映射", pipelineId: "pipe-a" }],
	});
	const plan = planRestore(backup, {
		sources: [{ name: "在业企业" }],
		pipelines: [],
		mappings: [{ name: "企业映射" }],
	});
	const actions = plan.map((item) => [item.kind, item.name, item.action]);
	assert.deepEqual(actions, [
		["source", "在业企业", "update"],
		["pipeline", "企业治理", "create"],
		["pipeline", "缺源流程", "create"],
		["mapping", "企业映射", "update"],
		["mapping", "缺流程映射", "create"],
	]);
	const blocked = planRestore(
		{
			format: BACKUP_FORMAT,
			version: 1,
			exportedAt: "",
			scope: "pipeline",
			sources: [],
			pipelines: [{ name: "无源流程", sourceName: "不存在", steps: [], fields: [], share: 1, status: 1 }],
			mappings: [
				{
					name: "无流程映射",
					pipelineName: "不存在",
					targetSubjectType: "company",
					mapping: { matchStrategies: [], fieldMap: {} },
					status: 1,
				},
			],
		},
		{ sources: [], pipelines: [], mappings: [] },
	);
	assert.equal(blocked[0].action, "blocked");
	assert.match(blocked[0].reason ?? "", /找不到数据源/);
	assert.equal(blocked[1].action, "blocked");
	assert.match(blocked[1].reason ?? "", /找不到治理流程/);
	assert.deepEqual(Object.keys(restoreKindLabels), ["source", "pipeline", "mapping"]);
});

test("解析兼容旧格式并校验必填字段", () => {
	const legacy = {
		format: BACKUP_FORMAT,
		version: 1,
		scope: "chain",
		sources: [
			{
				name: "旧数据源",
				config: { sheet: "Sheet1", headerRow: 3, dataStartRow: 4, fields: [{ key: "a", label: "A" }] },
				share: 1,
				status: 0,
			},
		],
		pipelines: [],
		mappings: [
			{
				name: "旧映射",
				pipelineName: "p",
				targetSubjectType: "company",
				mapping: { mode: "link", onMissing: "skip", matchStrategies: [], fieldMap: {} },
				status: 1,
			},
		],
	};
	const parsed = parseBackup(JSON.stringify(legacy));
	assert.equal(parsed.exportedAt, "");
	assert.equal(parsed.sources[0].config.excel.headerRow, 3);
	assert.equal(parsed.mappings[0].mapping.mode, "link");

	const base = { format: BACKUP_FORMAT, version: 1, scope: "chain", sources: [], pipelines: [], mappings: [] };
	assert.throws(() => parseBackup("[]"), /不是对象/);
	assert.throws(() => parseBackup(JSON.stringify({ ...base, scope: "bad" })), /缺少导出范围/);
	assert.throws(() => parseBackup(JSON.stringify({ ...base, sources: undefined })), /缺少数据源或数据映射列表/);
	assert.throws(() => parseBackup(JSON.stringify({ ...base, sources: [null] })), /数据源格式不正确/);
	assert.throws(() => parseBackup(JSON.stringify({ ...base, sources: [{ name: " ", config: {} }] })), /名称不能为空/);
	assert.throws(
		() => parseBackup(JSON.stringify({ ...base, pipelines: [{ name: "" }] })),
		/第 1 个治理流程的名称不能为空/,
	);
	assert.throws(
		() => parseBackup(JSON.stringify({ ...base, pipelines: [{ name: "p", sourceName: "" }] })),
		/数据源名称不能为空/,
	);
	assert.throws(
		() => parseBackup(JSON.stringify({ ...base, mappings: [{ name: "" }] })),
		/第 1 个数据映射的名称不能为空/,
	);
	assert.throws(
		() => parseBackup(JSON.stringify({ ...base, mappings: [{ name: "m", mapping: {} }] })),
		/治理流程名称不能为空/,
	);
	assert.throws(
		() =>
			parseBackup(
				JSON.stringify({ ...base, mappings: [{ name: "m", mapping: {}, pipelineName: "p", targetSubjectType: "" }] }),
			),
		/主体类型不能为空/,
	);
	assert.throws(
		() =>
			parseBackup(
				JSON.stringify({
					...base,
					mappings: [{ name: "m", pipelineName: "p", targetSubjectType: "x", mapping: null }],
				}),
			),
		/字段配置格式不正确/,
	);
	// 可选字段非法时回退为空数组/对象。
	const fallback = parseBackup(
		JSON.stringify({
			...base,
			pipelines: [{ name: "p", sourceName: "s", steps: 1, fields: 1 }],
			mappings: [
				{ name: "m", pipelineName: "p", targetSubjectType: "x", mapping: { matchStrategies: 1, fieldMap: null } },
			],
		}),
	);
	assert.deepEqual(fallback.pipelines[0].steps, []);
	assert.deepEqual(fallback.mappings[0].mapping.fieldMap, {});
});
