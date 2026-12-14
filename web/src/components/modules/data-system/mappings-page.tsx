import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ChevronDown, ChevronUp, Database, ListChecks, User, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { SearchSelect } from "#/components/ui/search-select";
import {
	type DataMapping,
	type DataMappingInput,
	dataApi,
	type FieldMapping,
	operatorsApi,
	previewApi,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	moveRule,
	outputLabels as outputLabelMap,
	RuleGrid,
	type RuleRow,
	RuleSelect,
	requiredText,
	ruleRow,
	uniqueText,
} from "./editor-kit";
import { type DataEditorProps, DataResourcePage } from "./resource-page";

type FieldPair = { target: string; from: string };
type StrategyDraft = { key: string; pairs: RuleRow<FieldPair>[] };
type WriteDraft = FieldPair & {
	writeMode: NonNullable<FieldMapping["writeMode"]>;
	presence: NonNullable<FieldMapping["presence"]>;
};

const emptyPair = (): FieldPair => ({ target: "", from: "" });
const emptyStrategy = (): StrategyDraft => ({ key: "", pairs: [ruleRow(emptyPair())] });
const emptyWrite = (): WriteDraft => ({ ...emptyPair(), writeMode: "update", presence: "any" });
// 写入方式也用互斥动词:只动该动的 / 只补空的 / 全部覆盖。
const writeModes = [
	{ value: "update", label: "仅更新不同值" },
	{ value: "fill_empty", label: "仅填充空值" },
	{ value: "overwrite", label: "无条件覆盖" },
] as const;
// 三种存在方式用「更新 / 新建」两个动词区分,避免前两版措辞太像。
const presenceModes = [
	{ value: "any", label: "更新或新建" },
	{ value: "existing", label: "只更新已有" },
	{ value: "missing", label: "只新建缺失" },
] as const;
const writeModeLabels: Record<string, string> = {
	update: "仅更新不同值",
	fill_empty: "仅填充空值",
	overwrite: "无条件覆盖",
};
const presenceLabels: Record<string, string> = {
	any: "更新或新建",
	existing: "只更新已有",
	missing: "只新建缺失",
};
const missingModes = [
	{ value: "skip", label: "跳过该行" },
	{ value: "create", label: "新建档案" },
] as const;

/** 两边字段类型决定匹配语义:标量比相等,数组比归属/包含/任意相等。 */
function matchOperatorLabel(sourceType: string | undefined, subjectType: string | undefined, sourceIsArray = false) {
	const sourceArray = sourceType === "array" || sourceIsArray;
	const subjectArray = subjectType === "array";
	if (subjectArray && sourceArray) return "任意相等";
	if (sourceArray) return "包含";
	if (subjectArray) return "归属";
	return "相等";
}
const mappingModes = [
	{ value: "copy", label: "复制字段" },
	{ value: "link", label: "仅关联记录" },
] as const;

function MappingEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataMapping, DataMappingInput>) {
	const [basics, setBasics] = useState(() => ({
		name: initial?.name ?? "",
		pipelineId: initial?.pipelineId ?? "",
		status: initial?.status ?? 1,
		targetSubjectType: initial?.targetSubjectType ?? "",
		onMissing: initial?.mapping.onMissing ?? "skip",
		mode: initial?.mapping.mode ?? "copy",
	}));
	const preview = useMutation(previewApi.mapping.mutationOptions(basics.pipelineId));
	const [previewError, setPreviewError] = useState("");
	const [strategies, setStrategies] = useState<RuleRow<StrategyDraft>[]>(() =>
		initial
			? initial.mapping.matchStrategies.map((strategy) =>
					ruleRow({
						key: strategy.key,
						pairs: Object.entries(strategy.match).map(([target, from]) => ruleRow({ target, from })),
					}),
				)
			: [ruleRow({ ...emptyStrategy(), key: "A" })],
	);
	const [writes, setWrites] = useState<RuleRow<WriteDraft>[]>(() =>
		initial
			? Object.entries(initial.mapping.fieldMap ?? {}).map(([target, value]) =>
					ruleRow({
						target,
						from: value.from,
						writeMode: value.writeMode ?? "update",
						presence: value.presence ?? "any",
					}),
				)
			: [ruleRow(emptyWrite())],
	);
	const pipelineQuery = useQuery(dataApi.pipelines.options.queryOptions());
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	// 字段声明类型可能是 text,但实际值是数组(如地址标准化输出)。
	// 用治理预览的前几行识别真实数组列,匹配方式提示才不会被声明类型误导。
	const pipelineRows = useQuery({
		...previewApi.pipelineRows.queryOptions(basics.pipelineId, 10),
		enabled: Boolean(basics.pipelineId),
	});
	const arrayFieldKeys = new Set<string>();
	for (const row of pipelineRows.data?.rows ?? []) {
		for (const [key, value] of Object.entries(row)) {
			if (typeof value !== "string" || !value.trim().startsWith("[")) continue;
			try {
				if (Array.isArray(JSON.parse(value))) arrayFieldKeys.add(key);
			} catch {
				// 不是合法 JSON 数组,按普通文本处理。
			}
		}
	}
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const pipelines = pipelineQuery.data ?? [];
	const pipelineOptions = pipelines
		.filter((pipeline) => basics.status === 0 || pipeline.status === 1 || pipeline.id === basics.pipelineId)
		.map((pipeline) => ({ value: pipeline.id, label: pipeline.name }));
	const pipeline = pipelines.find((candidate) => candidate.id === basics.pipelineId);
	// 治理输出的显示名取自它输入的源字段(Excel 表头),业务键只留在程序里。
	const sourceQuery = useQuery({
		...dataApi.sources.detail.queryOptions(pipeline?.sourceId ?? ""),
		enabled: Boolean(pipeline?.sourceId),
	});
	const outputLabels = outputLabelMap(pipeline, sourceQuery.data?.config.fields ?? [], operatorMap);
	// 右侧一律叫「数据源字段」:它就是这条治理从数据源产出的列,用户不关心「输出」这个词。
	const dataOptions = (pipeline?.output.fields ?? []).map((field) => ({
		value: field.key,
		label: outputLabels.get(field.key) ?? field.label ?? field.key,
	}));
	const dataFieldTypes = new Map((pipeline?.output.fields ?? []).map((field) => [field.key, field.type]));
	const subjectTypesQuery = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypes = subjectTypesQuery.data ?? [];
	const subjectTypeOptions = subjectTypes.map((item) => ({ value: item.type, label: item.label || item.type }));
	const subjectFields = subjectTypes.find((item) => item.type === basics.targetSubjectType)?.fields ?? [];
	const subjectFieldKeys = new Set(subjectFields.map((field) => field.key));
	// 「主体字段」只列这类主体当前定义的字段 —— 不能拿数据源字段凑数,
	// 否则用户会以为这些字段已经是主体的一部分。缺字段先去编辑主体类型。
	const subjectOptions = subjectFields.map((field) => ({ value: field.key, label: field.label || field.key }));

	// 治理与目标主体都选好后,默认把数据源字段全部铺成写入行;同名的主体字段顺手对上。
	const seededWrites = useRef(false);
	// biome-ignore lint/correctness/useExhaustiveDependencies: 字段清单到齐后铺一次,用户改动过就不再覆盖
	useEffect(() => {
		if (
			initial ||
			seededWrites.current ||
			basics.mode === "link" ||
			!basics.pipelineId ||
			!basics.targetSubjectType ||
			dataOptions.length === 0 ||
			subjectFields.length === 0
		) {
			return;
		}
		seededWrites.current = true;
		setWrites(
			dataOptions.map((option) =>
				ruleRow({
					from: option.value,
					// 只有同类的主体字段才自动对上;其余留空,让用户明确选字段。
					target: subjectFieldKeys.has(option.value) ? option.value : "",
					writeMode: "update" as const,
					presence: "any" as const,
				}),
			),
		);
	}, [initial, basics.pipelineId, basics.targetSubjectType, basics.mode, dataOptions.length, subjectFields.length]);

	// 从数据流程页「未配置」点进来:治理目录到齐后预填,名称也跟着补一个。
	const prefilled = useRef(false);
	useEffect(() => {
		if (!prefill || initial || prefilled.current || !pipelineQuery.data) return;
		prefilled.current = true;
		const picked = pipelineQuery.data.find((item) => item.id === prefill);
		if (!picked) return;
		setBasics((previous) => ({
			...previous,
			pipelineId: picked.id,
			name: previous.name.trim() || `${picked.name}-映射`,
		}));
	}, [prefill, initial, pipelineQuery.data]);

	/** 目标类型换了,原来选的主体字段可能不属于新类型 —— 一并清掉,避免存进无效业务键。 */
	function pickSubjectType(targetSubjectType: string) {
		setBasics((previous) => ({ ...previous, targetSubjectType }));
		setStrategies((previous) =>
			previous.map((item) => ({
				...item,
				data: { ...item.data, pairs: item.data.pairs.map((pair) => ({ ...pair, data: { ...pair.data, target: "" } })) },
			})),
		);
		setWrites((previous) => previous.map((item) => ({ ...item, data: { ...item.data, target: "" } })));
	}

	/** 把编辑器当前状态拼成服务端认的映射配置,保存与预览共用。 */
	function buildMapping(): { targetSubjectType: string; mapping: DataMappingInput["mapping"] } {
		const targetSubjectType = requiredText(basics.targetSubjectType, "目标主体类型");
		if (!basics.pipelineId) throw new Error("请选择治理 Pipeline");
		if (!strategies.length) throw new Error("请配置至少一个查找策略");
		if (basics.mode === "copy" && !writes.length) throw new Error("请配置至少一个写入字段");
		function validatePairs(pairs: RuleRow<FieldPair>[]) {
			const valid = pairs.map(({ data }) => {
				const target = requiredText(data.target, "主体字段");
				if (!dataOptions.some((option) => option.value === data.from)) throw new Error("请选择有效的数据源字段");
				return { target, from: data.from };
			});
			uniqueText(
				valid.map((pair) => pair.target),
				"主体字段",
			);
			return valid;
		}
		const matchStrategies = strategies.map(({ data }, index) => {
			if (!data.pairs.length) throw new Error(`策略 ${index + 1} 需要至少一个匹配条件`);
			const match = Object.fromEntries(validatePairs(data.pairs).map(({ target, from }) => [target, from]));
			// 策略名只做内部标识,按顺序自动编号,用户不用起名。
			return { key: `策略${index + 1}`, match };
		});
		const fieldMap =
			basics.mode === "link"
				? {}
				: Object.fromEntries(
						writes.map(({ data }) => {
							if (!dataOptions.some((option) => option.value === data.from)) throw new Error("请选择有效的数据源字段");
							// 目标必须是主体类型里已有的字段,不能拿数据源字段键现造一列。
							const target = requiredText(data.target, "写入字段");
							return [target, { from: data.from, writeMode: data.writeMode, presence: data.presence }];
						}),
					);
		return {
			targetSubjectType,
			mapping: {
				mode: basics.mode,
				matchStrategies,
				fieldMap,
				onMissing: basics.mode === "link" ? "skip" : basics.onMissing === "create" ? "create" : "skip",
			},
		};
	}

	function saveMapping() {
		const name = requiredText(basics.name, "名称");
		onSave({ ...basics, ...buildMapping(), name });
	}

	/** 预览不落库:有原始数据就按治理后的前 100 行试跑一遍。 */
	function previewMapping() {
		setPreviewError("");
		try {
			preview.mutate({ ...buildMapping(), limit: 100 });
		} catch (error) {
			setPreviewError(error instanceof Error ? error.message : String(error));
		}
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据映射" : "新建数据映射"}
			description="按顺序尝试查找策略：上一个策略匹配不到，才换下一个；同一个策略内的条件要同时满足。"
			onSubmit={saveMapping}
		>
			<ConfigBasics
				name={basics.name}
				onName={(name) => setBasics({ ...basics, name })}
				status={basics.status}
				onStatus={(status) => setBasics({ ...basics, status })}
			/>
			<DetailRow label="治理 Pipeline">
				<SearchSelect
					label="治理 Pipeline"
					value={basics.pipelineId || undefined}
					options={pipelineOptions}
					loading={pipelineQuery.isPending}
					onValueChange={(pipelineId) => setBasics({ ...basics, pipelineId })}
				/>
				{pipelineQuery.isError ? <Alert variant="danger">{toApiError(pipelineQuery.error).message}</Alert> : null}
			</DetailRow>
			<DetailRow label="目标主体" hint="选一个已有主体；下面的主体字段就是它的字段表。">
				<RuleSelect
					label="目标主体"
					value={basics.targetSubjectType}
					options={subjectTypeOptions}
					emptyLabel={subjectTypesQuery.isPending ? "读取主体…" : "请选择目标主体"}
					onChange={(targetSubjectType) => {
						if (targetSubjectType) pickSubjectType(targetSubjectType);
					}}
				/>
				{subjectTypesQuery.isError ? (
					<Alert variant="danger">{toApiError(subjectTypesQuery.error).message}</Alert>
				) : null}
				{!subjectTypesQuery.isPending && subjectTypeOptions.length === 0 ? (
					<p className="text-xs text-muted-foreground">还没有主体档案 —— 先到「主体档案」建一份，再回来配置映射。</p>
				) : null}
			</DetailRow>
			<DetailRow label="映射方式" hint="复制字段会写进主体档案；仅关联记录只把原始数据挂到档案上，不改档案字段。">
				<RuleSelect
					label="映射方式"
					value={basics.mode}
					options={mappingModes}
					onChange={(mode) => {
						if (!mode) return;
						setBasics({ ...basics, mode, ...(mode === "link" ? { onMissing: "skip" as const } : {}) });
					}}
				/>
			</DetailRow>
			<DetailRow label="未匹配时" hint="找不到档案时：跳过这一行，或用该行的值新建一份档案。">
				<div className="flex items-center gap-2">
					<RuleSelect
						label="未匹配时"
						value={basics.mode === "link" ? "skip" : basics.onMissing}
						options={basics.mode === "link" ? missingModes.slice(0, 1) : missingModes}
						disabled={basics.mode === "link"}
						onChange={(onMissing) => {
							if (onMissing) setBasics({ ...basics, onMissing });
						}}
					/>
					<Button
						type="button"
						variant="outline"
						size="sm"
						disabled={preview.isPending || !basics.pipelineId || !basics.targetSubjectType}
						onClick={previewMapping}
					>
						{preview.isPending ? "计算中…" : "预览效果"}
					</Button>
				</div>
				{previewError ? <Alert variant="danger">{previewError}</Alert> : null}
				{preview.isError ? <Alert variant="danger">{toApiError(preview.error).message}</Alert> : null}
				{preview.data && !preview.isPending ? (
					<div className="space-y-1 rounded-md border border-border bg-muted/40 px-2.5 py-2 text-xs">
						<p>
							读取 {preview.data.rows} 行 · 命中档案 {preview.data.matched} 份 · 新建档案 {preview.data.created} 份 ·
							写入 {preview.data.changes} 个字段
							{preview.data.links ? ` · 建立关联 ${preview.data.links} 条` : ""}
						</p>
						{preview.data.issueCounts.map((issue) => (
							<p key={issue.code} className="text-muted-foreground">
								{issue.message} × {issue.count}
							</p>
						))}
					</div>
				) : null}
			</DetailRow>
			<section className="space-y-2">
				<div className="flex items-center justify-between gap-2">
					<div className="min-w-0">
						<h3 className="text-sm font-medium">查找策略</h3>
						<p className="text-xs text-muted-foreground">
							按顺序尝试，命中即止。同一策略内条件要同时满足；标量按相等匹配，数组自动判断归属/包含/任意相等。
						</p>
					</div>
					<ActionButton
						onClick={() =>
							setStrategies([
								...strategies,
								ruleRow({ ...emptyStrategy(), key: String.fromCharCode(65 + strategies.length) }),
							])
						}
					>
						新增策略
					</ActionButton>
				</div>
				{strategies.map((row, index) => (
					<div key={row.id} className="space-y-1.5 rounded-md border border-border px-2 py-1.5">
						<div className="flex items-center justify-between gap-2">
							<span className="text-xs text-muted-foreground">策略 {index + 1}</span>
							<span className="flex items-center gap-0.5">
								<ActionIconButton
									label={`上移策略 ${index + 1}`}
									disabled={index === 0}
									onClick={() => setStrategies(moveRule(strategies, index, -1))}
								>
									<ChevronUp className="size-3.5" />
								</ActionIconButton>
								<ActionIconButton
									label={`下移策略 ${index + 1}`}
									disabled={index === strategies.length - 1}
									onClick={() => setStrategies(moveRule(strategies, index, 1))}
								>
									<ChevronDown className="size-3.5" />
								</ActionIconButton>
								<ActionIconButton
									label={`移除策略 ${index + 1}`}
									tone="danger"
									onClick={() => setStrategies(strategies.filter((item) => item.id !== row.id))}
								>
									<X className="size-3.5" />
								</ActionIconButton>
							</span>
						</div>
						<RuleGrid
							boxed={false}
							label="匹配条件"
							itemLabel="条件"
							template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5.5rem_1.5rem]"
							header={[
								<span key="source" className="flex items-center gap-1">
									<Database className="size-3" aria-hidden="true" />
									数据源字段
								</span>,
								<span key="subject" className="flex items-center gap-1">
									<User className="size-3" aria-hidden="true" />
									主体字段
								</span>,
								<span key="operator">匹配方式</span>,
							]}
							rows={row.data.pairs}
							create={emptyPair}
							onChange={(pairs) =>
								setStrategies(
									strategies.map((item) => (item.id === row.id ? { ...item, data: { ...item.data, pairs } } : item)),
								)
							}
							render={(pair, set) => [
								<RuleSelect
									key="f"
									label="数据源字段"
									value={pair.from}
									options={dataOptions}
									emptyLabel={basics.pipelineId ? "请选择" : "先选治理 Pipeline"}
									disabled={!basics.pipelineId}
									onChange={(from) => set({ ...pair, from })}
								/>,
								<RuleSelect
									key="t"
									label="主体字段"
									value={pair.target}
									options={subjectOptions}
									emptyLabel={basics.targetSubjectType ? "请选择" : "先选目标主体"}
									disabled={!basics.targetSubjectType}
									onChange={(target) => set({ ...pair, target })}
								/>,
								<span key="op" className="truncate text-xs text-muted-foreground">
									{pair.from && pair.target
										? matchOperatorLabel(
												dataFieldTypes.get(pair.from),
												subjectFields.find((field) => field.key === pair.target)?.type,
												arrayFieldKeys.has(pair.from),
											)
										: "—"}
								</span>,
							]}
						/>
					</div>
				))}
			</section>
			{basics.mode === "copy" ? (
				<RuleGrid
					label="写入档案"
					itemLabel="写入字段"
					template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_8rem_8.5rem_1.5rem]"
					header={["数据源字段", "写入字段", "写入方式", "存在方式"]}
					rows={writes}
					create={emptyWrite}
					onChange={setWrites}
					extra={
						<ActionButton
							onClick={() => {
								setWrites((previous) => [
									...previous,
									...dataOptions
										.filter((option) => !previous.some((row) => row.data.from === option.value))
										.map((option) =>
											ruleRow({
												from: option.value,
												target: subjectFieldKeys.has(option.value) ? option.value : "",
												writeMode: "update" as const,
												presence: "any" as const,
											}),
										),
								]);
							}}
						>
							新增全部
						</ActionButton>
					}
					render={(write, set) => [
						<RuleSelect
							key="f"
							label="数据源字段"
							value={write.from}
							options={dataOptions}
							emptyLabel={basics.pipelineId ? "请选择" : "先选治理 Pipeline"}
							disabled={!basics.pipelineId}
							onChange={(from) => set({ ...write, from })}
						/>,
						<RuleSelect
							key="t"
							label="写入字段"
							value={write.target}
							options={subjectOptions}
							emptyLabel={!basics.targetSubjectType ? "先选目标主体" : "请选择"}
							disabled={!basics.targetSubjectType}
							onChange={(target) => set({ ...write, target })}
						/>,
						<RuleSelect
							key="m"
							label="写入方式"
							value={write.writeMode}
							options={writeModes}
							onChange={(writeMode) => {
								if (writeMode) set({ ...write, writeMode });
							}}
						/>,
						<RuleSelect
							key="p"
							label="存在方式"
							value={write.presence}
							options={presenceModes}
							onChange={(presence) => {
								if (presence) set({ ...write, presence });
							}}
						/>,
					]}
				/>
			) : (
				<p className="rounded-md border border-dashed border-border-strong px-3 py-2 text-xs text-muted-foreground">
					仅关联记录：只按查找策略找到已有档案，并把原始记录关联过去；不复制字段，也不新建档案。
				</p>
			)}
		</DataEditorDialog>
	);
}

function MappingDetails({ record }: { record: DataMapping }) {
	const subjectTypes = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypeLabel = new Map((subjectTypes.data ?? []).map((item) => [item.type, item.label || item.type]));
	// 主体字段也显示中文名:档案字段的定义里有 label,查不到再退回业务键。
	const subjectFieldLabels = new Map(
		(subjectTypes.data ?? [])
			.filter((item) => item.type === record.targetSubjectType)
			.flatMap((item) => item.fields)
			.map((field) => [field.key, field.label || field.key]),
	);
	const pipeline = useQuery(dataApi.pipelines.detail.queryOptions(record.pipelineId));
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	const operatorMap = new Map((operatorQuery.data ?? []).map((item) => [item.id, item]));
	const source = useQuery({
		...dataApi.sources.detail.queryOptions(pipeline.data?.sourceId ?? ""),
		enabled: Boolean(pipeline.data?.sourceId),
	});
	// 详情也显示可读的表头名,业务键留在 title 里。
	const labels = outputLabelMap(pipeline.data, source.data?.config.fields ?? [], operatorMap);
	const label = (key: string) => labels.get(key) ?? key;
	const strategies = record.mapping.matchStrategies;
	// 多个策略的条件摊平成一张表 —— 一行一个匹配条件,策略名带上,比「策略一栏、条件下再一栏」更好对。
	const matches = strategies.flatMap((strategy) =>
		Object.entries(strategy.match).map(([target, from]) => ({ strategy, target, from })),
	);
	return (
		<div className="space-y-4">
			<div>
				<DetailRow label="治理 Pipeline">{pipeline.data?.name ?? record.pipelineId}</DetailRow>
				<DetailRow label="目标主体">
					{subjectTypeLabel.get(record.targetSubjectType) ?? record.targetSubjectType}
				</DetailRow>
				<DetailRow label="映射方式">{record.mapping.mode === "link" ? "仅关联记录" : "复制字段"}</DetailRow>
				<DetailRow label="未匹配时">{record.mapping.onMissing === "create" ? "新建档案" : "跳过该行"}</DetailRow>
			</div>
			<DetailTable
				title="查找策略（按策略顺序尝试）"
				count={matches.length}
				template="grid-cols-[2rem_6.5rem_minmax(0,1fr)_minmax(0,1fr)]"
				header={["", "策略", "主体字段", "数据源字段"]}
				rows={matches.map(({ strategy, target, from }, index) => ({
					key: `${strategy.key}-${target}`,
					cells: [
						<RowIndex key="i" index={index} />,
						<span key="s" className="flex items-center gap-1.5">
							<span className="truncate">{strategy.key}</span>
						</span>,
						<span key="t" className="truncate" title={target}>
							{subjectFieldLabels.get(target) ?? target}
						</span>,
						<span key="f" className="truncate text-muted-foreground" title={from}>
							{label(from)}
						</span>,
					],
				}))}
			/>
			{record.mapping.mode === "link" ? null : (
				<DetailTable
					title="写入档案"
					count={Object.keys(record.mapping.fieldMap ?? {}).length}
					template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_6rem_7rem]"
					header={["", "数据源字段", "写入字段", "写入方式", "存在方式"]}
					rows={Object.entries(record.mapping.fieldMap ?? {}).map(([target, rule], index) => ({
						key: target,
						cells: [
							<RowIndex key="i" index={index} />,
							<span key="f" className="truncate text-muted-foreground" title={rule.from}>
								{label(rule.from)}
							</span>,
							<span key="t" className="truncate" title={target}>
								{subjectFieldLabels.get(target) ?? target}
							</span>,
							<span key="m">{writeModeLabels[rule.writeMode ?? "update"] ?? "仅更新不同值"}</span>,
							<span key="p">{presenceLabels[rule.presence ?? "any"] ?? "更新或新建"}</span>,
						],
					}))}
				/>
			)}
		</div>
	);
}

export function DataMappingsPage({ openId, createId }: { openId?: string; createId?: string }) {
	const queryClient = useQueryClient();
	const subjectTypes = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypeLabel = new Map((subjectTypes.data ?? []).map((item) => [item.type, item.label || item.type]));
	return (
		<DataResourcePage
			openId={openId}
			createId={createId}
			title="数据映射"
			description="定义如何查找已有主体，以及用哪些治理字段更新档案。"
			Icon={ListChecks}
			permission="data_mapping"
			resource={dataApi.mappings}
			getName={(row) => row.name}
			columns={[
				{
					key: "target",
					label: "目标主体",
					render: (row) => subjectTypeLabel.get(row.targetSubjectType) ?? row.targetSubjectType,
				},
				{ key: "matches", label: "查找策略", render: (row) => row.mapping.matchStrategies.length },
				{ key: "writes", label: "写入字段", render: (row) => Object.keys(row.mapping.fieldMap ?? {}).length },
			]}
			Editor={MappingEditor}
			onSaved={() => {
				void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
			}}
			Details={MappingDetails}
		/>
	);
}
