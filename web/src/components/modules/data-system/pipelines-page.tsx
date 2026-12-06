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

const stepNames = { trim: "去首尾空格", normalize_date: "日期标准化", split_contact: "联系人拆分" };
const typeOptions = [
	{ value: "trim", label: stepNames.trim },
	{ value: "normalize_date", label: stepNames.normalize_date },
	{ value: "split_contact", label: stepNames.split_contact },
] as const;

type StepDraft = {
	op: GovernanceStep["op"];
	input: string;
	output: string;
	name: string;
	phone: string;
	formats: string;
	/** 原地修改:输出与输入同一个字段,不改名 */
	inPlace: boolean;
	/** 本步产出的字段类型 */
	type: ValueType;
	/** 本步产出的字段是否必填 */
	required: boolean;
};

function newStep(): StepDraft {
	return {
		op: "trim",
		input: "",
		output: "",
		name: "",
		phone: "",
		formats: "YYYY-MM-DD",
		inPlace: false,
		type: "text",
		required: false,
	};
}

function dateFormats(step: Extract<GovernanceStep, { op: "normalize_date" }>) {
	return step.params?.formats?.length ? step.params.formats : ["YYYY-MM-DD"];
}

function stepDraft(step: GovernanceStep, outputs: GovernanceOutput[]): StepDraft {
	if (step.op === "split_contact") {
		const name = step.outputs.name;
		return {
			...newStep(),
			...step,
			...step.outputs,
			type: outputs.find((field) => field.key === name)?.type ?? "text",
			required: outputs.find((field) => field.key === name)?.required ?? false,
		};
	}
	const draft: StepDraft = {
		...newStep(),
		...step,
		formats: step.op === "normalize_date" ? dateFormats(step).join("，") : "",
		type: outputs.find((field) => field.key === step.output)?.type ?? "text",
		required: outputs.find((field) => field.key === step.output)?.required ?? false,
	};
	// 输出与输入同名的,就是「原地修改」——载入时还原这个状态。
	if (draft.output && draft.output === draft.input) draft.inPlace = true;
	return draft;
}

/** 一步产出的业务键:原地修改时就是输入键,拆分则产出两个。 */
function stepOutputKeys(step: StepDraft) {
	if (step.op === "split_contact") return [step.name.trim(), step.phone.trim()];
	return [step.inPlace ? step.input.trim() : step.output.trim()];
}

/**
 * 某一步可用的输入项:**显示名给人看,业务键给程序用**。
 *
 * 源字段的显示名是 Excel 表头;前面步骤的产出沿用它输入的名字
 * (拆分则拆成「…·姓名」「…·手机号」)。重名的显示名补上业务键,免得两个选项看着一样。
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
		if (step.op === "split_contact") {
			add(step.name.trim(), `${inputLabel}·姓名`);
			add(step.phone.trim(), `${inputLabel}·手机号`);
		} else if (!step.inPlace) {
			// 原地修改不产出新键,输入键本来就能选。
			add(step.output.trim(), inputLabel);
		}
	}
	return { options, labels };
}

function stepPayload(step: StepDraft): GovernanceStep {
	const input = requiredText(step.input, "步骤输入字段");
	if (step.op === "split_contact") {
		const name = requiredText(step.name, "拆分后的姓名字段");
		const phone = requiredText(step.phone, "拆分后的手机号字段");
		if (name === phone) throw new Error("姓名和手机号要使用不同的输出字段");
		return { op: step.op, input, outputs: { name, phone } };
	}
	const output = step.inPlace ? input : requiredText(step.output, "步骤输出字段");
	if (step.op === "normalize_date") {
		const formats = step.formats
			.split(/[,，]/)
			.map((format) => format.trim())
			.filter(Boolean);
		if (!formats.length) throw new Error("请填写日期输入格式");
		return { op: step.op, input, output, params: { formats } };
	}
	return { op: step.op, input, output };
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
				step.op === "split_contact" ? [step.outputs.name, step.outputs.phone] : [step.output],
			),
		);
		return (initial?.output.fields ?? []).filter((field) => !produced.has(field.key));
	});
	const sourceQuery = useQuery(dataApi.sources.options.queryOptions());
	const sources = sourceQuery.data ?? [];
	const source = sources.find((item) => item.id === basics.sourceId);
	const sourceOptions = sources
		.filter((item) => basics.status === 0 || item.status === 1 || item.id === basics.sourceId)
		.map((item) => ({ value: item.id, label: item.name }));
	const sourceFields = source?.config.fields ?? [];
	const rawKeys = sourceFields.map((field) => field.key);

	function savePipeline() {
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		const available = new Set(rawKeys);
		const payloadSteps = steps.map(({ data }) => {
			const step = stepPayload(data);
			if (!available.has(step.input)) throw new Error(`找不到步骤输入字段「${step.input}」`);
			for (const key of stepOutputKeys(data)) available.add(key);
			return step;
		});
		// 输出字段由治理步骤产出:一步可能产出多个(联系人拆分)。
		const fields: GovernanceOutput[] = [];
		const seen = new Set<string>();
		for (const { data } of steps) {
			for (const key of stepOutputKeys(data)) {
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
			description="治理步骤按顺序执行，每一步产出的字段都可被映射规则引用。"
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
				template="grid-cols-[6.5rem_minmax(0,1fr)_minmax(0,1.5fr)_4.5rem_minmax(0,1fr)_3rem_4.5rem]"
				header={["操作", "输入字段", "输出字段", "类型", "日期格式", "必填"]}
				rows={steps}
				create={newStep}
				onChange={setSteps}
				ordered
				render={(step, set, id) => {
					const { options } = inputOptions(steps, sourceFields, id);
					return [
						<RuleSelect
							key="op"
							label="治理操作"
							value={step.op}
							options={typeOptions}
							onChange={(op) => {
								if (op) set({ ...step, op, type: op === "normalize_date" ? "date" : "text" });
							}}
						/>,
						<RuleSelect
							key="in"
							label="输入字段"
							value={step.input}
							options={options}
							onChange={(input) => set({ ...step, input })}
						/>,
						step.op === "split_contact" ? (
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
						step.op === "normalize_date" ? (
							<Input
								key="fmt"
								aria-label="日期格式"
								value={step.formats}
								placeholder="DD/MM/YYYY，YYYY-MM-DD"
								onChange={(event) => set({ ...step, formats: event.target.value })}
							/>
						) : (
							<span key="fmt" className="text-xs text-muted-foreground">
								—
							</span>
						),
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
				「日期格式」只在日期标准化步骤用：填 Excel 里日期的写法（如 DD/MM/YYYY），多个格式用逗号隔开，按先后顺序尝试。
			</p>
		</DataEditorDialog>
	);
}

function PipelineDetails({ record }: { record: DataPipeline }) {
	const source = useQuery(dataApi.sources.detail.queryOptions(record.sourceId));
	const steps = record.steps ?? [];
	const labels = outputLabels(record, source.data?.config.fields ?? []);
	const stepsWithLabels = steps.map((step) => ({ step, inputLabel: labels.get(step.input) ?? step.input }));
	return (
		<div className="space-y-4">
			<div>
				<DetailRow label="数据源">{source.data?.name ?? record.sourceId}</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
			</div>
			<DetailTable
				title="治理步骤（按执行顺序）"
				count={steps.length}
				template="grid-cols-[2rem_6rem_minmax(0,1fr)_minmax(0,1.3fr)_minmax(0,8rem)]"
				header={["", "操作", "输入", "输出", "日期格式"]}
				rows={stepsWithLabels.map(({ step, inputLabel }, index) => {
					const inPlace = step.op !== "split_contact" && step.output === step.input;
					const outputs =
						step.op === "split_contact"
							? [step.outputs.name, step.outputs.phone]
							: inPlace
								? [inputLabel]
								: [step.output];
					return {
						key: `${index}-${step.op}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<span key="op">{stepNames[step.op]}</span>,
							<span key="in" className="truncate" title={step.input}>
								{inputLabel}
							</span>,
							<span key="out" className="truncate font-mono text-xs" title={outputs.join("、")}>
								{outputs.join("、")}
							</span>,
							<span key="p" className="truncate text-xs text-muted-foreground">
								{step.op === "normalize_date" ? dateFormats(step).join("、") : "—"}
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
				description="将原始列标准化为可用于匹配主体和写入档案的字段。"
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
