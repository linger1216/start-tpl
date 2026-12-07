import { useMutation, useQuery } from "@tanstack/react-query";
import { Eye, EyeOff, Workflow } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { SearchSelect } from "#/components/ui/search-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { accessQueryOptions } from "#/lib/api/auth";
import {
	type DataPipeline,
	type DataPipelineInput,
	dataApi,
	type GovernanceOutput,
	type GovernanceStep,
	type OperatorDef,
	operatorsApi,
	previewApi,
	type SourceField,
	type ValueType,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { pinyinKey } from "#/lib/pinyin-key";
import { cn } from "#/lib/utils";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	outputLabels,
	paramDisplay,
	RuleGrid,
	type RuleRow,
	RuleSelect,
	requiredText,
	ruleRow,
	uniqueText,
	valueTypeOptions,
	valueTypes,
} from "./editor-kit";
import { PipelineImportDialog } from "./import-dialog";
import { type DataEditorProps, DataResourcePage } from "./resource-page";

type StepDraft = {
	/** 源字段业务键,也就是第一个输入槽的绑定 */
	field: string;
	operatorId: string;
	/** 算子输入槽 Key → 本数据源业务键 */
	inputs: Record<string, string>;
	/** 算子输出槽 Key → 本数据源业务键 */
	outputs: Record<string, string>;
	/** 算子输出槽 Key → 用户写的中文名;业务键由中文名转拼音生成 */
	labels: Record<string, string>;
	/** 算子参数槽 Key → 覆盖值;留空用算子默认值 */
	params: Record<string, string>;
	type: ValueType;
	required: boolean;
	/** 行下方的效果预览是否展开 */
	open: boolean;
};

function newStep(): StepDraft {
	return {
		field: "",
		operatorId: "",
		inputs: {},
		outputs: {},
		labels: {},
		params: {},
		type: "text",
		required: false,
		open: false,
	};
}

/** 只绑定一个输入、一个输出的算子,可以直接「原地修改」(输出键 = 输入键)。 */
function isSingle(operator: OperatorDef | undefined) {
	return operator?.inputs.length === 1 && operator.outputs.length === 1;
}

function inPlace(step: StepDraft, operator: OperatorDef | undefined) {
	if (!isSingle(operator) || !operator) return false;
	const output = step.outputs[operator.outputs[0].key];
	return Boolean(step.field) && output === step.field;
}

function stepDraft(step: GovernanceStep, outputs: GovernanceOutput[]): StepDraft {
	const first = outputs.find((field) => Object.values(step.outputs ?? {}).includes(field.key));
	return {
		field: Object.values(step.inputs ?? {})[0] ?? "",
		operatorId: step.operatorId,
		inputs: { ...step.inputs },
		outputs: { ...step.outputs },
		labels: Object.fromEntries(
			Object.entries(step.outputs ?? {}).map(([slot, key]) => [
				slot,
				outputs.find((field) => field.key === key)?.label ?? "",
			]),
		),
		params: { ...step.params },
		type: first?.type ?? "text",
		required: first?.required ?? false,
		open: false,
	};
}

/** 切换算子时按新算子的槽位重置绑定:x 槽沿用同名槽的值,第一个输入槽沿用源字段。 */
function rebind(step: StepDraft, operator: OperatorDef | undefined): StepDraft {
	if (!operator) return { ...step, operatorId: "", inputs: {}, outputs: {}, labels: {}, params: {} };
	const inputs: Record<string, string> = {};
	operator.inputs.forEach((slot, index) => {
		inputs[slot.key] = step.inputs[slot.key] || (index === 0 ? step.field : "");
	});
	const outputs: Record<string, string> = {};
	const labels: Record<string, string> = {};
	for (const slot of operator.outputs) {
		outputs[slot.key] = step.outputs[slot.key] ?? "";
		labels[slot.key] = step.labels[slot.key] ?? "";
	}
	const params: Record<string, string> = {};
	for (const param of operator.params ?? []) params[param.key] = step.params[param.key] ?? "";
	// 算子的 Type 是输出值的类型建议(如日期标准化 → date),换算子时默认采用。
	return {
		...step,
		operatorId: operator.id,
		field: inputs[operator.inputs[0]?.key] ?? step.field,
		inputs,
		outputs,
		labels,
		params,
		type: operator.type ?? step.type,
	};
}

/** 一步产出的业务键 = 各输出槽绑定的键。 */
function stepOutputKeys(step: StepDraft, operator: OperatorDef | undefined) {
	if (!operator) return [];
	return operator.outputs.map((slot) => step.outputs[slot.key]?.trim() ?? "").filter(Boolean);
}

/**
 * 某一步可用的输入项:**显示名给人看,业务键给程序用**。
 * 源字段的显示名是 Excel 表头;前面步骤的产出用「输入名·槽标签」命名。
 */
function inputOptions(
	steps: RuleRow<StepDraft>[],
	sourceFields: SourceField[],
	operatorMap: Map<string, OperatorDef>,
	currentId: string,
) {
	const labels = new Map<string, string>();
	const options: Array<{ value: string; label: string }> = [];
	const add = (value: string, label: string) => {
		// 同一下拉里一个业务键只能出现一次;「原地修改」会让产出键与源字段同名。
		if (!value || labels.has(value)) return;
		const shown = options.some((option) => option.label === label) ? `${label}（${value}）` : label;
		options.push({ value, label: shown });
		labels.set(value, shown);
	};
	for (const field of sourceFields) add(field.key, field.header);
	for (const row of steps) {
		if (row.id === currentId) break;
		const operator = operatorMap.get(row.data.operatorId);
		if (!operator) continue;
		const inputLabels = operator.inputs.map(
			(slot) => labels.get(row.data.inputs[slot.key]) ?? row.data.inputs[slot.key],
		);
		const inputLabel = inputLabels[0] || "";
		const single = operator.outputs.length === 1;
		for (const slot of operator.outputs) {
			const key = row.data.outputs[slot.key]?.trim();
			if (!key) continue;
			add(key, row.data.labels[slot.key] || (single ? inputLabel || key : `${inputLabel}·${slot.label}`));
		}
	}
	return { options, labels };
}

function stepPayload(step: StepDraft, operator: OperatorDef | undefined): GovernanceStep {
	const operatorId = requiredText(step.operatorId, "步骤算子");
	if (!operator) throw new Error(`找不到步骤算子「${operatorId}」`);
	const inputs: Record<string, string> = {};
	operator.inputs.forEach((slot, index) => {
		inputs[slot.key] = requiredText((index === 0 ? step.field : step.inputs[slot.key]) ?? "", `${slot.label}输入字段`);
	});
	const outputs: Record<string, string> = {};
	for (const slot of operator.outputs)
		outputs[slot.key] = requiredText(step.outputs[slot.key] ?? "", `${slot.label}输出字段`);
	const params: Record<string, string> = {};
	for (const param of operator.params ?? []) {
		const value = (step.params[param.key] ?? "").trim();
		if (value) params[param.key] = value;
	}
	return { operatorId, inputs, outputs, ...(Object.keys(params).length ? { params } : {}) };
}

/** 字段值小眼睛:气泡里列出该字段在原始数据里的前几条值。 */
function FieldValuePopover({ sourceId, fieldKey, label }: { sourceId: string; fieldKey: string; label: string }) {
	return (
		<Popover>
			<PopoverTrigger
				render={
					<ActionIconButton label={`查看「${label}」的原始值`}>
						<Eye className="size-3.5" />
					</ActionIconButton>
				}
			/>
			<PopoverContent align="start" className="w-72 p-2.5">
				<FieldValueList sourceId={sourceId} fieldKey={fieldKey} label={label} />
			</PopoverContent>
		</Popover>
	);
}

function FieldValueList({ sourceId, fieldKey, label }: { sourceId: string; fieldKey: string; label: string }) {
	const query = useQuery(previewApi.fieldValues.queryOptions(sourceId, fieldKey, 5));
	const values = query.data?.values ?? [];
	return (
		<div className="space-y-1.5">
			<div className="truncate text-xs font-medium" title={label}>
				{label}
				<span className="ml-1.5 font-mono text-[11px] font-normal text-muted-foreground">{fieldKey}</span>
			</div>
			{query.isPending ? (
				<p className="text-xs text-muted-foreground">读取中…</p>
			) : query.isError ? (
				<p className="text-xs text-destructive">{toApiError(query.error).message}</p>
			) : values.length === 0 ? (
				<p className="text-xs text-muted-foreground">该数据源还没有导入原始数据。</p>
			) : (
				<ul className="max-h-56 space-y-1 overflow-y-auto">
					{/* 后端已去重,值本身唯一,可以做 key */}
					{values.map((value) => (
						<li key={value} className="truncate rounded bg-muted/60 px-1.5 py-1 font-mono text-xs" title={value}>
							{value}
						</li>
					))}
				</ul>
			)}
		</div>
	);
}

/**
 * 治理步骤效果预览:用该数据源已导入的原始数据跑一遍到本步为止的步骤链。
 * 改字段、算子或参数会自动重算(防抖 400ms)。
 */
function StepPreviewPanel({
	sourceId,
	target,
	steps,
	sourceFields,
	operatorMap,
}: {
	sourceId: string;
	target: number;
	steps: RuleRow<StepDraft>[];
	sourceFields: SourceField[];
	operatorMap: Map<string, OperatorDef>;
}) {
	const [limit, setLimit] = useState(5);
	const preview = useMutation(previewApi.steps.mutationOptions(sourceId));
	const chain = useMemo(() => {
		try {
			const payload: GovernanceStep[] = [];
			for (let index = 0; index <= target; index += 1) {
				payload.push(stepPayload(steps[index].data, operatorMap.get(steps[index].data.operatorId)));
			}
			return { json: JSON.stringify(payload), error: "" };
		} catch (error) {
			return { json: "", error: error instanceof Error ? error.message : String(error) };
		}
	}, [steps, target, operatorMap]);
	// 依赖只能放序列化后的链:父组件每次渲染都会新建数组与 Map,直接依赖会不停重跑。
	const { mutate } = preview;
	useEffect(() => {
		if (!sourceId || !chain.json) return;
		const timer = setTimeout(() => mutate({ steps: JSON.parse(chain.json), target, limit }), 400);
		return () => clearTimeout(timer);
	}, [sourceId, chain.json, target, limit, mutate]);

	const operator = operatorMap.get(steps[target]?.data.operatorId ?? "");
	const step = steps[target]?.data;
	const inputSlots = operator?.inputs ?? [];
	const outputSlots = operator?.outputs ?? [];
	// 表头用「这一步实际绑定的字段」的名字,比算子槽位的泛称(输入·文本)有意义。
	/** 前面步骤产出的业务键 → 用户写的中文名,供输入列显示。 */
	const producedLabels = new Map<string, string>();
	for (const row of steps.slice(0, target + 1)) {
		const def = operatorMap.get(row.data.operatorId);
		for (const slot of def?.outputs ?? []) {
			const key = row.data.outputs[slot.key]?.trim();
			const label = row.data.labels[slot.key]?.trim();
			if (key && label) producedLabels.set(key, label);
		}
	}
	const headerName = (slot: { key: string; label: string }, kind: "in" | "out") => {
		const bound = kind === "in" ? step?.inputs[slot.key] : step?.outputs[slot.key];
		if (!bound) return slot.label;
		if (kind === "out") return step?.labels[slot.key]?.trim() || bound;
		return sourceFields.find((field) => field.key === bound)?.header || producedLabels.get(bound) || bound;
	};
	const template = `1.75rem repeat(${inputSlots.length}, minmax(0,1fr)) repeat(${outputSlots.length}, minmax(0,1fr))`;
	const rows = preview.data?.rows ?? [];

	return (
		<div className="overflow-hidden rounded-md border border-border bg-muted/25">
			<div className="flex items-center justify-between gap-2 border-b border-border/60 px-2.5 py-1.5">
				<span className="text-xs font-medium">效果预览</span>
				<div className="flex items-center gap-2 text-xs text-muted-foreground">
					<span>{preview.isPending ? "计算中…" : chain.error ? "无法预览" : `共 ${rows.length} 条`}</span>
					<Select value={String(limit)} onValueChange={(value) => value && setLimit(Number(value))}>
						<SelectTrigger aria-label="预览条数" className="h-7 w-24 min-w-0 text-xs">
							<SelectValue>前 {limit} 条</SelectValue>
						</SelectTrigger>
						<SelectContent alignItemWithTrigger={false} align="start">
							{[5, 10, 20].map((count) => (
								<SelectItem key={count} value={String(count)}>
									前 {count} 条
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				</div>
			</div>
			<div className="px-2.5 py-2">
				{chain.error ? (
					<p className="text-xs text-destructive">补齐这一步的字段与输出后可预览：{chain.error}</p>
				) : !sourceId ? (
					<p className="text-xs text-muted-foreground">先选择数据源，预览会用它的原始数据计算。</p>
				) : preview.isError ? (
					<p className="text-xs text-destructive">{toApiError(preview.error).message}</p>
				) : rows.length === 0 ? (
					<p className="text-xs text-muted-foreground">
						{preview.isPending ? "读取原始数据…" : "该数据源还没有导入原始数据，请先到「原始数据」页导入 Excel。"}
					</p>
				) : (
					<div className="grid gap-1">
						<div
							className="grid items-center gap-2 text-[11px] font-medium tracking-[0.05em] text-muted-foreground"
							style={{ gridTemplateColumns: template }}
						>
							<span />
							{inputSlots.map((slot) => (
								<span key={slot.key} className="truncate" title="输入值">
									{headerName(slot, "in")}
								</span>
							))}
							{outputSlots.map((slot) => (
								<span key={slot.key} className="truncate" title="输出值">
									{headerName(slot, "out")}
								</span>
							))}
						</div>
						{rows.map((row, index) => (
							<div
								// biome-ignore lint/suspicious/noArrayIndexKey: 预览行是读时派生、没有稳定 id;只读展示,顺序即身份
								key={index}
								className="grid items-start gap-2 border-t border-border/50 pt-1 text-xs"
								style={{ gridTemplateColumns: template }}
							>
								<span className="text-right tabular-nums text-muted-foreground">{index + 1}</span>
								{inputSlots.map((slot) => (
									<span key={slot.key} className="min-w-0 truncate text-muted-foreground" title={row.inputs[slot.key]}>
										{row.inputs[slot.key] || "(空)"}
									</span>
								))}
								{outputSlots.map((slot) => (
									<span
										key={slot.key}
										className={cn("min-w-0 truncate", row.error && "text-destructive")}
										title={row.outputs[slot.key] ?? row.error}
									>
										{row.outputs[slot.key] || (row.error ? "失败" : "(空)")}
									</span>
								))}
								{row.error ? (
									<span
										className="text-destructive"
										style={{ gridColumn: `span ${1 + inputSlots.length + outputSlots.length}` }}
									>
										{row.error}
									</span>
								) : null}
							</div>
						))}
					</div>
				)}
			</div>
		</div>
	);
}

function PipelineEditor({ initial, onSave, ...dialog }: DataEditorProps<DataPipeline, DataPipelineInput>) {
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const [basics, setBasics] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
		sourceId: initial?.sourceId ?? "",
	}));
	const [steps, setSteps] = useState(() =>
		(initial?.steps ?? []).map((step) => ruleRow(stepDraft(step, initial?.output.fields ?? []))),
	);
	/**
	 * 旧配置里「直接取原始列」的输出不是任何一步的产出,编辑时原样带回去,
	 * 否则一保存就被步骤产出的字段覆盖掉了。
	 */
	const [carriedOutputs] = useState<GovernanceOutput[]>(() => {
		const produced = new Set((initial?.steps ?? []).flatMap((step) => Object.values(step.outputs ?? {})));
		return (initial?.output.fields ?? []).filter((field) => !produced.has(field.key));
	});
	const sourceQuery = useQuery(dataApi.sources.options.queryOptions());
	const sources = sourceQuery.data ?? [];
	const source = sources.find((item) => item.id === basics.sourceId);
	const sourceOptions = sources
		.filter((item) => basics.status === 0 || item.status === 1 || item.id === basics.sourceId)
		.map((item) => ({ value: item.id, label: item.name }));
	const operatorOptions = (operatorQuery.data ?? []).map((item) => ({ value: item.id, label: item.name }));
	const sourceFields = source?.config.fields ?? [];
	const rawKeys = new Set(sourceFields.map((field) => field.key));

	function savePipeline() {
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		const available = new Set(rawKeys);
		const payloadSteps = steps.map(({ data }, index) => {
			const operator = operatorMap.get(data.operatorId);
			const step = stepPayload(data, operator);
			for (const key of Object.values(step.inputs)) {
				// 上游步骤改过产出名时,这里是最常见的失效点,错误里带上步骤序号更好找。
				if (!available.has(key)) throw new Error(`第 ${index + 1} 步找不到输入字段「${key}」,请重新选一次源字段`);
			}
			for (const key of stepOutputKeys(data, operator)) available.add(key);
			return step;
		});
		// 输出字段由治理步骤产出:一步可能产出多个。
		const fields: GovernanceOutput[] = [];
		const seen = new Set<string>();
		for (const { data } of steps) {
			const operator = operatorMap.get(data.operatorId);
			if (!operator) continue;
			for (const slot of operator.outputs) {
				const key = data.outputs[slot.key]?.trim();
				if (!key || seen.has(key)) continue;
				seen.add(key);
				const label = data.labels[slot.key]?.trim();
				fields.push({ key, type: data.type, required: data.required, ...(label ? { label } : {}) });
			}
		}
		for (const field of carriedOutputs) {
			if (seen.has(field.key)) continue;
			seen.add(field.key);
			fields.push(field);
		}
		if (!fields.length) throw new Error("请至少添加一个治理步骤");
		uniqueText(
			fields.map(({ key }) => key),
			"输出业务键",
		);
		onSave({ ...basics, name, steps: payloadSteps, output: { fields } });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据治理" : "新建数据治理"}
			description="先选源字段，再选数据算子；每一步下方可预览前几条治理前后的值，输出字段的中文名会自动转成拼音业务键。"
			onSubmit={savePipeline}
			className="sm:max-w-4xl"
		>
			<ConfigBasics
				name={basics.name}
				onName={(name) => setBasics({ ...basics, name })}
				status={basics.status}
				onStatus={(status) => setBasics({ ...basics, status })}
				shared={basics.share}
				onShared={(share) => setBasics({ ...basics, share })}
			/>
			<DetailRow label="数据源">
				<SearchSelect
					label="数据源"
					value={basics.sourceId || undefined}
					options={sourceOptions}
					loading={sourceQuery.isPending}
					onValueChange={(sourceId) => setBasics({ ...basics, sourceId })}
				/>
				{sourceQuery.isError ? <Alert variant="danger">{toApiError(sourceQuery.error).message}</Alert> : null}
			</DetailRow>
			<RuleGrid
				label="治理步骤"
				itemLabel="步骤"
				template="grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)_minmax(0,1.6fr)_5rem_2.5rem_6.5rem]"
				header={["源字段", "数据算子", "输出", "类型", "必填"]}
				rows={steps}
				create={newStep}
				onChange={setSteps}
				ordered
				rowActions={(step, set, _id, index) => (
					<ActionIconButton
						label={step.open ? `收起步骤 ${index + 1} 的预览` : `预览步骤 ${index + 1} 的效果`}
						onClick={() => set({ ...step, open: !step.open })}
					>
						{step.open ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
					</ActionIconButton>
				)}
				renderDetail={(step, _set, _id, index) =>
					step.open ? (
						<StepPreviewPanel
							sourceId={basics.sourceId}
							target={index}
							steps={steps}
							sourceFields={sourceFields}
							operatorMap={operatorMap}
						/>
					) : null
				}
				render={(step, set, id) => {
					const operator = operatorMap.get(step.operatorId);
					// 只能引用源字段与**本行之前**步骤的产出 —— 后面步骤的产出此刻还不存在。
					const { options: inputChoices, labels: choiceLabels } = inputOptions(steps, sourceFields, operatorMap, id);
					const firstSlot = operator?.inputs[0];
					const extraSlots = operator?.inputs.slice(1) ?? [];
					const single = isSingle(operator);
					const place = inPlace(step, operator);
					const fieldLabel = choiceLabels.get(step.field) ?? step.field;
					return [
						<div key="field" className="grid min-w-0 gap-1">
							<div className="flex min-w-0 items-center gap-1">
								<div className="min-w-0 flex-1">
									<RuleSelect
										label="源字段"
										value={step.field}
										options={inputChoices}
										emptyLabel="请选择源字段"
										onChange={(field) => {
											const inputs = { ...step.inputs };
											if (firstSlot) inputs[firstSlot.key] = field;
											set({ ...step, field, inputs });
										}}
									/>
								</div>
								{basics.sourceId && rawKeys.has(step.field) ? (
									<FieldValuePopover sourceId={basics.sourceId} fieldKey={step.field} label={fieldLabel} />
								) : null}
							</div>
							{extraSlots.map((slot) => (
								<div key={slot.key} className="flex min-w-0 items-center gap-1">
									<span
										className="w-10 shrink-0 truncate text-right text-[11px] text-muted-foreground"
										title={slot.label}
									>
										{slot.label}
									</span>
									<div className="min-w-0 flex-1">
										<RuleSelect
											label={`输入·${slot.label}`}
											value={step.inputs[slot.key] ?? ""}
											options={inputChoices}
											emptyLabel={slot.label}
											onChange={(value) => set({ ...step, inputs: { ...step.inputs, [slot.key]: value } })}
										/>
									</div>
								</div>
							))}
						</div>,
						<div key="op" className="grid min-w-0 gap-1">
							<RuleSelect
								label="数据算子"
								value={step.operatorId}
								options={operatorOptions}
								emptyLabel="请选择算子"
								onChange={(operatorId) => set(rebind(step, operatorMap.get(operatorId)))}
							/>
							{(operator?.params ?? []).map((param) => (
								<div key={param.key} className="flex min-w-0 items-center gap-1.5">
									<span
										className="w-14 shrink-0 truncate text-right text-[11px] text-muted-foreground"
										title={param.hint || param.label}
									>
										{param.label}
									</span>
									<Input
										aria-label={`参数·${param.label}`}
										className="h-8 min-w-0 flex-1 font-mono text-xs"
										placeholder={`默认 ${paramDisplay(param.default)}`}
										title={param.hint}
										value={step.params[param.key] ?? ""}
										onChange={(event) => set({ ...step, params: { ...step.params, [param.key]: event.target.value } })}
									/>
								</div>
							))}
						</div>,
						<div key="out" className="grid min-w-0 gap-1">
							{operator ? (
								operator.outputs.map((slot) => {
									const key = step.outputs[slot.key] ?? "";
									const slotPlace = place && single && slot.key === operator.outputs[0].key;
									const name = slotPlace ? "" : (step.labels[slot.key] ?? "");
									return (
										<div key={slot.key} className="grid min-w-0 gap-0.5">
											<div className="flex min-w-0 items-center gap-1">
												<Input
													aria-label={`输出·${slot.label}的中文名`}
													className="h-8 min-w-0 flex-1 text-xs"
													placeholder={slotPlace ? fieldLabel : "中文名"}
													readOnly={slotPlace}
													title={name || slotPlace ? fieldLabel : undefined}
													value={name}
													onChange={(event) => {
														const label = event.target.value;
														const generated = pinyinKey(label);
														set({
															...step,
															labels: { ...step.labels, [slot.key]: label },
															outputs: generated ? { ...step.outputs, [slot.key]: generated } : step.outputs,
														});
													}}
												/>
												{single && slot.key === operator.outputs[0].key ? (
													slotPlace ? (
														<ActionButton
															onClick={() => set({ ...step, outputs: { ...step.outputs, [slot.key]: "" } })}
															className="shrink-0"
														>
															取消原地
														</ActionButton>
													) : (
														<ActionButton
															onClick={() => set({ ...step, outputs: { ...step.outputs, [slot.key]: step.field } })}
															className="shrink-0"
															disabled={!step.field}
														>
															原地修改
														</ActionButton>
													)
												) : null}
											</div>
											<span className="truncate font-mono text-[11px] text-muted-foreground" title={key}>
												{slotPlace ? `原地修改 ${key}` : key || "业务键自动生成"}
											</span>
										</div>
									);
								})
							) : (
								<span className="truncate text-xs text-muted-foreground">先选源字段与算子</span>
							)}
						</div>,
						<RuleSelect
							key="type"
							label="输出类型"
							value={step.type}
							options={valueTypeOptions}
							onChange={(type) => {
								if (type) set({ ...step, type });
							}}
						/>,
						<Switch
							key="req"
							aria-label="输出字段必填"
							checked={step.required}
							onCheckedChange={(required) => set({ ...step, required })}
						/>,
					];
				}}
			/>
			<p className="text-xs text-muted-foreground">
				算子决定「怎么做」，参数留空就用算子默认值；这里按槽位绑定「对哪一列做、结果叫什么」。新增算子只需在 Go
				注册表里加一条。
			</p>
		</DataEditorDialog>
	);
}

function PipelineDetails({ record }: { record: DataPipeline }) {
	const source = useQuery(dataApi.sources.detail.queryOptions(record.sourceId));
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const steps = record.steps ?? [];
	const labels = outputLabels(record, source.data?.config.fields ?? [], operatorMap);
	return (
		<div className="space-y-4">
			<div>
				<DetailRow label="数据源">{source.data?.name ?? record.sourceId}</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
			</div>
			<DetailTable
				title="治理步骤（按执行顺序）"
				count={steps.length}
				template="grid-cols-[2rem_minmax(0,1.3fr)_minmax(0,1fr)_minmax(0,1.5fr)]"
				header={["", "数据算子", "输入", "输出"]}
				rows={steps.map((step, index) => {
					const operator = operatorMap.get(step.operatorId);
					const inputs = operator
						? operator.inputs.map((slot) => step.inputs[slot.key]).filter(Boolean)
						: Object.values(step.inputs ?? {});
					const outputs = operator
						? operator.outputs.map((slot) => step.outputs[slot.key]).filter(Boolean)
						: Object.values(step.outputs ?? {});
					return {
						key: `${index}-${step.operatorId}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<div key="op" className="min-w-0">
								<span className="block truncate" title={operator?.name ?? step.operatorId}>
									{operator?.name ?? `已移除的算子（${step.operatorId}）`}
								</span>
								{operator?.params?.length ? (
									<span className="block truncate font-mono text-[11px] text-muted-foreground">
										{operator.params
											.map((param) => `${param.label}=${paramDisplay(step.params?.[param.key] || param.default)}`)
											.join("、")}
									</span>
								) : null}
							</div>,
							<span key="in" className="truncate" title={inputs.join("、")}>
								{inputs.map((key) => labels.get(key) ?? key).join("、")}
							</span>,
							<span key="out" className="min-w-0">
								{outputs.map((key) => (
									<span key={key} className="block truncate" title={labels.get(key) ?? key}>
										{labels.get(key) ?? key}
										<span className="ml-1.5 font-mono text-[11px] text-muted-foreground">{key}</span>
									</span>
								))}
							</span>,
						],
					};
				})}
			/>
			<DetailTable
				title="治理输出"
				count={record.output.fields.length}
				template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1.2fr)_4rem_3.5rem_minmax(0,8rem)]"
				header={["", "字段名", "业务键", "类型", "必填", "取值来源"]}
				rows={record.output.fields.map((field, index) => ({
					key: field.key,
					cells: [
						<RowIndex key="i" index={index} />,
						<span key="n" className="truncate" title={field.label ?? labels.get(field.key) ?? field.key}>
							{field.label ?? labels.get(field.key) ?? "—"}
						</span>,
						<span key="k" className="truncate font-mono text-xs" title={field.key}>
							{field.key}
						</span>,
						<span key="t">{valueTypes[field.type]}</span>,
						<span key="r" className="flex justify-center">
							{field.required ? (
								<Tag variant="outline" className="px-1.5 text-xs">
									必填
								</Tag>
							) : (
								<span className="text-xs text-muted-foreground/60">—</span>
							)}
						</span>,
						<span key="s" className="truncate text-xs text-muted-foreground">
							{field.fromRaw ? `直接读取 ${field.fromRaw}` : "治理值"}
						</span>,
					],
				}))}
			/>
		</div>
	);
}

export function DataPipelinesPage() {
	const [importing, setImporting] = useState<DataPipeline | null>(null);
	const canImport = useHasPerm("sys:data_pipeline:import");
	const mappingAccess = useQuery({ ...accessQueryOptions("/data-system/mappings"), enabled: canImport });
	const subjectAccess = useQuery({ ...accessQueryOptions("/data-system/subjects"), enabled: canImport });
	return (
		<>
			<DataResourcePage
				title="数据治理"
				description="引用数据算子，把原始列标准化为可用于匹配主体和写入档案的字段。"
				Icon={Workflow}
				permission="data_pipeline"
				resource={dataApi.pipelines}
				getName={(row) => row.name}
				columns={[
					{ key: "steps", label: "治理步骤", render: (row) => row.steps?.length ?? 0 },
					{ key: "output", label: "输出字段", render: (row) => row.output.fields.length },
					{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
				]}
				Editor={PipelineEditor}
				Details={PipelineDetails}
				extraAction={(row) =>
					canImport && mappingAccess.data?.allowed && subjectAccess.data?.allowed && row.status === 1 ? (
						<ActionButton onClick={() => setImporting(row)}>导入 Excel</ActionButton>
					) : null
				}
			/>
			{importing ? <PipelineImportDialog pipeline={importing} onClose={() => setImporting(null)} /> : null}
		</>
	);
}
