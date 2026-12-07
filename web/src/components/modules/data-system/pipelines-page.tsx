import { useQuery } from "@tanstack/react-query";
import { Workflow } from "lucide-react";
import { useState } from "react";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { SearchSelect } from "#/components/ui/search-select";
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
	type SourceField,
	type ValueType,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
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
	operatorId: string;
	/** 算子输入槽 Key → 本数据源业务键 */
	inputs: Record<string, string>;
	/** 算子输出槽 Key → 本数据源业务键 */
	outputs: Record<string, string>;
	/** 算子参数槽 Key → 覆盖值;留空用算子默认值 */
	params: Record<string, string>;
	type: ValueType;
	required: boolean;
};

function newStep(): StepDraft {
	return { operatorId: "", inputs: {}, outputs: {}, params: {}, type: "text", required: false };
}

/** 只绑定一个输入、一个输出的算子,可以直接「原地修改」(输出键 = 输入键)。 */
function isSingle(operator: OperatorDef | undefined) {
	return operator?.inputs.length === 1 && operator.outputs.length === 1;
}

function inPlace(step: StepDraft, operator: OperatorDef | undefined) {
	if (!isSingle(operator) || !operator) return false;
	const inputKey = step.inputs[operator.inputs[0].key];
	return Boolean(inputKey) && step.outputs[operator.outputs[0].key] === inputKey;
}

function stepDraft(step: GovernanceStep, outputs: GovernanceOutput[]): StepDraft {
	const first = outputs.find((field) => Object.values(step.outputs ?? {}).includes(field.key));
	return {
		operatorId: step.operatorId,
		inputs: { ...step.inputs },
		outputs: { ...step.outputs },
		params: { ...step.params },
		type: first?.type ?? "text",
		required: first?.required ?? false,
	};
}

/** 切换算子时按新算子的槽位重置绑定:x 槽沿用同名槽的值,其余清空。 */
function rebind(step: StepDraft, operator: OperatorDef | undefined): StepDraft {
	if (!operator) return { ...step, operatorId: "", inputs: {}, outputs: {}, params: {} };
	const inputs: Record<string, string> = {};
	for (const slot of operator.inputs) inputs[slot.key] = step.inputs[slot.key] ?? "";
	const outputs: Record<string, string> = {};
	for (const slot of operator.outputs) outputs[slot.key] = step.outputs[slot.key] ?? "";
	const params: Record<string, string> = {};
	for (const param of operator.params ?? []) params[param.key] = step.params[param.key] ?? "";
	// 算子的 Type 是输出值的类型建议(如日期标准化 → date),换算子时默认采用。
	return { ...step, operatorId: operator.id, inputs, outputs, params, type: operator.type ?? step.type };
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
		if (!value) return;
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
			add(key, single ? inputLabel || key : `${inputLabel}·${slot.label}`);
		}
	}
	return { options, labels };
}

function stepPayload(step: StepDraft, operator: OperatorDef | undefined): GovernanceStep {
	const operatorId = requiredText(step.operatorId, "步骤算子");
	if (!operator) throw new Error(`找不到步骤算子「${operatorId}」`);
	const inputs: Record<string, string> = {};
	for (const slot of operator.inputs)
		inputs[slot.key] = requiredText(step.inputs[slot.key] ?? "", `${slot.label}输入字段`);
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
	const rawKeys = sourceFields.map((field) => field.key);

	function savePipeline() {
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		const available = new Set(rawKeys);
		const payloadSteps = steps.map(({ data }) => {
			const operator = operatorMap.get(data.operatorId);
			const step = stepPayload(data, operator);
			for (const key of Object.values(step.inputs)) {
				if (!available.has(key)) throw new Error(`找不到步骤输入字段「${key}」`);
			}
			for (const key of stepOutputKeys(data, operator)) available.add(key);
			return step;
		});
		// 输出字段由治理步骤产出:一步可能产出多个。
		const fields: GovernanceOutput[] = [];
		const seen = new Set<string>();
		for (const { data } of steps) {
			for (const key of stepOutputKeys(data, operatorMap.get(data.operatorId))) {
				if (!key || seen.has(key)) continue;
				seen.add(key);
				fields.push({ key, type: data.type, required: data.required });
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
			description="每一步引用一个数据算子，并按槽位绑定本数据源的字段；算子参数可在这里覆盖，留空就用算子默认值。"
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
				template="grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)_minmax(0,2fr)_4.5rem_3rem_4.5rem]"
				header={["数据算子", "输入", "输出", "类型", "必填"]}
				rows={steps}
				create={newStep}
				onChange={setSteps}
				ordered
				render={(step, set, id) => {
					const operator = operatorMap.get(step.operatorId);
					// 只能引用源字段与**本行之前**步骤的产出 —— 后面步骤的产出此刻还不存在。
					const { options: inputChoices } = inputOptions(steps, sourceFields, operatorMap, id);
					if (!operator) {
						return [
							<RuleSelect
								key="op"
								label="数据算子"
								value={step.operatorId}
								options={operatorOptions}
								emptyLabel="请选择算子"
								onChange={(operatorId) => set(rebind(step, operatorMap.get(operatorId)))}
							/>,
							<span key="in" className="truncate text-xs text-muted-foreground">
								先选算子
							</span>,
							<span key="out" className="truncate text-xs text-muted-foreground">
								—
							</span>,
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
					}
					const single = isSingle(operator);
					const place = inPlace(step, operator);
					return [
						<div key="op" className="grid min-w-0 gap-1">
							<RuleSelect
								label="数据算子"
								value={step.operatorId}
								options={operatorOptions}
								emptyLabel="请选择算子"
								onChange={(operatorId) => set(rebind(step, operatorMap.get(operatorId)))}
							/>
							{(operator.params ?? []).map((param) => (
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
						<div key="in" className="grid min-w-0 gap-1">
							{operator.inputs.map((slot) => (
								<RuleSelect
									key={slot.key}
									label={`输入·${slot.label}`}
									value={step.inputs[slot.key] ?? ""}
									options={inputChoices}
									emptyLabel={operator.inputs.length > 1 ? `${slot.label}` : "请选择输入字段"}
									onChange={(value) => set({ ...step, inputs: { ...step.inputs, [slot.key]: value } })}
								/>
							))}
						</div>,
						<div key="out" className="grid min-w-0 gap-1">
							{operator.outputs.map((slot) => {
								const inputKey = operator.inputs[0] ? (step.inputs[operator.inputs[0].key] ?? "") : "";
								return (
									<div key={slot.key} className="flex min-w-0 items-center gap-1.5">
										<Input
											aria-label={`输出·${slot.label}`}
											className="min-w-0 flex-1 font-mono text-xs"
											placeholder={single ? (inputKey ? `${inputKey}（原地）` : "输出业务键") : slot.label}
											value={place && single ? inputKey : (step.outputs[slot.key] ?? "")}
											readOnly={place && single}
											onChange={(event) =>
												set({ ...step, outputs: { ...step.outputs, [slot.key]: event.target.value } })
											}
										/>
										{single && slot.key === operator.outputs[0].key ? (
											place ? (
												<ActionButton
													onClick={() => set({ ...step, outputs: { ...step.outputs, [slot.key]: "" } })}
													className="shrink-0"
												>
													取消原地
												</ActionButton>
											) : (
												<ActionButton
													onClick={() => set({ ...step, outputs: { ...step.outputs, [slot.key]: inputKey } })}
													className="shrink-0"
													disabled={!inputKey}
												>
													原地修改
												</ActionButton>
											)
										) : null}
									</div>
								);
							})}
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
							<span key="out" className="truncate font-mono text-xs" title={outputs.join("、")}>
								{outputs.join("、")}
							</span>,
						],
					};
				})}
			/>
			<DetailTable
				title="治理输出"
				count={record.output.fields.length}
				template="grid-cols-[2rem_minmax(0,1.2fr)_4rem_3.5rem_minmax(0,10rem)]"
				header={["", "业务键", "类型", "必填", "取值来源"]}
				rows={record.output.fields.map((field, index) => ({
					key: field.key,
					cells: [
						<RowIndex key="i" index={index} />,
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
