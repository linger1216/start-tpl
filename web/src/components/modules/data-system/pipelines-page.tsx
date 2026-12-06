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
	type DataOperator,
	type DataPipeline,
	type DataPipelineInput,
	dataApi,
	type GovernanceOutput,
	type GovernanceStep,
	type SourceField,
	type ValueType,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	outputLabels,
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
	input: string;
	/** 单输出算子的输出业务键 */
	output: string;
	/** 联系人拆分的两个输出业务键 */
	name: string;
	phone: string;
	/** 原地修改:输出即输入,不改名 */
	inPlace: boolean;
	type: ValueType;
	required: boolean;
};

function newStep(): StepDraft {
	return {
		operatorId: "",
		input: "",
		output: "",
		name: "",
		phone: "",
		inPlace: false,
		type: "text",
		required: false,
	};
}

function isSplit(operator: DataOperator | undefined) {
	return operator?.op === "split_contact";
}

function stepDraft(step: GovernanceStep, outputs: GovernanceOutput[]): StepDraft {
	const keys = step.outputs ? [step.outputs.name, step.outputs.phone] : [step.output ?? ""];
	const first = outputs.find((field) => field.key === keys[0]);
	const draft: StepDraft = {
		...newStep(),
		operatorId: step.operatorId,
		input: step.input,
		output: step.outputs ? "" : (step.output ?? ""),
		name: step.outputs?.name ?? "",
		phone: step.outputs?.phone ?? "",
		type: first?.type ?? (step.op === "normalize_date" ? "date" : "text"),
		required: first?.required ?? false,
	};
	if (!step.outputs && draft.output && draft.output === draft.input) draft.inPlace = true;
	return draft;
}

/** 一步产出的业务键:原地修改时就是输入键,拆分则产出两个。 */
function stepOutputKeys(step: StepDraft, operator: DataOperator | undefined) {
	if (isSplit(operator)) return [step.name.trim(), step.phone.trim()];
	return [step.inPlace ? step.input.trim() : step.output.trim()];
}

/**
 * 某一步可用的输入项:**显示名给人看,业务键给程序用**。
 * 源字段的显示名是 Excel 表头;前面步骤的产出沿用它输入的名字。
 */
function inputOptions(steps: RuleRow<StepDraft>[], sourceFields: SourceField[], currentId: string) {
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
		const step = row.data;
		const inputLabel = labels.get(step.input) ?? step.input;
		if (step.phone) {
			add(step.name.trim(), `${inputLabel}·姓名`);
			add(step.phone.trim(), `${inputLabel}·手机号`);
		} else if (!step.inPlace) {
			add(step.output.trim(), inputLabel);
		}
	}
	return { options, labels };
}

function stepPayload(step: StepDraft, operator: DataOperator | undefined): GovernanceStep {
	const operatorId = requiredText(step.operatorId, "步骤算子");
	const input = requiredText(step.input, "步骤输入字段");
	if (isSplit(operator)) {
		const name = requiredText(step.name, "姓名输出字段");
		const phone = requiredText(step.phone, "手机号输出字段");
		if (name === phone) throw new Error("姓名和手机号要使用不同的输出字段");
		return { operatorId, input, outputs: { name, phone } };
	}
	const output = step.inPlace ? input : requiredText(step.output, "步骤输出字段");
	return { operatorId, input, output };
}

function PipelineEditor({ initial, onSave, ...dialog }: DataEditorProps<DataPipeline, DataPipelineInput>) {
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
		const produced = new Set(
			(initial?.steps ?? []).flatMap((step) =>
				step.outputs ? [step.outputs.name, step.outputs.phone] : [step.output ?? ""],
			),
		);
		return (initial?.output.fields ?? []).filter((field) => !produced.has(field.key));
	});
	const sourceQuery = useQuery(dataApi.sources.options.queryOptions());
	const operatorQuery = useQuery(dataApi.operators.options.queryOptions());
	const sources = sourceQuery.data ?? [];
	const operators = operatorQuery.data ?? [];
	const operatorMap = new Map(operators.map((item) => [item.id, item]));
	const source = sources.find((item) => item.id === basics.sourceId);
	const sourceOptions = sources
		.filter((item) => basics.status === 0 || item.status === 1 || item.id === basics.sourceId)
		.map((item) => ({ value: item.id, label: item.name }));
	// 算子名通常已包含操作语义(如「日期标准化-月报」),不再拼接操作名,避免下拉被截断。
	const operatorOptions = operators
		.filter((item) => basics.status === 0 || item.status === 1)
		.map((item) => ({ value: item.id, label: item.name }));
	const sourceFields = source?.config.fields ?? [];
	const rawKeys = sourceFields.map((field) => field.key);

	function savePipeline() {
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		const available = new Set(rawKeys);
		const payloadSteps = steps.map(({ data }) => {
			const step = stepPayload(data, operatorMap.get(data.operatorId));
			if (!available.has(step.input)) throw new Error(`找不到步骤输入字段「${step.input}」`);
			for (const key of stepOutputKeys(data, operatorMap.get(data.operatorId))) available.add(key);
			return step;
		});
		// 输出字段由治理步骤产出:一步可能产出多个(联系人拆分)。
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
			description="每一步都引用一个已配置的治理算子，并绑定本数据源里的实际字段。"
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
				template="grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1.5fr)_4.5rem_3rem_4.5rem]"
				header={["治理算子", "输入字段", "输出字段", "类型", "必填"]}
				rows={steps}
				create={newStep}
				onChange={setSteps}
				ordered
				render={(step, set, id) => {
					const operator = operatorMap.get(step.operatorId);
					// 只能引用源字段与**本行之前**步骤的产出 —— 后面步骤的产出此刻还不存在。
					const { options: inputChoices } = inputOptions(steps, sourceFields, id);
					return [
						<RuleSelect
							key="op"
							label="治理算子"
							value={step.operatorId}
							options={operatorOptions}
							emptyLabel="请选择算子"
							onChange={(operatorId) => {
								if (!operatorId) return set({ ...step, operatorId: "" });
								const picked = operatorMap.get(operatorId);
								set({
									...step,
									operatorId,
									type: picked?.op === "normalize_date" ? "date" : "text",
								});
							}}
						/>,
						<RuleSelect
							key="in"
							label="输入字段"
							value={step.input}
							options={inputChoices}
							emptyLabel="请选择输入字段"
							onChange={(input) => set({ ...step, input })}
						/>,
						isSplit(operator) ? (
							<div key="out" className="grid gap-1">
								<Input
									aria-label="姓名输出"
									value={step.name}
									placeholder="姓名输出"
									onChange={(event) => set({ ...step, name: event.target.value })}
								/>
								<Input
									aria-label="手机号输出"
									value={step.phone}
									placeholder="手机号输出"
									onChange={(event) => set({ ...step, phone: event.target.value })}
								/>
							</div>
						) : (
							<div key="out" className="flex min-w-0 items-center gap-1.5">
								<Input
									aria-label="输出业务键"
									className="min-w-0 flex-1 font-mono text-xs"
									readOnly={step.inPlace}
									value={step.inPlace ? step.input : step.output}
									placeholder="输出业务键"
									onChange={(event) => set({ ...step, output: event.target.value })}
								/>
								{step.inPlace ? (
									<ActionButton onClick={() => set({ ...step, inPlace: false, output: "" })} className="shrink-0">
										取消原地
									</ActionButton>
								) : (
									<ActionButton
										onClick={() => set({ ...step, inPlace: true, output: step.input })}
										className="shrink-0"
										disabled={!step.input}
									>
										原地修改
									</ActionButton>
								)}
							</div>
						),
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
				算子决定「怎么做」（含参数），这里只绑定「对哪一列做、结果叫什么」。修改算子会同步影响所有引用它的步骤。
			</p>
		</DataEditorDialog>
	);
}

function PipelineDetails({ record }: { record: DataPipeline }) {
	const source = useQuery(dataApi.sources.detail.queryOptions(record.sourceId));
	const operatorQuery = useQuery(dataApi.operators.options.queryOptions());
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const steps = record.steps ?? [];
	const labels = outputLabels(record, source.data?.config.fields ?? []);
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
				header={["", "治理算子", "输入", "输出"]}
				rows={steps.map((step, index) => {
					const operator = operatorMap.get(step.operatorId);
					const inPlace = !step.outputs && step.output === step.input;
					const outputs = step.outputs
						? [step.outputs.name, step.outputs.phone]
						: inPlace
							? [labels.get(step.input) ?? step.input]
							: [step.output ?? ""];
					return {
						key: `${index}-${step.operatorId}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<span key="op" className="truncate" title={operator?.name ?? step.operatorId}>
								{operator?.name ?? `已删除的算子（${step.operatorId}）`}
							</span>,
							<span key="in" className="truncate" title={step.input}>
								{labels.get(step.input) ?? step.input}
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
				description="引用治理算子，把原始列标准化为可用于匹配主体和写入档案的字段。"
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
