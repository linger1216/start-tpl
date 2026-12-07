import type { GovernanceOutput, GovernanceStep, OperatorDef, ValueType } from "../api/data-system";

/**
 * 一行治理步骤 = 一个源字段 + 一条有序算子链。
 * 落库时展开成多条扁平 Step(同 `group`),执行与校验仍只看扁平结构。
 */
export type StepOp = { id: string; operatorId: string; params: Record<string, string> };

/** 行/段的本地标识:只活在编辑器会话里,用来做 React key。 */
let sequence = 0;
function rowId() {
	sequence += 1;
	return `step-${sequence}`;
}

export type StepDraft = {
	/** 源字段业务键,也就是链首步的输入 */
	field: string;
	/** 有序算子链;链长 >1 时每个算子都必须单进单出 */
	ops: StepOp[];
	/** 多输入算子非首槽的绑定(目前只有单输入算子,留作扩展) */
	extraInputs: Record<string, string>;
	/** 末算子输出槽 → 业务键 */
	outputs: Record<string, string>;
	/** 末算子输出槽 → 用户写的中文名;业务键由中文名转拼音生成 */
	names: Record<string, string>;
	/** 原地修改:整条链的终值写回源字段键。这是用户意图,能否生效看 effectiveInPlace */
	inPlace: boolean;
	type: ValueType;
	open: boolean;
};

/** 单进单出的算子才能串进一条链;多槽算子(联系人拆分)只能独占一行。 */
export function chainable(operator: OperatorDef | undefined) {
	return Boolean(operator && operator.inputs.length === 1 && operator.outputs.length === 1);
}

export function newStepDraft(): StepDraft {
	return {
		field: "",
		ops: [{ id: rowId(), operatorId: "", params: {} }],
		extraInputs: {},
		outputs: {},
		names: {},
		// 默认原地修改:不新建列是最常见的诉求;填中文名即退出原地。
		inPlace: true,
		type: "text",
		open: false,
	};
}

export function newOp(operatorId = ""): StepOp {
	return { id: rowId(), operatorId, params: {} };
}

/**
 * 原地修改是用户的意图,只有「链上全是单进单出 + 已选源字段」时才真的生效。
 * 意图本身保存下来,中途换算子/清源字段再恢复时不会被吃掉。
 */
export function inPlaceEnabled(draft: StepDraft, operatorMap: Map<string, OperatorDef>): boolean {
	const defs = draft.ops.map((op) => operatorMap.get(op.operatorId));
	return draft.inPlace && Boolean(draft.field) && defs.length > 0 && defs.every((def) => chainable(def));
}

/** 原地修改生效时,每个输出槽都写回源字段键。 */
export function normalizeDraft(draft: StepDraft, operatorMap: Map<string, OperatorDef>): StepDraft {
	if (!inPlaceEnabled(draft, operatorMap)) return draft;
	const outputs = Object.fromEntries(Object.keys(draft.outputs).map((slot) => [slot, draft.field]));
	return { ...draft, outputs };
}

/** 换算子 / 增删链上某段之后重算槽位:输出与参数按槽 Key 保留同名值。 */
export function withOps(draft: StepDraft, operatorMap: Map<string, OperatorDef>, ops: StepOp[]): StepDraft {
	const first = operatorMap.get(ops[0]?.operatorId ?? "");
	const last = operatorMap.get(ops[ops.length - 1]?.operatorId ?? "");
	const outputs: Record<string, string> = {};
	const names: Record<string, string> = {};
	for (const slot of last?.outputs ?? []) {
		outputs[slot.key] = draft.outputs[slot.key] ?? "";
		names[slot.key] = draft.names[slot.key] ?? "";
	}
	const extraInputs: Record<string, string> = {};
	first?.inputs.forEach((slot, index) => {
		if (index > 0) extraInputs[slot.key] = draft.extraInputs[slot.key] ?? "";
	});
	return normalizeDraft({ ...draft, ops, outputs, names, extraInputs, type: last?.type ?? draft.type }, operatorMap);
}

/** 草稿 → 扁平步骤。返回空数组表示这一行还没选算子。 */
export function expandDraft(draft: StepDraft, operatorMap: Map<string, OperatorDef>, group: string): GovernanceStep[] {
	const ops = draft.ops.filter((op) => op.operatorId);
	const defs = ops.map((op) => operatorMap.get(op.operatorId));
	if (!ops.length || defs.some((def) => !def)) return [];
	const last = defs[defs.length - 1];
	// 链上每一步都写同一个键:原地修改就是源字段键,否则是末算子的输出键。
	const chainKey = inPlaceEnabled(draft, operatorMap)
		? draft.field
		: (draft.outputs[last?.outputs[0]?.key ?? ""] ?? "").trim();
	return ops.map((op, index) => {
		const def = defs[index];
		const isLast = index === ops.length - 1;
		const inputs: Record<string, string> = {};
		if (def) {
			def.inputs.forEach((slot, position) => {
				inputs[slot.key] =
					position === 0 ? (index === 0 ? draft.field : chainKey) : (draft.extraInputs[slot.key] ?? "");
			});
		}
		const outputs: Record<string, string> = {};
		for (const slot of def?.outputs ?? []) {
			outputs[slot.key] = isLast
				? inPlaceEnabled(draft, operatorMap)
					? draft.field
					: (draft.outputs[slot.key] ?? "")
				: chainKey;
		}
		const params: Record<string, string> = {};
		for (const [key, value] of Object.entries(op.params)) {
			const trimmed = value.trim();
			if (trimmed) params[key] = trimmed;
		}
		return {
			operatorId: op.operatorId,
			inputs,
			outputs,
			...(Object.keys(params).length ? { params } : {}),
			...(group ? { group } : {}),
		};
	});
}

/** 这一行会产出的业务键(末算子的输出槽)。 */
export function draftOutputKeys(draft: StepDraft, operatorMap: Map<string, OperatorDef>): string[] {
	const last = operatorMap.get(draft.ops[draft.ops.length - 1]?.operatorId ?? "");
	return (last?.outputs ?? []).map((slot) => draft.outputs[slot.key]?.trim() ?? "").filter(Boolean);
}

/** 已保存的扁平步骤 → 编辑器草稿行。没有 group 的旧数据一步一行。 */
export function groupSteps(
	steps: GovernanceStep[],
	operatorMap: Map<string, OperatorDef>,
	outputs: GovernanceOutput[],
): StepDraft[] {
	const groups: GovernanceStep[][] = [];
	for (const step of steps) {
		const current = groups[groups.length - 1];
		if (step.group && current && current[current.length - 1].group === step.group) current.push(step);
		else groups.push([step]);
	}
	const labels = new Map<string, string>();
	for (const field of outputs) {
		if (field.label) labels.set(field.key, field.label);
	}
	return groups.map((group) => {
		const first = group[0];
		const last = group[group.length - 1];
		const firstDef = operatorMap.get(first.operatorId);
		const lastDef = operatorMap.get(last.operatorId);
		const names: Record<string, string> = {};
		const outs: Record<string, string> = {};
		for (const slot of lastDef?.outputs ?? []) {
			const key = last.outputs[slot.key] ?? "";
			outs[slot.key] = key;
			names[slot.key] = key ? (labels.get(key) ?? "") : "";
		}
		const extraInputs: Record<string, string> = {};
		firstDef?.inputs.forEach((slot, index) => {
			if (index > 0) extraInputs[slot.key] = first.inputs[slot.key] ?? "";
		});
		const output = outs[lastDef?.outputs[0]?.key ?? ""];
		const field = first.inputs[firstDef?.inputs[0]?.key ?? "value"] ?? "";
		// 原地修改的链上每一步都把终值写回源字段键,读回时按这个特征还原。
		const inPlace =
			group.every((step) => Object.values(step.outputs ?? {}).every((key) => key === field)) &&
			group.every((step) => chainable(operatorMap.get(step.operatorId)));
		return {
			field,
			ops: group.map((step) => ({ id: rowId(), operatorId: step.operatorId, params: { ...(step.params ?? {}) } })),
			extraInputs,
			outputs: outs,
			names,
			inPlace: Boolean(field) && (output === field || inPlace),
			type: outputs.find((item) => Object.values(outs).includes(item.key))?.type ?? "text",
			open: false,
		};
	});
}
