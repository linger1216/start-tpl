import { useQuery } from "@tanstack/react-query";
import { ListChecks } from "lucide-react";
import { useState } from "react";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { SearchSelect } from "#/components/ui/search-select";
import { Switch } from "#/components/ui/switch";
import { type DataMapping, type DataMappingInput, dataApi, type FieldMapping } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import {
	ConfigBasics,
	DataEditorDialog,
	keyOptions,
	type RuleRow,
	RuleRows,
	RuleSelect,
	requiredText,
	ruleRow,
	uniqueText,
} from "./editor-kit";
import { type DataEditorProps, DataResourcePage, DataStatus } from "./resource-page";

type FieldPair = { target: string; from: string };
type StrategyDraft = { key: string; primary: boolean; pairs: RuleRow<FieldPair>[] };
type WriteDraft = FieldPair & { writeMode: NonNullable<FieldMapping["writeMode"]> };

const emptyPair = (): FieldPair => ({ target: "", from: "" });
const emptyStrategy = (): StrategyDraft => ({ key: "", primary: false, pairs: [ruleRow(emptyPair())] });
const emptyWrite = (): WriteDraft => ({ ...emptyPair(), writeMode: "update" });
const writeModes = [
	{ value: "update", label: "更新不同值" },
	{ value: "fill_empty", label: "仅填空值" },
] as const;

function MappingEditor({ initial, onSave, ...dialog }: DataEditorProps<DataMapping, DataMappingInput>) {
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
	const pipelines = pipelineQuery.data ?? [];
	const pipelineOptions = pipelines
		.filter((pipeline) => basics.status === 0 || pipeline.status === 1 || pipeline.id === basics.pipelineId)
		.map((pipeline) => ({ value: pipeline.id, label: pipeline.name }));
	const pipeline = pipelines.find((candidate) => candidate.id === basics.pipelineId);
	const outputOptions = keyOptions(pipeline?.output.fields.map((field) => field.key) ?? []);

	function saveMapping() {
		const name = requiredText(basics.name, "名称");
		const targetSubjectType = requiredText(basics.targetSubjectType, "目标主体类型");
		if (!basics.pipelineId) throw new Error("请选择治理 Pipeline");
		if (!strategies.length) throw new Error("请配置至少一个查找策略");
		if (!writes.length) throw new Error("请配置至少一个写入字段");
		function validatePairs(pairs: RuleRow<FieldPair>[]) {
			const valid = pairs.map(({ data }) => {
				const target = requiredText(data.target, "主体字段");
				if (!outputOptions.some((option) => option.value === data.from)) throw new Error("请选择有效的治理输出字段");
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

	function fieldPair<T extends FieldPair>(pair: T, set: (next: T) => void, id: string) {
		return (
			<>
				<DetailRow label="主体字段" htmlFor={`${id}-target`}>
					<Input
						id={`${id}-target`}
						value={pair.target}
						onChange={(event) => set({ ...pair, target: event.target.value })}
					/>
				</DetailRow>
				<DetailRow label="治理输出" htmlFor={`${id}-from`}>
					<RuleSelect
						id={`${id}-from`}
						label="治理输出"
						value={pair.from}
						options={outputOptions}
						onChange={(from) => set({ ...pair, from })}
					/>
				</DetailRow>
			</>
		);
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑数据映射" : "新建数据映射"}
			description="按顺序尝试查找策略，每个策略内的条件必须同时匹配。"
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
			<DetailRow label="目标主体类型" htmlFor="data-mapping-type" hint="填写档案所使用的类型编码，例如 house。">
				<Input
					id="data-mapping-type"
					maxLength={36}
					value={basics.targetSubjectType}
					onChange={(event) => setBasics({ ...basics, targetSubjectType: event.target.value })}
				/>
			</DetailRow>
			<RuleRows
				label="查找策略"
				itemLabel="策略"
				rows={strategies}
				create={emptyStrategy}
				onChange={setStrategies}
				ordered
				render={(strategy, set, id) => (
					<>
						<DetailRow label="策略名称" htmlFor={`${id}-key`}>
							<Input
								id={`${id}-key`}
								value={strategy.key}
								placeholder="如 A"
								onChange={(event) => set({ ...strategy, key: event.target.value })}
							/>
						</DetailRow>
						<DetailRow label="主标识策略" hint="备用策略命中的主体若存在不同主标识，该行会提示冲突。">
							<Switch
								aria-label="主标识策略"
								checked={strategy.primary}
								onCheckedChange={(primary) =>
									setStrategies((prev) =>
										prev.map((row) =>
											row.id === id
												? { ...row, data: { ...row.data, primary } }
												: primary
													? { ...row, data: { ...row.data, primary: false } }
													: row,
										),
									)
								}
							/>
						</DetailRow>
						<RuleRows
							label="匹配条件"
							itemLabel="条件"
							rows={strategy.pairs}
							create={emptyPair}
							onChange={(pairs) => set({ ...strategy, pairs })}
							render={fieldPair}
						/>
					</>
				)}
			/>
			<RuleRows
				label="写入档案"
				itemLabel="写入字段"
				rows={writes}
				create={emptyWrite}
				onChange={setWrites}
				render={(write, set, id) => (
					<>
						{fieldPair(write, set, id)}
						<DetailRow label="写入方式" htmlFor={`${id}-mode`}>
							<RuleSelect
								id={`${id}-mode`}
								label="写入方式"
								value={write.writeMode}
								options={writeModes}
								onChange={(writeMode) => {
									if (writeMode) set({ ...write, writeMode });
								}}
							/>
						</DetailRow>
					</>
				)}
			/>
		</DataEditorDialog>
	);
}

function MappingDetails({ record }: { record: DataMapping }) {
	const pipeline = useQuery(dataApi.pipelines.detail.queryOptions(record.pipelineId));
	return (
		<div>
			<DetailRow label="治理 Pipeline">{pipeline.data?.name ?? record.pipelineId}</DetailRow>
			<DetailRow label="目标主体类型">{record.targetSubjectType}</DetailRow>
			<DetailRow label="状态">
				<DataStatus value={record.status} />
			</DetailRow>
			{record.mapping.matchStrategies.map((strategy) => (
				<DetailRow key={strategy.key} label={`策略 ${strategy.key}${strategy.primary ? " · 主标识" : ""}`}>
					{Object.entries(strategy.match).map(([target, from]) => (
						<div key={target}>
							{target} ← {from}
						</div>
					))}
				</DetailRow>
			))}
			{Object.entries(record.mapping.fieldMap).map(([target, rule]) => (
				<DetailRow key={target} label={target}>
					{rule.from} · {rule.writeMode === "fill_empty" ? "仅填空值" : "更新不同值"}
				</DetailRow>
			))}
		</div>
	);
}

export function DataMappingsPage() {
	return (
		<DataResourcePage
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
