import { useMutation, useQueries, useQuery } from "@tanstack/react-query";
import {
	ChevronDown,
	ChevronUp,
	Download,
	Eye,
	EyeOff,
	GripVertical,
	Plus,
	Replace,
	Upload,
	Workflow,
	X,
} from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { ArrayCellValue } from "#/components/modules/data-system/array-cell";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { SearchSelect } from "#/components/ui/search-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonList } from "#/components/ui/skeleton";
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
import {
	chainable,
	expandDraft,
	groupSteps,
	inPlaceEnabled,
	newOp,
	newStepDraft,
	normalizeDraft,
	type StepDraft,
	singleInput,
	withOps,
} from "#/lib/data-system/pipeline-steps";
import { newId } from "#/lib/ids";
import { pinyinKey } from "#/lib/pinyin-key";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";
import { BackupExportDialog, BackupImportDialog } from "./backup-dialog";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	outputLabels,
	paramDisplay,
	type RuleRow,
	RuleSelect,
	requiredText,
	ruleRow,
	valueTypeOptions,
} from "./editor-kit";
import { PipelineImportDialog } from "./import-dialog";
import { type DataEditorProps, DataResourcePage, DataStatus } from "./resource-page";

/** 一行里可以引用的输入:源字段表头 + 前面各行产出的显示名。 */
function inputOptions(
	rows: RuleRow<StepDraft>[],
	sourceFields: SourceField[],
	operatorMap: Map<string, OperatorDef>,
	currentIndex: number,
) {
	const seen = new Map<string, string>();
	const options: Array<{ value: string; label: string }> = [];
	const add = (value: string, label: string) => {
		if (!value || seen.has(value)) return;
		const shown = [...seen.values()].includes(label) ? `${label}（${value}）` : label;
		options.push({ value, label: shown });
		seen.set(value, shown);
	};
	for (const field of sourceFields) add(field.key, field.label);
	for (const row of rows.slice(0, currentIndex)) {
		const last = operatorMap.get(row.data.ops[row.data.ops.length - 1]?.operatorId ?? "");
		for (const slot of last?.outputs ?? []) {
			const key = row.data.outputs[slot.key]?.trim();
			if (!key) continue;
			add(key, row.data.names[slot.key]?.trim() || key);
		}
	}
	return { options, labels: seen };
}

/** 这一行会展开成几条扁平步骤(只算已选算子的段)。 */
function expandedCount(draft: StepDraft) {
	return draft.ops.filter((op) => op.operatorId).length;
}

function isJsonArrayText(value: string) {
	const trimmed = value.trim();
	if (!trimmed.startsWith("[")) return false;
	try {
		return Array.isArray(JSON.parse(trimmed));
	} catch {
		return false;
	}
}

/** 把每一行草稿展开成扁平步骤;返回的 starts 记录每行首步的下标。 */
function chainOf(rows: RuleRow<StepDraft>[], operatorMap: Map<string, OperatorDef>) {
	const steps: GovernanceStep[] = [];
	const starts: number[] = [];
	for (const row of rows) {
		starts.push(steps.length);
		steps.push(...expandDraft(normalizeDraft(row.data, operatorMap), operatorMap, row.id));
	}
	return { steps, starts };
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
			<div className="truncate text-xs font-medium" title={fieldKey}>
				{label}
			</div>
			{query.isPending ? (
				<SkeletonList rows={3} avatar={false} />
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
 * 一行治理步骤的效果预览:用该数据源已导入的原始数据跑到这一行结束。
 * 输入列显示这一行进入链之前的原值,输出列显示终值;改配置会自动重算(防抖 400ms)。
 */
function StepPreviewPanel({
	sourceId,
	first,
	target,
	steps,
	sourceFields,
	outputNames,
	operatorMap,
}: {
	sourceId: string;
	first: number;
	target: number;
	/** 到本行为止的扁平步骤 */
	steps: GovernanceStep[];
	sourceFields: SourceField[];
	/** 末算子输出槽 → 用户写的显示名 */
	outputNames: Record<string, string>;
	operatorMap: Map<string, OperatorDef>;
}) {
	const [limit, setLimit] = useState(5);
	const preview = useMutation(previewApi.steps.mutationOptions(sourceId));
	const chain = useMemo(() => {
		try {
			const payload: GovernanceStep[] = [];
			for (let index = 0; index <= target; index += 1) payload.push(steps[index]);
			return { json: JSON.stringify(payload), error: "" };
		} catch (error) {
			return { json: "", error: error instanceof Error ? error.message : String(error) };
		}
	}, [steps, target]);
	// 依赖只放序列化后的链:父组件每次渲染都会新建数组,直接依赖会不停重跑。
	const { mutate } = preview;
	useEffect(() => {
		if (!sourceId || !chain.json) return;
		const timer = setTimeout(() => mutate({ steps: JSON.parse(chain.json), target, first, limit }), 400);
		return () => clearTimeout(timer);
	}, [sourceId, chain.json, target, first, limit, mutate]);

	const originDef = operatorMap.get(steps[first]?.op ?? "");
	const targetDef = operatorMap.get(steps[target]?.op ?? "");
	const originSlots = originDef?.inputs ?? [];
	const outputSlots = targetDef?.outputs ?? [];
	const headerName = (slot: { key: string; label: string }, kind: "in" | "out") => {
		if (kind === "out") return outputNames[slot.key]?.trim() || slot.label;
		const bound = steps[first]?.in?.[slot.key];
		return sourceFields.find((field) => field.key === bound)?.label || bound || slot.label;
	};
	const template = `1.75rem repeat(${originSlots.length}, minmax(0,1fr)) repeat(${outputSlots.length}, minmax(0,1fr))`;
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
					<p className="text-xs text-destructive">补齐这一行的字段与输出后可预览：{chain.error}</p>
				) : !sourceId ? (
					<p className="text-xs text-muted-foreground">先选择数据源，预览会用它的原始数据计算。</p>
				) : preview.isError ? (
					<p className="text-xs text-destructive">{toApiError(preview.error).message}</p>
				) : rows.length === 0 && preview.isPending ? (
					<SkeletonList rows={3} avatar={false} />
				) : rows.length === 0 ? (
					<p className="text-xs text-muted-foreground">该数据源还没有导入原始数据，请先到「原始数据」页导入 Excel。</p>
				) : (
					<div className="grid gap-1">
						<div
							className="grid items-center gap-2 text-xs font-medium tracking-[0.05em] text-muted-foreground"
							style={{ gridTemplateColumns: template }}
						>
							<span />
							{originSlots.map((slot) => (
								<span key={slot.key} className="truncate" title="进入本行前的原值">
									{headerName(slot, "in")}
								</span>
							))}
							{outputSlots.map((slot) => (
								<span key={slot.key} className="truncate" title="治理后的值">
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
								{originSlots.map((slot) => (
									<span
										key={slot.key}
										className="min-w-0 truncate text-muted-foreground"
										title={row.origin?.[slot.key] ?? row.inputs[slot.key]}
									>
										{row.origin?.[slot.key] ?? row.inputs[slot.key] ?? ""}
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
										style={{ gridColumn: `span ${1 + originSlots.length + outputSlots.length}` }}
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

function PipelineEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataPipeline, DataPipelineInput>) {
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	const operators = operatorQuery.data ?? [];
	const operatorMap = useMemo(() => new Map(operators.map((item) => [item.id, item])), [operators]);
	const [basics, setBasics] = useState(() => ({
		name: initial?.name ?? "",
		share: initial?.share ?? 1,
		status: initial?.status ?? 1,
		sourceId: initial?.sourceId ?? "",
	}));
	const [steps, setSteps] = useState<RuleRow<StepDraft>[]>(() => (initial ? [] : [ruleRow(newStepDraft())]));
	// 编辑态要等算子目录到齐才能把扁平步骤还原成「源字段 + 算子链」。
	const seeded = useRef(false);
	useEffect(() => {
		if (seeded.current || !operatorQuery.data) return;
		seeded.current = true;
		if (initial) {
			const drafts = groupSteps(initial.steps ?? [], operatorMap, initial.fields ?? []);
			setSteps((drafts.length ? drafts : [newStepDraft()]).map(ruleRow));
		}
	}, [operatorQuery.data, operatorMap, initial]);
	/**
	 * 旧配置里「直接取原始列」的输出不是任何一步的产出,编辑时原样带回去,
	 * 否则一保存就被步骤产出的字段覆盖掉了。
	 */
	const [carriedOutputs] = useState<GovernanceOutput[]>(() => {
		const produced = new Set((initial?.steps ?? []).flatMap((step) => Object.values(step.out ?? {})));
		return (initial?.fields ?? []).filter((field) => !produced.has(field.key));
	});
	const sourceQuery = useQuery(dataApi.sources.options.queryOptions());
	const sources = sourceQuery.data ?? [];
	const source = sources.find((item) => item.id === basics.sourceId);
	const sourceOptions = sources
		.filter((item) => basics.status === 0 || item.status === 1 || item.id === basics.sourceId)
		.map((item) => ({ value: item.id, label: item.name }));
	const operatorOptions = operators.map((item) => ({ value: item.id, label: item.name }));
	const sourceFields = source?.config.fields ?? [];
	const rawKeys = new Set(sourceFields.map((field) => field.key));
	// 选算子时要知道源字段是不是数组:取几条真实值判断,数组字段的输出类型自动预填 array。
	const fieldSampleQueries = useQueries({
		queries: sourceFields.map((field) => ({
			...previewApi.fieldValues.queryOptions(basics.sourceId, field.key, 5),
			enabled: Boolean(basics.sourceId),
		})),
	});
	const arrayFields = new Set<string>();
	sourceFields.forEach((field, index) => {
		const values = fieldSampleQueries[index]?.data?.values ?? [];
		if (values.some(isJsonArrayText)) arrayFields.add(field.key);
	});
	const arrayFieldsKey = Array.from(arrayFields).sort().join("|");
	// 采样回来后,没手改过类型的数组字段行自动预填成 array。
	// biome-ignore lint/correctness/useExhaustiveDependencies: 只按数组字段集合变化触发
	useEffect(() => {
		setSteps((previous) => {
			let changed = false;
			const next = previous.map((row) => {
				const draft = row.data;
				if (draft.typeEdited || draft.type === "array" || !arrayFields.has(draft.field)) return row;
				changed = true;
				return { ...row, data: { ...draft, type: "array" as const } };
			});
			return changed ? next : previous;
		});
	}, [arrayFieldsKey]);

	/** 选数据源:补默认名称,新建时把源字段铺成步骤行(数据流程页断点预填也走这里)。 */
	function pickSource(sourceId: string) {
		const pickedSource = sources.find((item) => item.id === sourceId);
		setBasics((previous) => {
			// 用户没写过名称时,用「数据源名-治理」兜底,省得每次手打。
			const autoName = !initial && !previous.name.trim() && pickedSource ? `${pickedSource.name}-治理` : previous.name;
			return { ...previous, sourceId, name: autoName };
		});
		if (!initial && pickedSource?.config.fields.length) {
			setSteps(pickedSource.config.fields.map((field) => ruleRow({ ...newStepDraft(), field: field.key })));
		}
	}

	// 从数据流程页「未配置」点进来:源列表到齐后自动填好。
	const prefilled = useRef(false);
	// biome-ignore lint/correctness/useExhaustiveDependencies: 只在源列表到齐后填一次,prefilled 已经防重
	useEffect(() => {
		if (!prefill || initial || prefilled.current || !sourceQuery.data) return;
		prefilled.current = true;
		if (sourceQuery.data.some((item) => item.id === prefill)) pickSource(prefill);
	}, [prefill, initial, sourceQuery.data]);

	function savePipeline() {
		if (operatorQuery.isPending) throw new Error("正在读取算子目录，请稍候");
		if (operatorQuery.isError) throw new Error("算子目录读取失败，请稍后重试");
		const name = requiredText(basics.name, "名称");
		if (!basics.sourceId) throw new Error("请选择数据源");
		if (!steps.length) throw new Error("请至少添加一个治理步骤");
		const available = new Set(rawKeys);
		const payloadSteps: GovernanceStep[] = [];
		steps.forEach(({ data }, index) => {
			const draft = normalizeDraft(data, operatorMap);
			const expanded = expandDraft(draft, operatorMap, newId());
			if (!expanded.length) throw new Error(`第 ${index + 1} 步还没有选择算子`);
			for (const step of expanded) {
				for (const slot of Object.keys(step.in)) {
					const key = step.in[slot].trim();
					if (!key) throw new Error(`第 ${index + 1} 步请补齐算子的输入字段`);
					// 上游步骤改过产出名时,这里是最常见的失效点,错误里带上步骤序号更好找。
					if (!available.has(key)) throw new Error(`第 ${index + 1} 步找不到输入字段「${key}」,请重新选一次源字段`);
					step.in[slot] = key;
				}
				const keys = Object.values(step.out);
				if (keys.some((key) => !key.trim())) throw new Error(`第 ${index + 1} 步请填写输出业务键`);
				for (const key of keys) available.add(key);
				payloadSteps.push(step);
			}
			if (!inPlaceEnabled(draft, operatorMap)) {
				const last = operatorMap.get(draft.ops.filter((op) => op.operatorId).at(-1)?.operatorId ?? "");
				const slots = last?.outputs ?? [];
				const selected = slots.length > 1 ? slots.filter((slot) => draft.names[slot.key] !== undefined) : slots;
				if (!selected.length) throw new Error(`第 ${index + 1} 步请至少添加一个输出字段`);
				for (const slot of selected) {
					if (!draft.outputs[slot.key]?.trim()) throw new Error(`第 ${index + 1} 步请填写输出业务键`);
				}
			}
		});
		// 输出字段由每行末算子的槽位产出。
		const fields: GovernanceOutput[] = [];
		const seen = new Set<string>();
		steps.forEach(({ data }, index) => {
			// 原地修改生效时,输出的业务键就是源字段键,得按规范化的草稿取。
			const draft = normalizeDraft(data, operatorMap);
			const last = operatorMap.get(draft.ops[draft.ops.length - 1]?.operatorId ?? "");
			for (const slot of last?.outputs ?? []) {
				const key = draft.outputs[slot.key]?.trim();
				if (!key) continue;
				if (seen.has(key)) throw new Error(`第 ${index + 1} 步的输出业务键「${key}」重复`);
				seen.add(key);
				// 原地修改沿用源字段的显示名;新字段用用户写的显示名。label 落库后,
				// 自动建档的档案字段才能显示显示名,而不是业务键。
				const typed = inPlaceEnabled(draft, operatorMap) ? "" : (draft.names[slot.key]?.trim() ?? "");
				const label = typed || sourceFields.find((field) => field.key === draft.field)?.label || "";
				fields.push({ key, type: draft.type, ...(label ? { label } : {}) });
			}
		});
		for (const field of carriedOutputs) {
			if (seen.has(field.key)) continue;
			seen.add(field.key);
			fields.push(field);
		}
		if (!fields.length) throw new Error("请至少添加一个治理步骤");
		onSave({ ...basics, name, steps: payloadSteps, fields });
	}

	const chain = useMemo(() => chainOf(steps, operatorMap), [steps, operatorMap]);

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据治理" : "新建数据治理"}
			description="一行治理一个源字段:先选源字段，再按顺序选算子（可拖拽把手调次序）。默认原地修改，改成新字段时填显示名，会自动转成拼音业务键。"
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
					onValueChange={pickSource}
				/>
				{sourceQuery.isError ? <Alert variant="danger">{toApiError(sourceQuery.error).message}</Alert> : null}
			</DetailRow>
			{operatorQuery.isError ? (
				<Alert variant="danger">算子目录读取失败：{toApiError(operatorQuery.error).message}</Alert>
			) : null}

			<section className="space-y-2">
				<div className="flex items-center justify-between gap-2">
					<h3 className="text-sm font-medium">治理步骤</h3>
					<ActionButton onClick={() => setSteps([...steps, ruleRow(newStepDraft())])}>新增步骤</ActionButton>
				</div>
				{operatorQuery.isPending && initial && steps.length === 0 ? <SkeletonList rows={3} avatar={false} /> : null}
				<div className="space-y-2">
					{steps.map((row, index) => (
						<StepCard
							key={row.id}
							index={index}
							total={steps.length}
							draft={row.data}
							operatorMap={operatorMap}
							operatorOptions={operatorOptions}
							inputChoices={inputOptions(steps, sourceFields, operatorMap, index)}
							sourceId={basics.sourceId}
							rawKeys={rawKeys}
							arrayFields={arrayFields}
							chainSteps={chain.steps}
							first={chain.starts[index] ?? 0}
							sourceFields={sourceFields}
							set={(next) => setSteps(steps.map((item) => (item.id === row.id ? { ...item, data: next } : item)))}
							onMove={(direction) => {
								const destination = index + direction;
								if (destination < 0 || destination >= steps.length) return;
								const next = [...steps];
								[next[index], next[destination]] = [next[destination], next[index]];
								setSteps(next);
							}}
							onRemove={() => setSteps(steps.filter((item) => item.id !== row.id))}
						/>
					))}
				</div>
			</section>
			<p className="text-xs text-muted-foreground">
				每一行以源字段为起点；单进单出的算子可以继续串联，多输出算子（如地址标准化）只能放在这一行最后。参数留空就用算子默认值。
			</p>
		</DataEditorDialog>
	);
}

/** 类型选择:固定几档,铺成小胶囊比下拉省事,一眼能扫到当前选的是哪个。 */
function TypePills({
	value,
	onChange,
	label,
}: {
	value: ValueType;
	onChange: (value: ValueType) => void;
	label: string;
}) {
	return (
		<fieldset className="flex items-center gap-1">
			<legend className="sr-only">{label}</legend>
			{valueTypeOptions.map((option) => (
				<button
					key={option.value}
					type="button"
					aria-pressed={value === option.value}
					onClick={() => onChange(option.value)}
					className={cn(
						"h-6 rounded-full border px-2 text-xs transition-colors duration-150 ease-brand outline-none",
						"focus-visible:ring-[2px] focus-visible:ring-ring/40",
						value === option.value
							? "border-primary bg-primary font-medium text-primary-foreground"
							: "border-border text-muted-foreground hover:border-primary/40 hover:text-foreground",
					)}
				>
					{option.label}
				</button>
			))}
		</fieldset>
	);
}

/** 一行治理步骤的卡片:头部源字段,中间算子链,底部输出。 */
function StepCard({
	index,
	total,
	draft,
	operatorMap,
	operatorOptions,
	inputChoices,
	sourceId,
	rawKeys,
	arrayFields,
	chainSteps,
	first,
	sourceFields,
	set,
	onMove,
	onRemove,
}: {
	index: number;
	total: number;
	draft: StepDraft;
	operatorMap: Map<string, OperatorDef>;
	operatorOptions: Array<{ value: string; label: string }>;
	inputChoices: { options: Array<{ value: string; label: string }>; labels: Map<string, string> };
	sourceId: string;
	rawKeys: Set<string>;
	arrayFields: Set<string>;
	chainSteps: GovernanceStep[];
	first: number;
	sourceFields: SourceField[];
	set: (next: StepDraft) => void;
	onMove: (direction: -1 | 1) => void;
	onRemove: () => void;
}) {
	const defs = draft.ops.map((op) => operatorMap.get(op.operatorId));
	const allChainable = defs.length > 0 && defs.every((def) => chainable(def));
	const lastDef = defs[defs.length - 1];
	const canAppend = Boolean(lastDef && chainable(lastDef));
	const multiOutput = Boolean(lastDef && lastDef.outputs.length > 1);
	const selectedOutputs = lastDef
		? multiOutput
			? lastDef.outputs.filter((slot) => draft.names[slot.key] !== undefined)
			: lastDef.outputs
		: [];
	const remainingOutputs = multiOutput
		? (lastDef?.outputs ?? []).filter((slot) => draft.names[slot.key] === undefined)
		: [];
	const fieldLabel = inputChoices.labels.get(draft.field) ?? draft.field;
	const inPlace = inPlaceEnabled(draft, operatorMap);
	const [dragPos, setDragPos] = useState<number | null>(null);
	const [overPos, setOverPos] = useState<number | null>(null);

	function autoOutputType(field: string, operatorId: string) {
		if (arrayFields.has(field)) return "array" as const;
		return (operatorMap.get(operatorId)?.type ?? "text") as StepDraft["type"];
	}

	function changeOperator(position: number, operatorId: string) {
		const ops = draft.ops.map((op, cursor) => (cursor === position ? { ...op, operatorId } : op));
		const next = withOps(draft, operatorMap, ops);
		const lastOp = ops[ops.length - 1]?.operatorId ?? "";
		set(draft.typeEdited ? next : { ...next, type: autoOutputType(draft.field, lastOp) });
	}

	function addOutput(slot: OperatorDef["outputs"][number]) {
		const label = slot.label;
		const key = pinyinKey(label) || slot.key;
		set({
			...draft,
			names: { ...draft.names, [slot.key]: label },
			outputs: { ...draft.outputs, [slot.key]: key },
		});
	}

	function removeOutput(slotKey: string) {
		const outputs = { ...draft.outputs };
		const names = { ...draft.names };
		delete outputs[slotKey];
		delete names[slotKey];
		set({ ...draft, outputs, names });
	}

	function moveOperator(from: number, to: number) {
		if (from === to) return;
		const ops = [...draft.ops];
		const [item] = ops.splice(from, 1);
		ops.splice(to, 0, item);
		set(withOps(draft, operatorMap, ops));
	}

	return (
		<div className="rounded-xl border border-border bg-card p-2.5">
			<div className="flex items-center gap-1.5">
				<span className="w-3.5 shrink-0 text-right text-xs tabular-nums text-muted-foreground">{index + 1}</span>
				<div className="flex w-44 min-w-0 items-center gap-0.5">
					<RuleSelect
						label={`步骤 ${index + 1} 的源字段`}
						value={draft.field}
						options={inputChoices.options}
						emptyLabel="请选择源字段"
						onChange={(field) => {
							const next = normalizeDraft({ ...draft, field }, operatorMap);
							const lastOp = draft.ops[draft.ops.length - 1]?.operatorId ?? "";
							set(draft.typeEdited ? next : { ...next, type: autoOutputType(field, lastOp) });
						}}
					/>
					{sourceId && rawKeys.has(draft.field) ? (
						<FieldValuePopover sourceId={sourceId} fieldKey={draft.field} label={fieldLabel} />
					) : null}
				</div>
				<div className="ml-auto flex items-center gap-0.5">
					<ActionIconButton
						label={draft.open ? `收起步骤 ${index + 1} 的预览` : `预览步骤 ${index + 1} 的效果`}
						disabled={!draft.field}
						onClick={() => set({ ...draft, open: !draft.open })}
					>
						{draft.open ? <EyeOff className="size-3.5" /> : <Eye className="size-3.5" />}
					</ActionIconButton>
					<ActionIconButton label="上移这一步" disabled={index === 0} onClick={() => onMove(-1)}>
						<ChevronUp className="size-3.5" />
					</ActionIconButton>
					<ActionIconButton label="下移这一步" disabled={index === total - 1} onClick={() => onMove(1)}>
						<ChevronDown className="size-3.5" />
					</ActionIconButton>
					<ActionIconButton label="移除这一步" tone="danger" onClick={onRemove}>
						<X className="size-3.5" />
					</ActionIconButton>
				</div>
			</div>

			<div className="mt-1.5 space-y-0.5 pl-[1.125rem]">
				{draft.ops.map((op, position) => {
					const def = operatorMap.get(op.operatorId);
					return (
						<div key={op.id}>
							{/* biome-ignore lint/a11y/noStaticElementInteractions: 行只承载拖放(HTML5 DnD),可操作的是把手与各输入框 */}
							<div
								onDragOver={(event) => {
									event.preventDefault();
									setOverPos(position);
								}}
								onDrop={(event) => {
									event.preventDefault();
									if (dragPos !== null) moveOperator(dragPos, position);
									setDragPos(null);
									setOverPos(null);
								}}
								className={cn(
									"flex items-center gap-1 rounded-sm px-0.5",
									dragPos === position && "opacity-45",
									overPos === position &&
										dragPos !== null &&
										dragPos !== position &&
										"bg-primary/10 ring-1 ring-primary/40",
								)}
							>
								{/* biome-ignore lint/a11y/noStaticElementInteractions: 把手只承载 HTML5 拖放,没有点击语义 */}
								<span
									draggable
									onDragStart={() => setDragPos(position)}
									onDragEnd={() => {
										setDragPos(null);
										setOverPos(null);
									}}
									title="拖拽改变执行次序"
									className={cn(
										"flex size-3.5 shrink-0 items-center justify-center",
										draft.ops.length > 1 ? "cursor-grab active:cursor-grabbing" : "cursor-default opacity-30",
									)}
								>
									<GripVertical aria-hidden="true" className="size-3.5 text-muted-foreground/50" />
								</span>
								<span className="w-3 shrink-0 text-right text-xs tabular-nums text-muted-foreground">
									{position + 1}
								</span>
								<div className="min-w-0 flex-1">
									<SearchSelect
										label={`步骤 ${index + 1} 的算子 ${position + 1}`}
										value={op.operatorId || undefined}
										options={
											position > 0
												? operatorOptions.filter((option) => singleInput(operatorMap.get(option.value)))
												: operatorOptions
										}
										placeholder="请选择算子"
										onValueChange={(operatorId) => changeOperator(position, operatorId)}
									/>
								</div>
								<ActionIconButton
									label="上移这个算子"
									disabled={position === 0}
									onClick={() => moveOperator(position, position - 1)}
								>
									<ChevronUp className="size-3" />
								</ActionIconButton>
								<ActionIconButton
									label="下移这个算子"
									disabled={position === draft.ops.length - 1}
									onClick={() => moveOperator(position, position + 1)}
								>
									<ChevronDown className="size-3" />
								</ActionIconButton>
								<ActionIconButton
									label="移除这个算子"
									disabled={draft.ops.length === 1}
									tone="danger"
									onClick={() =>
										set(
											withOps(
												draft,
												operatorMap,
												draft.ops.filter((item) => item.id !== op.id),
											),
										)
									}
								>
									<X className="size-3" />
								</ActionIconButton>
							</div>
							{(def?.params ?? []).map((param) => {
								const setParam = (target: typeof param, value: string) =>
									set({
										...draft,
										ops: draft.ops.map((item) =>
											item.id === op.id ? { ...item, params: { ...item.params, [target.key]: value } } : item,
										),
									});
								return (
									<div key={param.key} className="flex items-center gap-1 pl-9">
										<span
											className="w-14 shrink-0 truncate text-right text-xs text-muted-foreground"
											title={param.hint || param.label}
										>
											{param.label}
										</span>
										{param.options?.length ? (
											<Select
												value={op.params[param.key] || param.default || null}
												onValueChange={(value) => setParam(param, value === "auto" ? "" : (value ?? ""))}
											>
												<SelectTrigger
													aria-label={`步骤 ${index + 1} 的算子 ${position + 1} 参数·${param.label}`}
													title={param.hint}
													className="h-7 min-w-0 flex-1 text-xs"
												>
													<SelectValue placeholder="自动识别" />
												</SelectTrigger>
												<SelectContent>
													{param.default ? null : <SelectItem value="auto">自动识别</SelectItem>}
													{param.options.map((option) => (
														<SelectItem key={option} value={option}>
															{option}
														</SelectItem>
													))}
												</SelectContent>
											</Select>
										) : (
											<Input
												aria-label={`步骤 ${index + 1} 的算子 ${position + 1} 参数·${param.label}`}
												className="h-7 min-w-0 flex-1 font-mono text-xs"
												placeholder={`默认 ${paramDisplay(param.default)}`}
												title={param.hint}
												value={op.params[param.key] ?? ""}
												onChange={(event) => setParam(param, event.target.value)}
											/>
										)}
									</div>
								);
							})}
						</div>
					);
				})}
				<div className="flex items-center gap-1 pl-4">
					<ActionIconButton
						label="在这一行追加算子"
						disabled={!canAppend}
						onClick={() => set(withOps(draft, operatorMap, [...draft.ops, newOp()]))}
					>
						<Plus className="size-3.5" />
					</ActionIconButton>
					{canAppend ? null : (
						<span className="text-xs text-muted-foreground">
							{lastDef && lastDef.outputs.length > 1 ? "多输出算子只能作为这一行的最后一步" : "多输入算子只能单独一行"}
						</span>
					)}
				</div>
			</div>

			{lastDef ? (
				<div className="mt-1.5 flex flex-wrap items-center gap-2 border-t border-border/60 pl-[1.125rem] pt-1.5">
					{/* 原地修改做成整块的开关:开着时整段输出收敛成一句话,名字与键都不用填。 */}
					<button
						type="button"
						aria-pressed={inPlace}
						aria-label={`步骤 ${index + 1} 原地修改`}
						title={inPlace ? "取消原地修改,改为产出新字段" : "原地修改:结果写回源字段"}
						disabled={!allChainable || !draft.field}
						onClick={() => {
							// 关掉原地修改时,输出业务键得让位给用户填的显示名,否则会留着源字段键。
							if (inPlace) {
								const outputs = Object.fromEntries(Object.keys(draft.outputs).map((slot) => [slot, ""]));
								set({ ...draft, inPlace: false, outputs });
								return;
							}
							set(normalizeDraft({ ...draft, inPlace: true }, operatorMap));
						}}
						className={cn(
							"inline-flex h-7 items-center gap-1 rounded-full border px-2.5 text-xs transition-colors duration-150 ease-brand outline-none",
							"focus-visible:ring-[2px] focus-visible:ring-ring/40 disabled:pointer-events-none disabled:opacity-40",
							inPlace
								? "border-primary bg-primary font-medium text-primary-foreground"
								: "border-border text-muted-foreground hover:border-primary/40 hover:text-foreground",
						)}
					>
						<Replace className="size-3.5" />
						原地修改
					</button>

					{inPlace ? (
						<span className="min-w-0 truncate text-xs text-muted-foreground">
							结果写回 <span className="text-foreground">{fieldLabel}</span>
						</span>
					) : (
						<>
							{selectedOutputs.map((slot) => (
								<span key={slot.key} className="flex min-w-0 items-center gap-1">
									{multiOutput ? <span className="shrink-0 text-xs text-muted-foreground">{slot.label}</span> : null}
									<Input
										aria-label={`步骤 ${index + 1} 输出·${slot.label}的显示名`}
										className="h-7 w-32 min-w-0 text-xs"
										placeholder="显示名"
										value={draft.names[slot.key] ?? ""}
										onChange={(event) => {
											const label = event.target.value;
											const generated = pinyinKey(label);
											const previousKey = pinyinKey(draft.names[slot.key] ?? "") || slot.key;
											const key = draft.outputs[slot.key] ?? "";
											const outputs =
												!key || key === previousKey ? { ...draft.outputs, [slot.key]: generated } : draft.outputs;
											set({ ...draft, names: { ...draft.names, [slot.key]: label }, outputs });
										}}
									/>
									<Input
										aria-label={`步骤 ${index + 1} 输出·${slot.label}的业务键`}
										className="h-7 w-36 min-w-0 font-mono text-xs"
										placeholder="业务键"
										value={draft.outputs[slot.key] ?? ""}
										onChange={(event) =>
											set({ ...draft, outputs: { ...draft.outputs, [slot.key]: event.target.value } })
										}
									/>
									{multiOutput ? (
										<ActionIconButton
											label={`移除输出·${slot.label}`}
											tone="danger"
											onClick={() => removeOutput(slot.key)}
										>
											<X className="size-3" />
										</ActionIconButton>
									) : null}
								</span>
							))}
							{remainingOutputs.length ? (
								<SearchSelect
									label={`步骤 ${index + 1} 添加输出字段`}
									value={undefined}
									options={remainingOutputs.map((slot) => ({ value: slot.key, label: slot.label }))}
									placeholder="添加输出字段"
									onValueChange={(key) => {
										const slot = remainingOutputs.find((item) => item.key === key);
										if (slot) addOutput(slot);
									}}
								/>
							) : null}
						</>
					)}
					<TypePills
						value={draft.type}
						label={`步骤 ${index + 1} 的输出类型`}
						onChange={(type) => set({ ...draft, type, typeEdited: true })}
					/>
				</div>
			) : null}

			{draft.open && expandedCount(draft) > 0 ? (
				<div className="mt-2">
					<StepPreviewPanel
						sourceId={sourceId}
						first={first}
						target={first + expandedCount(draft) - 1}
						steps={chainSteps}
						sourceFields={sourceFields}
						outputNames={draft.names}
						operatorMap={operatorMap}
					/>
				</div>
			) : null}
		</div>
	);
}

function PipelineDetails({ record }: { record: DataPipeline }) {
	const source = useQuery(dataApi.sources.detail.queryOptions(record.sourceId));
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const steps = record.steps ?? [];
	const labels = outputLabels(record, source.data?.config.fields ?? [], operatorMap);
	const rowsPreview = useQuery(previewApi.pipelineRows.queryOptions(record.id, 10));
	const previewFields = rowsPreview.data?.fields ?? record.fields;
	const previewRows = rowsPreview.data?.rows ?? [];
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
					const operator = operatorMap.get(step.op);
					const inputs = operator
						? operator.inputs.map((slot) => step.in?.[slot.key]).filter(Boolean)
						: Object.values(step.in ?? {});
					const outputs = operator
						? operator.outputs.map((slot) => step.out?.[slot.key]).filter(Boolean)
						: Object.values(step.out ?? {});
					const continued = index > 0 && Boolean(step.group) && steps[index - 1].group === step.group;
					return {
						key: `${index}-${step.op}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<div key="op" className="min-w-0">
								<span className="block truncate" title={operator?.name ?? step.op}>
									{continued ? <span className="mr-1 text-muted-foreground">↳</span> : null}
									{operator?.name ?? `已移除的算子（${step.op}）`}
								</span>
								{operator?.params?.length ? (
									<span className="block truncate font-mono text-xs text-muted-foreground">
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
									<span key={key} className="block truncate" title={key}>
										{labels.get(key) ?? key}
									</span>
								))}
							</span>,
						],
					};
				})}
			/>
			{rowsPreview.isError ? <Alert variant="danger">{toApiError(rowsPreview.error).message}</Alert> : null}
			<DetailTable
				title="治理输出（前 10 行数据）"
				count={previewRows.length}
				equalColumns={previewFields.length}
				minColumnWidth={120}
				header={["", ...previewFields.map((field) => field.label ?? labels.get(field.key) ?? field.key)]}
				rows={previewRows.map((row, index) => ({
					key: `${index}`,
					cells: [
						<RowIndex key="i" index={index} />,
						...previewFields.map((field) => (
							<span key={field.key} className="min-w-0">
								{row[field.key] ? (
									<ArrayCellValue value={row[field.key]} />
								) : (
									<span className="text-muted-foreground">—</span>
								)}
							</span>
						)),
					],
				}))}
				empty={
					rowsPreview.isPending
						? "读取原始数据…"
						: "该数据源还没有原始数据，先到「原始数据」页导入 Excel 或触发一次同步。"
				}
			/>
		</div>
	);
}

export function DataPipelinesPage({ openId, createId }: { openId?: string; createId?: string }) {
	const [importing, setImporting] = useState<DataPipeline | null>(null);
	const [backup, setBackup] = useState<"export" | "import" | null>(null);
	const canImport = useHasPerm("sys:data_pipeline:import");
	const mappingAccess = useQuery({ ...accessQueryOptions("/data-system/mappings"), enabled: canImport });
	const subjectAccess = useQuery({ ...accessQueryOptions("/data-system/subjects"), enabled: canImport });
	const sources = useQuery(dataApi.sources.options.queryOptions());
	const sourceNames = new Map((sources.data ?? []).map((item) => [item.id, item.name]));
	return (
		<>
			<DataResourcePage
				openId={openId}
				createId={createId}
				title="数据治理"
				description="引用数据算子，把原始列标准化为可用于匹配主体和写入档案的字段。"
				Icon={Workflow}
				permission="data_pipeline"
				resource={dataApi.pipelines}
				impactTarget="data_pipeline"
				headerActions={
					<>
						<Button size="sm" variant="outline" onClick={() => setBackup("export")}>
							<Download className="size-3.5" /> 导出配置
						</Button>
						{canImport ? (
							<Button size="sm" variant="outline" onClick={() => setBackup("import")}>
								<Upload className="size-3.5" /> 导入配置
							</Button>
						) : null}
					</>
				}
				getName={(row) => row.name}
				card={{
					icon: () => Workflow,
					badges: (row) => (
						<>
							<DataStatus value={row.status} />
							<Tag
								variant="outline"
								className={
									row.share === 1 ? "border-transparent bg-hue-blue-soft text-hue-blue-fg" : "text-muted-foreground"
								}
							>
								{row.share === 1 ? "已共享" : "私有"}
							</Tag>
						</>
					),
					summary: (row) => {
						const outputs = (row.fields ?? []).map((field) => field.label || field.key).join("、");
						return `数据源：${sourceNames.get(row.sourceId) ?? row.sourceId} · 输出：${outputs || "还没有输出字段"}`;
					},
					metrics: (row) => [
						{ label: "治理步骤", value: `${row.steps?.length ?? 0} 步` },
						{ label: "输出字段", value: `${row.fields?.length ?? 0} 个` },
						{
							label: "算子种类",
							value: `${new Set((row.steps ?? []).map((step) => step.op).filter(Boolean)).size} 种`,
						},
					],
					footer: (row) => {
						const updated = formatLocalMinute(row.updatedAt);
						return updated ? `更新于 ${updated}` : "暂无更新时间";
					},
				}}
				columns={[
					{ key: "steps", label: "治理步骤", render: (row) => row.steps?.length ?? 0 },
					{ key: "output", label: "输出字段", render: (row) => row.fields.length },
					{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
				]}
				Editor={PipelineEditor}
				Details={PipelineDetails}
				extraAction={(row) =>
					canImport && mappingAccess.data?.allowed && subjectAccess.data?.allowed && row.status === 1 ? (
						<ActionIconButton label={`导入 Excel · ${row.name}`} onClick={() => setImporting(row)}>
							<Upload className="size-3.5" />
						</ActionIconButton>
					) : null
				}
			/>
			{importing ? <PipelineImportDialog pipeline={importing} onClose={() => setImporting(null)} /> : null}
			{backup === "export" ? <BackupExportDialog open onClose={() => setBackup(null)} /> : null}
			{backup === "import" ? <BackupImportDialog open onClose={() => setBackup(null)} /> : null}
		</>
	);
}
