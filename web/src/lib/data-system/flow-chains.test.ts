import assert from "node:assert/strict";
import { test } from "node:test";
import type { DataMapping, DataPipeline, DataSource, DataSubject } from "../api/data-system.ts";
import { breakHint, buildFlowChains } from "./flow-chains.ts";

function source(id: string, name: string): DataSource {
	return {
		id,
		name,
		sourceType: "excel",
		config: { excel: { sheet: "Sheet1", headerRow: 1, dataStartRow: 2 }, fields: [] },
		share: 1,
		status: 1,
	};
}

function pipeline(id: string, name: string, sourceId: string): DataPipeline {
	return { id, name, sourceId, steps: [], output: { fields: [] }, share: 1, status: 1 };
}

function mapping(id: string, name: string, pipelineId: string, targetSubjectType: string): DataMapping {
	return { id, name, pipelineId, targetSubjectType, mapping: { matchStrategies: [], fieldMap: {} }, status: 1 };
}

function subject(id: string, type: string): DataSubject {
	return { id, subjectName: id, subjectType: type, attrs: {}, status: 1 };
}

test("齐链路:源 → 治理 → 映射 → 档案", () => {
	const { chains, stats } = buildFlowChains({
		sources: [source("s1", "月报表")],
		pipelines: [pipeline("p1", "月报治理", "s1")],
		mappings: [mapping("m1", "月报映射", "p1", "person")],
		subjects: [subject("x1", "person"), subject("x2", "person")],
		rawCounts: { s1: 1204 },
	});
	assert.equal(chains.length, 1);
	assert.equal(chains[0].breakAt, undefined);
	assert.equal(chains[0].rawCount, 1204);
	assert.equal(chains[0].subjectCount, 2);
	assert.equal(chains[0].subjectId, undefined);
	assert.deepEqual(stats, {
		sources: 1,
		raw: 1204,
		pipelines: 1,
		mappings: 1,
		subjects: 2,
		complete: 1,
		broken: 0,
	});
});

test("源没有治理:断在 pipeline", () => {
	const { chains } = buildFlowChains({
		sources: [source("s1", "房屋台账")],
		pipelines: [],
		mappings: [],
		subjects: [],
		rawCounts: { s1: 0 },
	});
	assert.equal(chains.length, 1);
	assert.equal(chains[0].breakAt, "pipeline");
	assert.equal(chains[0].pipeline, undefined);
	assert.match(breakHint(chains[0]), /还没有数据治理/);
});

test("治理没有映射:断在 mapping", () => {
	const { chains, stats } = buildFlowChains({
		sources: [source("s1", "房屋台账")],
		pipelines: [pipeline("p1", "房屋治理", "s1")],
		mappings: [],
		subjects: [],
		rawCounts: { s1: 12 },
	});
	assert.equal(chains[0].breakAt, "mapping");
	assert.equal(stats.broken, 1);
	assert.match(breakHint(chains[0]), /还没有数据映射/);
});

test("映射目标类型下没有档案:断在 subject", () => {
	const { chains } = buildFlowChains({
		sources: [source("s1", "月报表")],
		pipelines: [pipeline("p1", "月报治理", "s1")],
		mappings: [mapping("m1", "月报映射", "p1", "house")],
		subjects: [subject("x1", "person")],
		rawCounts: { s1: 5 },
	});
	assert.equal(chains[0].breakAt, "subject");
	assert.equal(chains[0].subjectCount, 0);
	assert.match(breakHint(chains[0]), /house/);
});

test("一条治理挂多个映射:每个映射各一行", () => {
	const { chains } = buildFlowChains({
		sources: [source("s1", "月报表")],
		pipelines: [pipeline("p1", "月报治理", "s1")],
		mappings: [mapping("m1", "人", "p1", "person"), mapping("m2", "房", "p1", "house")],
		subjects: [subject("x1", "person")],
		rawCounts: { s1: 3 },
	});
	assert.equal(chains[0].subjectId, "x1");
	assert.equal(chains.length, 2);
	// 完整的排在前,断在档案的排在后。
	assert.equal(chains[0].breakAt, undefined);
	assert.equal(chains[1].breakAt, "subject");
});

test("完整链路排在断点前面", () => {
	const { chains } = buildFlowChains({
		sources: [source("s1", "无治理"), source("s2", "有链路")],
		pipelines: [pipeline("p1", "治理", "s2")],
		mappings: [mapping("m1", "映射", "p1", "person")],
		subjects: [subject("x1", "person")],
		rawCounts: {},
	});
	assert.deepEqual(
		chains.map((chain) => chain.source.name),
		["有链路", "无治理"],
	);
});

test("按主体类型过滤:链路与统计都跟着筛选", () => {
	const { chains, stats, subjectTypes } = buildFlowChains({
		sources: [source("s1", "月报表"), source("s2", "房屋台账")],
		pipelines: [pipeline("p1", "月报治理", "s1"), pipeline("p2", "房屋治理", "s2")],
		mappings: [mapping("m1", "月报映射", "p1", "person"), mapping("m2", "房屋映射", "p2", "house")],
		subjects: [subject("x1", "person"), subject("x2", "person"), subject("h1", "house")],
		rawCounts: { s1: 100, s2: 8 },
		filter: { subjectType: "person" },
	});
	assert.equal(chains.length, 1);
	assert.equal(chains[0].mapping?.id, "m1");
	assert.deepEqual(stats, {
		sources: 1,
		raw: 100,
		pipelines: 1,
		mappings: 1,
		subjects: 2,
		complete: 1,
		broken: 0,
	});
	// 类型清单不受筛选影响,否则选中的类型会把自己选没。
	assert.deepEqual(subjectTypes, [
		{ type: "house", subjects: 1, chains: 1 },
		{ type: "person", subjects: 2, chains: 1 },
	]);
});

test("同一源喂两条映射时,原始数据只算一次", () => {
	const { stats } = buildFlowChains({
		sources: [source("s1", "月报表")],
		pipelines: [pipeline("p1", "月报治理", "s1")],
		mappings: [mapping("m1", "映射甲", "p1", "person"), mapping("m2", "映射乙", "p1", "person")],
		subjects: [subject("x1", "person")],
		rawCounts: { s1: 100 },
		filter: { subjectType: "person" },
	});
	// 两条链路都是同一个源,行数不能翻倍。
	assert.equal(stats.raw, 100);
});

test("过滤到没有链路的类型:空清单但类型清单仍在", () => {
	const { chains, stats, subjectTypes } = buildFlowChains({
		sources: [source("s1", "月报表")],
		pipelines: [pipeline("p1", "月报治理", "s1")],
		mappings: [mapping("m1", "月报映射", "p1", "person")],
		subjects: [subject("x1", "person"), subject("h1", "house")],
		rawCounts: { s1: 100 },
		filter: { subjectType: "house" },
	});
	assert.equal(chains.length, 0);
	assert.equal(stats.subjects, 1);
	assert.equal(stats.complete, 0);
	assert.equal(subjectTypes.length, 2);
});
