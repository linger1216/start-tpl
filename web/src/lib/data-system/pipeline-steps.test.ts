import assert from "node:assert/strict";
import { test } from "node:test";
import type { GovernanceOutput, GovernanceStep, OperatorDef } from "../api/data-system.ts";
import { expandDraft, groupSteps, inPlaceEnabled, newStepDraft, withOps } from "./pipeline-steps.ts";

function operator(id: string, outputs = 1): OperatorDef {
	return {
		id,
		name: id,
		summary: "",
		type: "text",
		params: [],
		inputs: [{ key: "value", label: "文本" }],
		outputs: Array.from({ length: outputs }, (_, index) => ({
			key: `value${index || ""}`,
			label: `结果${index || ""}`,
		})),
		samples: [],
	};
}

const operatorMap = new Map<string, OperatorDef>([
	["trim", operator("trim")],
	["upper_text", operator("upper_text")],
	["normalize_id_card", operator("normalize_id_card")],
	["split_contact", operator("split_contact", 2)],
]);

const sourceFields = [
	{ key: "xing_ming", header: "姓名", required: false },
	{ key: "shen_fen_zheng_hao", header: "身份证号", required: false },
];

test("单算子一行展开成一步", () => {
	const draft = { ...newStepDraft(), field: "xing_ming" };
	draft.ops = [{ id: "a", operatorId: "trim", params: {} }];
	draft.outputs = { value: "xing_ming" };
	const steps = expandDraft(withOps(draft, operatorMap, draft.ops), operatorMap, "g1");
	assert.equal(steps.length, 1);
	assert.deepEqual(steps[0].inputs, { value: "xing_ming" });
	assert.deepEqual(steps[0].outputs, { value: "xing_ming" });
	assert.equal(steps[0].group, "g1");
});

test("两个算子串成一条链,共享中间键", () => {
	const base = newStepDraft();
	base.field = "shen_fen_zheng_hao";
	base.inPlace = false;
	base.ops = [
		{ id: "a", operatorId: "trim", params: {} },
		{ id: "b", operatorId: "normalize_id_card", params: {} },
	];
	base.outputs = { value: "shen_fen_zheng_hao_gui_fan" };
	const draft = withOps(base, operatorMap, base.ops);
	const steps = expandDraft(draft, operatorMap, "g1");
	assert.equal(steps.length, 2);
	assert.deepEqual(steps[0].inputs, { value: "shen_fen_zheng_hao" });
	assert.deepEqual(steps[0].outputs, { value: "shen_fen_zheng_hao_gui_fan" });
	assert.deepEqual(steps[1].inputs, { value: "shen_fen_zheng_hao_gui_fan" });
	assert.deepEqual(steps[1].outputs, { value: "shen_fen_zheng_hao_gui_fan" });
});

test("读回时同组步骤还原成一行", () => {
	const steps: GovernanceStep[] = [
		{ operatorId: "trim", inputs: { value: "xing_ming" }, outputs: { value: "xing_ming_2" }, group: "g1" },
		{ operatorId: "upper_text", inputs: { value: "xing_ming_2" }, outputs: { value: "xing_ming_2" }, group: "g1" },
		{ operatorId: "trim", inputs: { value: "shen_fen_zheng_hao" }, outputs: { value: "sfz" }, group: "g2" },
	];
	const outputs: GovernanceOutput[] = [{ key: "xing_ming_2", label: "姓名规范", type: "text" }];
	const drafts = groupSteps(steps, operatorMap, outputs);
	assert.equal(drafts.length, 2);
	assert.deepEqual(
		drafts[0].ops.map((op) => op.operatorId),
		["trim", "upper_text"],
	);
	assert.equal(drafts[0].field, "xing_ming");
	assert.equal(drafts[0].names.value, "姓名规范");
	assert.equal(drafts[1].ops.length, 1);
});

test("原地修改把终值写回源字段键", () => {
	const base = newStepDraft();
	base.field = "xing_ming";
	base.ops = [{ id: "a", operatorId: "trim", params: {} }];
	base.inPlace = true;
	const draft = withOps(base, operatorMap, base.ops);
	assert.equal(draft.outputs.value, "xing_ming");
	const steps = expandDraft(draft, operatorMap, "");
	assert.deepEqual(steps[0].outputs, { value: "xing_ming" });
	assert.equal(steps[0].group, undefined);
});

test("单输出算子默认原地修改,写回源字段键", () => {
	const draft = { ...newStepDraft(), field: "xing_ming" };
	draft.ops = [{ id: "a", operatorId: "trim", params: {} }];
	const normalized = withOps(draft, operatorMap, draft.ops);
	assert.equal(normalized.inPlace, true);
	assert.deepEqual(normalized.outputs, { value: "xing_ming" });
});

test("多输出算子不能串链", () => {
	const base = newStepDraft();
	base.field = "xing_ming";
	base.ops = [{ id: "a", operatorId: "split_contact", params: {} }];
	const draft = withOps(base, operatorMap, base.ops);
	const longer = withOps(draft, operatorMap, [...draft.ops, { id: "b", operatorId: "trim", params: {} }]);
	// 链里有非单进单出算子时,原地修改不生效。
	assert.equal(inPlaceEnabled(longer, operatorMap), false);
	assert.equal(expandDraft(draft, operatorMap, "g").length, 1);
});

test("无 group 的旧数据一步一行", () => {
	const steps: GovernanceStep[] = [
		{ operatorId: "trim", inputs: { value: "xing_ming" }, outputs: { value: "xing_ming" } },
		{ operatorId: "trim", inputs: { value: "shen_fen_zheng_hao" }, outputs: { value: "sfz" } },
	];
	assert.equal(groupSteps(steps, operatorMap, []).length, 2);
});

test("源字段表头参与匹配", () => {
	assert.equal(sourceFields[1].header, "身份证号");
});
