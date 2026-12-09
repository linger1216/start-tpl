import { useQuery } from "@tanstack/react-query";
import { ChevronDown, ChevronUp, ListChecks, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { SearchSelect } from "#/components/ui/search-select";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import {
	type DataMapping,
	type DataMappingInput,
	dataApi,
	type FieldMapping,
	operatorsApi,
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
type StrategyDraft = { key: string; primary: boolean; pairs: RuleRow<FieldPair>[] };
type WriteDraft = FieldPair & { writeMode: NonNullable<FieldMapping["writeMode"]> };

const emptyPair = (): FieldPair => ({ target: "", from: "" });
const emptyStrategy = (): StrategyDraft => ({ key: "", primary: false, pairs: [ruleRow(emptyPair())] });
const emptyWrite = (): WriteDraft => ({ ...emptyPair(), writeMode: "update" });
const writeModes = [
	{ value: "update", label: "更新不同值" },
	{ value: "fill_empty", label: "仅填空值" },
	{ value: "create_missing", label: "没有则创建" },
	{ value: "overwrite", label: "覆盖（无条件写入）" },
] as const;
const writeModeLabels: Record<string, string> = {
	update: "更新不同值",
	fill_empty: "仅填空值",
	create_missing: "没有则创建",
	overwrite: "覆盖",
};

function MappingEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataMapping, DataMappingInput>) {
	const [basics, setBasics] = useState(() => ({
		name: initial?.name ?? "",
		pipelineId: initial?.pipelineId ?? "",
		status: initial?.status ?? 1,
		targetSubjectType: initial?.targetSubjectType ?? "",
	}));
	const [strategies, setStrategies] = useState<RuleRow<StrategyDraft>[]>(() =>
		initial
			? initial.mapping.matchStrategies.map((strategy) =>
					ruleRow({
						key: strategy.key,
						primary: strategy.primary ?? false,
						pairs: Object.entries(strategy.match).map(([target, from]) => ruleRow({ target, from })),
					}),
				)
			: [ruleRow({ ...emptyStrategy(), key: "A" })],
	);
	const [writes, setWrites] = useState<RuleRow<WriteDraft>[]>(() =>
		initial
			? Object.entries(initial.mapping.fieldMap).map(([target, value]) =>
					ruleRow({ target, from: value.from, writeMode: value.writeMode ?? "update" }),
				)
			: [ruleRow(emptyWrite())],
	);
	const pipelineQuery = useQuery(dataApi.pipelines.options.queryOptions());
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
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
	const subjectTypesQuery = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypes = subjectTypesQuery.data ?? [];
	const subjectTypeOptions = subjectTypes.map((item) => ({ value: item.type, label: item.type }));
	const subjectFields = subjectTypes.find((item) => item.type === basics.targetSubjectType)?.fields ?? [];
	const subjectOptions = subjectFields.map((field) => ({
		value: field.key,
		label: field.label || field.key,
	}));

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

	function saveMapping() {
		const name = requiredText(basics.name, "名称");
		const targetSubjectType = requiredText(basics.targetSubjectType, "目标主体类型");
		if (!basics.pipelineId) throw new Error("请选择治理 Pipeline");
		if (!strategies.length) throw new Error("请配置至少一个查找策略");
		if (!writes.length) throw new Error("请配置至少一个写入字段");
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
		const matchStrategies = strategies.map(({ data }) => {
			const key = requiredText(data.key, "策略名称");
			if (!data.pairs.length) throw new Error(`策略「${key}」需要至少一个匹配条件`);
			const match = Object.fromEntries(validatePairs(data.pairs).map(({ target, from }) => [target, from]));
			return { key, primary: data.primary, match };
		});
		uniqueText(
			matchStrategies.map((strategy) => strategy.key),
			"策略名称",
		);
		const fieldMap = Object.fromEntries(
			validatePairs(writes).map(({ target, from }, index) => [
				target,
				{ from, writeMode: writes[index].data.writeMode },
			]),
		);
		onSave({ ...basics, name, targetSubjectType, mapping: { matchStrategies, fieldMap } });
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
			<DetailRow label="目标主体类型" hint="从已有主体类型里选；下面的主体字段就是它的字段表。">
				<RuleSelect
					label="目标主体类型"
					value={basics.targetSubjectType}
					options={subjectTypeOptions}
					emptyLabel={subjectTypesQuery.isPending ? "读取主体类型…" : "请选择主体类型"}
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
			<section className="space-y-2">
				<div className="flex items-center justify-between gap-2">
					<div className="min-w-0">
						<h3 className="text-sm font-medium">查找策略</h3>
						<p className="text-xs text-muted-foreground">按顺序尝试，命中即止；策略内的条件需同时满足。</p>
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
					<div key={row.id} className="space-y-2 rounded-md border border-border p-2">
						<div className="grid grid-cols-[6rem_minmax(0,1fr)_5.5rem_auto] items-center gap-2">
							<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
								<Tag variant="secondary" className="px-1.5 text-xs tabular-nums">
									{index + 1}
								</Tag>
								策略
							</span>
							<Input
								aria-label={`策略 ${index + 1} 名称`}
								value={row.data.key}
								placeholder="策略名称，如 A"
								onChange={(event) =>
									setStrategies(
										strategies.map((item) =>
											item.id === row.id ? { ...item, data: { ...item.data, key: event.target.value } } : item,
										),
									)
								}
							/>
							<span className="flex items-center justify-end gap-1.5 text-xs text-muted-foreground">
								<Switch
									aria-label="主标识策略"
									checked={row.data.primary}
									disabled={index !== 0}
									onCheckedChange={(primary) =>
										setStrategies((prev) =>
											prev.map((item) =>
												item.id === row.id
													? { ...item, data: { ...item.data, primary } }
													: primary
														? { ...item, data: { ...item.data, primary: false } }
														: item,
											),
										)
									}
								/>
								主标识
							</span>
							<span className="flex items-center justify-end gap-1">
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
							template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_1.5rem]"
							header={["主体字段", "数据源字段"]}
							rows={row.data.pairs}
							create={emptyPair}
							onChange={(pairs) =>
								setStrategies(
									strategies.map((item) => (item.id === row.id ? { ...item, data: { ...item.data, pairs } } : item)),
								)
							}
							render={(pair, set) => [
								<RuleSelect
									key="t"
									label="主体字段"
									value={pair.target}
									options={subjectOptions}
									emptyLabel={basics.targetSubjectType ? "请选择" : "先选目标主体类型"}
									disabled={!basics.targetSubjectType}
									onChange={(target) => set({ ...pair, target })}
								/>,
								<RuleSelect
									key="f"
									label="数据源字段"
									value={pair.from}
									options={dataOptions}
									emptyLabel={basics.pipelineId ? "请选择" : "先选治理 Pipeline"}
									disabled={!basics.pipelineId}
									onChange={(from) => set({ ...pair, from })}
								/>,
							]}
						/>
					</div>
				))}
			</section>
			<RuleGrid
				label="写入档案"
				itemLabel="写入字段"
				template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_9.5rem_1.5rem]"
				header={["主体字段", "数据源字段", "写入方式"]}
				rows={writes}
				create={emptyWrite}
				onChange={setWrites}
				render={(write, set) => [
					<RuleSelect
						key="t"
						label="主体字段"
						value={write.target}
						options={subjectOptions}
						emptyLabel={basics.targetSubjectType ? "请选择" : "先选目标主体类型"}
						disabled={!basics.targetSubjectType}
						onChange={(target) => set({ ...write, target })}
					/>,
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
						key="m"
						label="写入方式"
						value={write.writeMode}
						options={writeModes}
						onChange={(writeMode) => {
							if (writeMode) set({ ...write, writeMode });
						}}
					/>,
				]}
			/>
		</DataEditorDialog>
	);
}

function MappingDetails({ record }: { record: DataMapping }) {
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
				<DetailRow label="目标主体类型">{record.targetSubjectType}</DetailRow>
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
							{strategy.primary ? (
								<Tag variant="outline" className="px-1.5 text-xs">
									主标识
								</Tag>
							) : null}
						</span>,
						<span key="t" className="truncate font-mono text-xs" title={target}>
							{target}
						</span>,
						<span key="f" className="truncate text-muted-foreground" title={from}>
							{label(from)}
						</span>,
					],
				}))}
			/>
			<DetailTable
				title="写入档案"
				count={Object.keys(record.mapping.fieldMap).length}
				template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_6rem]"
				header={["", "主体字段", "数据源字段", "写入方式"]}
				rows={Object.entries(record.mapping.fieldMap).map(([target, rule], index) => ({
					key: target,
					cells: [
						<RowIndex key="i" index={index} />,
						<span key="t" className="truncate font-mono text-xs" title={target}>
							{target}
						</span>,
						<span key="f" className="truncate text-muted-foreground" title={rule.from}>
							{label(rule.from)}
						</span>,
						<span key="m">{writeModeLabels[rule.writeMode ?? "update"] ?? "更新不同值"}</span>,
					],
				}))}
			/>
		</div>
	);
}

export function DataMappingsPage({ openId, createId }: { openId?: string; createId?: string }) {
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
				{ key: "target", label: "目标主体类型", render: (row) => row.targetSubjectType },
				{ key: "matches", label: "查找策略", render: (row) => row.mapping.matchStrategies.length },
				{ key: "writes", label: "写入字段", render: (row) => Object.keys(row.mapping.fieldMap).length },
			]}
			Editor={MappingEditor}
			Details={MappingDetails}
		/>
	);
}
