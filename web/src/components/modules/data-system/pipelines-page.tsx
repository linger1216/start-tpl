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
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	keyOptions,
	RuleGrid,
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
};

function newStep(): StepDraft {
	return { op: "trim", input: "", output: "", name: "", phone: "", formats: "YYYY-MM-DD" };
}

function dateFormats(step: Extract<GovernanceStep, { op: "normalize_date" }>) {
	return step.params?.formats?.length ? step.params.formats : ["YYYY-MM-DD"];
}

function stepDraft(step: GovernanceStep): StepDraft {
	if (step.op === "split_contact") return { ...newStep(), ...step, ...step.outputs };
	return { ...newStep(), ...step, formats: step.op === "normalize_date" ? dateFormats(step).join("，") : "" };
}

function stepPayload(step: StepDraft): GovernanceStep {
	const input = requiredText(step.input, "步骤输入字段");
	if (step.op === "split_contact") {
		const name = requiredText(step.name, "拆分后的姓名字段");
		const phone = requiredText(step.phone, "拆分后的手机号字段");
		if (name === phone) throw new Error("姓名和手机号要使用不同的输出字段");
		return { op: step.op, input, outputs: { name, phone } };
	}
	const output = requiredText(step.output, "步骤输出字段");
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

const emptyOutput = (): GovernanceOutput => ({ key: "", type: "text" });

function PipelineEditor({ initial, onSave, ...dialog }: DataEditorProps<DataPipeline, DataPipelineInput>) {
	const [basics, setBasics] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
		sourceId: initial?.sourceId ?? "",
	}));
	const [steps, setSteps] = useState(() => (initial?.steps ?? []).map((step) => ruleRow(stepDraft(step))));
	const [outputs, setOutputs] = useState(() => (initial?.output.fields ?? [emptyOutput()]).map(ruleRow));
	const sourceQuery = useQuery(dataApi.sources.options.queryOptions());
	const sources = sourceQuery.data ?? [];
	const source = sources.find((item) => item.id === basics.sourceId);
	const sourceOptions = sources
		.filter((item) => basics.status === 0 || item.status === 1 || item.id === basics.sourceId)
		.map((item) => ({ value: item.id, label: item.name }));
	const rawKeys = source?.config.fields.map((field) => field.key) ?? [];
	const rawOptions = keyOptions(rawKeys);

	function savePipeline() {
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		const available = new Set(rawKeys);
		const produced = new Set<string>();
		const payloadSteps = steps.map(({ data }) => {
			const step = stepPayload(data);
			if (!available.has(step.input)) throw new Error(`找不到步骤输入字段「${step.input}」`);
			if (step.op === "split_contact") {
				available.add(step.outputs.name);
				available.add(step.outputs.phone);
				produced.add(step.outputs.name);
				produced.add(step.outputs.phone);
			} else {
				available.add(step.output);
				produced.add(step.output);
			}
			return step;
		});
		if (!outputs.length) throw new Error("请定义至少一个输出字段");
		const fields = outputs.map(({ data }) => {
			const key = requiredText(data.key, "输出业务键");
			if (data.fromRaw ? !rawKeys.includes(data.fromRaw) : !produced.has(key)) {
				throw new Error(`输出字段「${key}」要由治理步骤或原始字段提供`);
			}
			return { key, type: data.type, required: data.required, fromRaw: data.fromRaw || undefined };
		});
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
			description="治理步骤按顺序执行。映射规则可以引用下方声明的输出字段。"
			onSubmit={savePipeline}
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
				template="grid-cols-[7.5rem_minmax(0,1fr)_minmax(0,1.5fr)_minmax(0,1.3fr)_4.5rem]"
				header={["操作", "输入字段", "输出字段", "参数"]}
				rows={steps}
				create={newStep}
				onChange={setSteps}
				ordered
				render={(step, set, id) => {
					const earlierKeys = [...rawKeys];
					for (const prior of steps) {
						if (prior.id === id) break;
						if (prior.data.op === "split_contact") earlierKeys.push(prior.data.name.trim(), prior.data.phone.trim());
						else earlierKeys.push(prior.data.output.trim());
					}
					return [
						<RuleSelect
							key="op"
							label="治理操作"
							value={step.op}
							options={typeOptions}
							onChange={(op) => {
								if (op) set({ ...step, op });
							}}
						/>,
						<RuleSelect
							key="in"
							label="输入字段"
							value={step.input}
							options={keyOptions(earlierKeys)}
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
							<Input
								key="out"
								aria-label="输出字段"
								value={step.output}
								placeholder="输出字段"
								onChange={(event) => set({ ...step, output: event.target.value })}
							/>
						),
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
					];
				}}
			/>
			<RuleGrid
				label="治理输出"
				itemLabel="输出字段"
				template="grid-cols-[minmax(0,1fr)_6rem_minmax(0,1fr)_4rem_1.5rem]"
				header={["业务键", "字段类型", "直接取原始列", "必填"]}
				rows={outputs}
				create={emptyOutput}
				onChange={setOutputs}
				render={(field, set) => [
					<Input
						key="k"
						aria-label="输出业务键"
						value={field.key}
						onChange={(event) => set({ ...field, key: event.target.value })}
					/>,
					<RuleSelect
						key="t"
						label="字段类型"
						value={field.type}
						options={valueTypeOptions}
						onChange={(type) => {
							if (type) set({ ...field, type });
						}}
					/>,
					<RuleSelect
						key="raw"
						label="直接取原始列"
						value={field.fromRaw ?? ""}
						options={rawOptions}
						emptyLabel="按业务键取值"
						onChange={(fromRaw) => set({ ...field, fromRaw })}
					/>,
					<Switch
						key="r"
						aria-label="输出字段必填"
						checked={field.required ?? false}
						onCheckedChange={(required) => set({ ...field, required })}
					/>,
				]}
			/>
		</DataEditorDialog>
	);
}

function PipelineDetails({ record }: { record: DataPipeline }) {
	const source = useQuery(dataApi.sources.detail.queryOptions(record.sourceId));
	const steps = record.steps ?? [];
	return (
		<div className="space-y-4">
			<div>
				<DetailRow label="数据源">{source.data?.name ?? record.sourceId}</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
			</div>
			<DetailTable
				title="治理步骤（按执行顺序）"
				count={steps.length}
				template="grid-cols-[2rem_6rem_minmax(0,1.8fr)_minmax(0,8rem)]"
				header={["", "操作", "输入 → 输出", "参数"]}
				rows={steps.map((step, index) => {
					const output = step.op === "split_contact" ? [step.outputs.name, step.outputs.phone].join("、") : step.output;
					return {
						key: `${index}-${step.op}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<span key="op">{stepNames[step.op]}</span>,
							<span key="io" className="truncate font-mono text-xs" title={`${step.input} → ${output}`}>
								{step.input} → {output}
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
				header={[
					"",
					"业务键",
					"类型",
					<span key="r" className="block text-center">
						必填
					</span>,
					"取值来源",
				]}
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
