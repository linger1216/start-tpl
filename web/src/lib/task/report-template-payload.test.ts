import assert from "node:assert/strict";
import test from "node:test";
import { reportTemplatePayloadOf } from "./report-template-payload.ts";

// 回归:模板表单只编辑部分属性,保存时不能把界面上没暴露的
// rules / requiredWhen / readOnly 抹掉(否则「保存一次」就丢高级配置)。
test("保存模板时保留 rules 与元素字段的 requiredWhen/readOnly", () => {
	const rules = [{ left: "start", op: "lte" as const, right: "end", message: "起始不能晚于结束" }];
	const requiredWhen = { field: "amount", equals: 1 };
	const payload = reportTemplatePayloadOf({
		kind: "TABLE",
		rules,
		fields: [
			{
				id: "items",
				label: "明细",
				type: "array",
				required: false,
				itemFields: [
					{
						id: "kind",
						label: "类别",
						type: "text",
						required: false,
						// 元素字段在界面上不编辑这两项,保存时要原样带回
						original: { id: "kind", label: "类别", type: "text", required: false, requiredWhen, readOnly: true },
					},
					{ id: "amount", label: "数量", type: "integer", required: false },
				],
			},
			{ id: "start", label: "起始", type: "text", required: false },
			{ id: "end", label: "结束", type: "text", required: false },
		],
	}) as {
		rules: unknown[];
		fields: Array<{ itemFields: Array<Record<string, unknown>> }>;
	};

	assert.deepEqual(payload.rules, rules);
	assert.deepEqual(payload.fields[0].itemFields[0]?.requiredWhen, requiredWhen);
	assert.equal(payload.fields[0].itemFields[0]?.readOnly, true);
});
