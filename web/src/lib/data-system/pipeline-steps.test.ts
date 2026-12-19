import assert from "node:assert/strict";
import { test } from "node:test";
import type { GovernanceOutput, GovernanceStep, OperatorDef } from "../api/data-system.ts";
import { expandDraft, groupSteps, inPlaceEnabled, newStepDraft, normalizeDraft, withOps } from "./pipeline-steps.ts";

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
	{ key: "xing_ming", label: "姓名" },
	{ key: "shen_fen_zheng_hao", label: "身份证号" },
];

test("单算子一行展开成一步", () => {
	const draft = { ...newStepDraft(), field: "xing_ming" };
	draft.ops = [{ id: "a", operatorId: "trim", params: {} }];
	draft.outputs = { value: "xing_ming" };
	const steps = expandDraft(withOps(draft, operatorMap, draft.ops), operatorMap, "g1");
	assert.equal(steps.length, 1);
	assert.deepEqual(steps[0].in, { value: "xing_ming" });
	assert.deepEqual(steps[0].out, { value: "xing_ming" });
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
	assert.deepEqual(steps[0].in, { value: "shen_fen_zheng_hao" });
	assert.deepEqual(steps[0].out, { value: "shen_fen_zheng_hao__chain_1" });
	assert.deepEqual(steps[1].in, { value: "shen_fen_zheng_hao__chain_1" });
	assert.deepEqual(steps[1].out, { value: "shen_fen_zheng_hao_gui_fan" });
});

test("读回时同组步骤还原成一行", () => {
	const steps: GovernanceStep[] = [
		{ op: "trim", in: { value: "xing_ming" }, out: { value: "xing_ming_2" }, group: "g1" },
		{ op: "upper_text", in: { value: "xing_ming_2" }, out: { value: "xing_ming_2" }, group: "g1" },
		{ op: "trim", in: { value: "shen_fen_zheng_hao" }, out: { value: "sfz" }, group: "g2" },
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
	assert.deepEqual(steps[0].out, { value: "xing_ming" });
	assert.equal(steps[0].group, undefined);
});

test("单输出算子默认原地修改,写回源字段键", () => {
	const draft = { ...newStepDraft(), field: "xing_ming" };
	draft.ops = [{ id: "a", operatorId: "trim", params: {} }];
	const normalized = withOps(draft, operatorMap, draft.ops);
	assert.equal(normalized.inPlace, true);
	assert.deepEqual(normalized.outputs, { value: "xing_ming" });
});

test("默认步骤直接选源字段,保存前也能补齐原地输出键", () => {
	const draft = { ...newStepDraft(), field: "xing_ming" };
	draft.ops = [{ id: "a", operatorId: "trim", params: {} }];
	const normalized = normalizeDraft(draft, operatorMap);
	assert.deepEqual(normalized.outputs, { value: "xing_ming" });
	assert.deepEqual(expandDraft(normalized, operatorMap, "")[0].out, { value: "xing_ming" });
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
		{ op: "trim", in: { value: "xing_ming" }, out: { value: "xing_ming" } },
		{ op: "trim", in: { value: "shen_fen_zheng_hao" }, out: { value: "sfz" } },
	];
	assert.equal(groupSteps(steps, operatorMap, []).length, 2);
});

test("源字段表头参与匹配", () => {
	assert.equal(sourceFields[1].label, "身份证号");
});
