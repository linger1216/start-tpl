import { useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";
import { toast } from "sonner";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { DetailRow } from "#/components/ui/detail-row";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { SearchSelect, type SearchSelectOption } from "#/components/ui/search-select";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { useStableKeys } from "#/hooks/use-stable-keys";
import {
	biApi,
	type ColumnInfo,
	type GroupMappingInput,
	type GroupMappingRow,
	type GroupMappingRule,
	type TableInfo,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { isInternalDataSourceType, sourceTypeLabel } from "../shared";

type MappingRuleDraft = {
	source: string;
	target: string;
};

type MappingFormValues = {
	name: string;
	share: boolean;
	status: boolean;
	rules: MappingRuleDraft[];
};

const FIELD_VALUES_LIMIT = 100;

function emptyMappingForm(): MappingFormValues {
	return { name: "", share: false, status: true, rules: [{ source: "", target: "" }] };
}

function mappingToForm(row: GroupMappingRow): MappingFormValues {
	return {
		name: row.name,
		share: row.share === 1,
		status: row.status === 1,
		rules:
			row.config.length > 0
				? row.config.map((rule) => ({ source: rule.source, target: rule.target }))
				: [{ source: "", target: "" }],
	};
}

type TargetGroupPreview = {
	target: string;
	sources: string[];
};

function groupRulesByTarget(rules: MappingRuleDraft[]): TargetGroupPreview[] {
	const groups = new Map<string, { target: string; sources: string[]; seen: Set<string> }>();
	for (const rule of rules) {
		const target = rule.target.trim();
		const source = rule.source.trim();
		if (!target || !source) continue;
		let group = groups.get(target);
		if (!group) {
			group = { target, sources: [], seen: new Set() };
			groups.set(target, group);
		}
		if (!group.seen.has(source)) {
			group.seen.add(source);
			group.sources.push(source);
		}
	}
	return Array.from(groups.values()).map(({ target, sources }) => ({ target, sources }));
}

/** 分组映射新建 / 编辑弹窗:可从数据源字段提取去重值批量填入规则,并按目标值分组预览。 */
export function BiGroupMappingForm({
	editing,
	pending,
	error,
	onCancel,
	onSubmit,
}: {
	editing: GroupMappingRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: (input: GroupMappingInput) => void;
}) {
	const [values, setValues] = useState<MappingFormValues>(() =>
		editing ? mappingToForm(editing) : emptyMappingForm(),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const [extractSourceId, setExtractSourceId] = useState("");
	const [extractTableName, setExtractTableName] = useState("");
	const [extractFieldName, setExtractFieldName] = useState("");
	const [valueKeyword, setValueKeyword] = useState("");
	const [selectedValues, setSelectedValues] = useState<Set<string>>(() => new Set());
	const [fillTarget, setFillTarget] = useState("");
	const ruleKeys = useStableKeys(values.rules.length, "bi-mapping-rule");
	const valueListId = useId();

	const dataSourceQuery = useQuery(biApi.dataSources.all.queryOptions());
	const dataSources = useMemo(() => dataSourceQuery.data ?? [], [dataSourceQuery.data]);
	const orderedDataSources = useMemo(
		() =>
			[...dataSources].sort(
				(first, second) =>
					Number(isInternalDataSourceType(first.sourceType)) - Number(isInternalDataSourceType(second.sourceType)),
			),
		[dataSources],
	);
	const schemaQuery = useQuery({
		...biApi.dataSources.schema.queryOptions(extractSourceId),
		enabled: Boolean(extractSourceId),
	});
	const tables = useMemo(() => schemaQuery.data?.tables ?? [], [schemaQuery.data]);
	const selectedExtractTable = useMemo(
		() => tables.find((table) => table.name === extractTableName),
		[tables, extractTableName],
	);
	const extractColumns = useMemo(() => selectedExtractTable?.columns ?? [], [selectedExtractTable]);
	const fieldValuesMutation = useMutation(biApi.dataSources.fieldValues.mutationOptions());

	useEffect(() => {
		if (!dataSourceQuery.isSuccess) return;
		if (dataSources.length !== 1) return;
		const onlyId = dataSources[0].id;
		setExtractSourceId((previous) => previous || onlyId);
	}, [dataSourceQuery.isSuccess, dataSources]);

	useEffect(() => {
		if (!schemaQuery.isSuccess) return;
		if (tables.length !== 1) return;
		const onlyName = tables[0].name;
		setExtractTableName((previous) => previous || onlyName);
	}, [schemaQuery.isSuccess, tables]);

	const extractDataSourceOptions = useMemo<SearchSelectOption[]>(
		() =>
			orderedDataSources.map((source) => ({
				value: source.id,
				label: `${source.name} · ${sourceTypeLabel(source.sourceType)}`,
			})),
		[orderedDataSources],
	);
	const extractTableOptions = useMemo<SearchSelectOption[]>(
		() =>
			tables.map((table: TableInfo) => ({
				value: table.name,
				label: table.comment ? `${table.name} · ${table.comment}` : table.name,
			})),
		[tables],
	);
	const extractFieldOptions = useMemo<SearchSelectOption[]>(
		() =>
			extractColumns.map((column: ColumnInfo) => ({
				value: column.name,
				label: column.comment ? `${column.name} · ${column.comment}` : column.name,
			})),
		[extractColumns],
	);

	const existingSources = useMemo(
		() => new Set(values.rules.map((rule) => rule.source.trim()).filter(Boolean)),
		[values.rules],
	);
	const fieldValues = useMemo(() => fieldValuesMutation.data?.values ?? [], [fieldValuesMutation.data]);
	const filteredFieldValues = useMemo(() => {
		const keyword = valueKeyword.trim().toLowerCase();
		if (!keyword) return fieldValues;
		return fieldValues.filter((item) => item.value.toLowerCase().includes(keyword));
	}, [fieldValues, valueKeyword]);
	const selectableFilteredValues = useMemo(
		() => filteredFieldValues.filter((item) => !existingSources.has(item.value)).map((item) => item.value),
		[filteredFieldValues, existingSources],
	);
	const allSelectableSelected =
		selectableFilteredValues.length > 0 && selectableFilteredValues.every((value) => selectedValues.has(value));
	const selectedAvailableValues = useMemo(
		() => Array.from(selectedValues).filter((value) => !existingSources.has(value)),
		[selectedValues, existingSources],
	);

	function resetExtractedFieldValues() {
		fieldValuesMutation.reset();
		setValueKeyword("");
		setSelectedValues(new Set());
	}

	function changeExtractDataSource(nextId: string) {
		if (nextId === extractSourceId) return;
		setExtractSourceId(nextId);
		setExtractTableName("");
		setExtractFieldName("");
		setFillTarget("");
		resetExtractedFieldValues();
	}

	function changeExtractTable(nextName: string) {
		if (nextName === extractTableName) return;
		setExtractTableName(nextName);
		setExtractFieldName("");
		resetExtractedFieldValues();
	}

	function changeExtractField(nextName: string) {
		if (nextName === extractFieldName) return;
		setExtractFieldName(nextName);
		resetExtractedFieldValues();
	}

	function runFieldValuesExtract() {
		if (fieldValuesMutation.isPending) return;
		const sourceId = extractSourceId.trim();
		const tableName = extractTableName.trim();
		const fieldName = extractFieldName.trim();
		if (!sourceId || !tableName || !fieldName) return;
		setValueKeyword("");
		setSelectedValues(new Set());
		fieldValuesMutation.reset();
		fieldValuesMutation.mutate({
			id: sourceId,
			tableName,
			field: fieldName,
			limit: FIELD_VALUES_LIMIT,
		});
	}

	function toggleSelectedValue(value: string, checked: boolean) {
		setSelectedValues((previous) => {
			const next = new Set(previous);
			if (checked) next.add(value);
			else next.delete(value);
			return next;
		});
	}

	function toggleSelectAllFilteredValues() {
		setSelectedValues((previous) => {
			const next = new Set(previous);
			if (allSelectableSelected) {
				for (const value of selectableFilteredValues) next.delete(value);
			} else {
				for (const value of selectableFilteredValues) next.add(value);
			}
			return next;
		});
	}

	function clearSelectedValues() {
		setSelectedValues(new Set());
	}

	function fillRulesFromSelectedValues() {
		const valuesToAdd = selectedAvailableValues;
		if (valuesToAdd.length === 0) return;
		const target = fillTarget.trim();
		const addedRules = valuesToAdd.map((value) => ({ source: value, target }));
		setLocalError(null);
		setValues((previous) => {
			const onlyBlankRule =
				previous.rules.length === 1 && !previous.rules[0].source.trim() && !previous.rules[0].target.trim();
			return {
				...previous,
				rules: onlyBlankRule ? addedRules : [...previous.rules, ...addedRules],
			};
		});
		setSelectedValues(new Set());
		toast.success(`已填入 ${addedRules.length} 条映射规则`);
	}

	function updateRule(index: number, patch: Partial<MappingRuleDraft>) {
		setLocalError(null);
		setValues((previous) => ({
			...previous,
			rules: previous.rules.map((rule, ruleIndex) => (ruleIndex === index ? { ...rule, ...patch } : rule)),
		}));
	}

	function submit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		const name = values.name.trim();
		if (!name) {
			setLocalError("请填写分组映射名称");
			return;
		}
		const config: GroupMappingRule[] = [];
		for (const [index, rule] of values.rules.entries()) {
			const source = rule.source.trim();
			const target = rule.target.trim();
			if (!source) {
				setLocalError(`第 ${index + 1} 条映射的源值不能为空`);
				return;
			}
			if (!target) {
				setLocalError(`第 ${index + 1} 条映射的目标值不能为空`);
				return;
			}
			config.push({ source, target });
		}
		onSubmit({ name, config, share: values.share ? 1 : 0, status: values.status ? 1 : 0 });
	}

	const grouped = useMemo(() => groupRulesByTarget(values.rules), [values.rules]);
	const displayError = localError ?? error;
	const hasFieldValuesResult = fieldValuesMutation.isSuccess && fieldValuesMutation.data !== undefined;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">
						{editing ? `编辑分组映射 · ${editing.name}` : "新增分组映射"}
					</DialogTitle>
					<DialogDescription>
						把分组字段里的原始取值(source)归并到统一目标值(target),指标按此映射汇总;同目标值的源值会归到一行。
					</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submit}>
					<DialogBody className="flex flex-col gap-2 pr-1">
						<DetailRow label="名称" htmlFor="bi-mapping-name" align="center">
							<Input
								id="bi-mapping-name"
								value={values.name}
								className="h-8 text-sm"
								placeholder="如 区域归并…"
								autoComplete="off"
								maxLength={128}
								onChange={(event) => {
									setLocalError(null);
									setValues((previous) => ({ ...previous, name: event.target.value }));
								}}
							/>
						</DetailRow>
						<DetailRow label="共享" align="center" hint="共享后其他有权限的用户可在指标配置中引用该映射。">
							<Switch
								aria-label="共享分组映射"
								checked={values.share}
								label={values.share ? "已共享" : "私有"}
								onCheckedChange={(next) => setValues((previous) => ({ ...previous, share: next }))}
							/>
						</DetailRow>
						<DetailRow label="状态" align="center" hint="停用后不再作为新指标配置的候选。">
							<Switch
								aria-label="启用分组映射"
								checked={values.status}
								label={values.status ? "启用" : "停用"}
								onCheckedChange={(next) => setValues((previous) => ({ ...previous, status: next }))}
							/>
						</DetailRow>

						<div className="space-y-2.5 rounded-md border border-border bg-muted/25 p-2.5">
							<div className="space-y-0.5">
								<span className="text-xs font-medium text-muted-foreground">从数据源提取源值</span>
								<p className="text-xs text-muted-foreground">
									选择数据源、数据表与字段，提取去重值后勾选填入下方映射规则。
								</p>
							</div>

							{dataSourceQuery.isError ? (
								<Alert variant="danger" title="数据源读取失败">
									{toApiError(dataSourceQuery.error).message}
								</Alert>
							) : dataSourceQuery.isSuccess && dataSources.length === 0 ? (
								<Alert variant="info" title="还没有可用的 BI 数据源">
									分组映射从数据源字段取值，请先
									<Link to="/bi/sources" className="ml-1 font-medium text-primary underline-offset-4 hover:underline">
										去数据源页新建
									</Link>
									。
								</Alert>
							) : (
								<>
									<div className="grid gap-2 sm:grid-cols-3">
										<div className="space-y-1">
											<Label className="text-xs text-muted-foreground">数据源</Label>
											<SearchSelect
												label="提取源值的数据源"
												value={extractSourceId || undefined}
												onValueChange={(next) => changeExtractDataSource(next)}
												options={extractDataSourceOptions}
												placeholder={dataSourceQuery.isPending ? "读取数据源…" : "选择数据源"}
												emptyText="无匹配数据源"
												disabled={dataSourceQuery.isPending || dataSources.length === 0}
												loading={dataSourceQuery.isPending}
											/>
										</div>
										<div className="space-y-1">
											<Label className="text-xs text-muted-foreground">数据表</Label>
											<SearchSelect
												label="提取源值的数据表"
												value={extractTableName || undefined}
												onValueChange={(next) => changeExtractTable(next)}
												options={extractTableOptions}
												placeholder={extractSourceId ? "选择数据表" : "先选择数据源"}
												emptyText="无匹配表"
												disabled={!extractSourceId || schemaQuery.isPending || schemaQuery.isError}
												loading={Boolean(extractSourceId) && schemaQuery.isPending}
											/>
										</div>
										<div className="space-y-1">
											<Label className="text-xs text-muted-foreground">字段</Label>
											<SearchSelect
												label="提取源值的字段"
												value={extractFieldName || undefined}
												onValueChange={(next) => changeExtractField(next)}
												options={extractFieldOptions}
												placeholder={extractTableName ? "选择字段" : "先选择数据表"}
												emptyText="无匹配字段"
												disabled={!extractTableName || extractColumns.length === 0}
											/>
										</div>
									</div>

									{schemaQuery.isError && extractSourceId ? (
										<Alert variant="danger" title="表结构读取失败">
											{toApiError(schemaQuery.error).message}
										</Alert>
									) : null}

									<div className="flex flex-wrap items-center gap-2">
										<Button
											type="button"
											variant="outline"
											size="sm"
											loading={fieldValuesMutation.isPending}
											disabled={!extractSourceId || !extractTableName || !extractFieldName}
											onClick={runFieldValuesExtract}
										>
											提取源值
										</Button>
										{hasFieldValuesResult ? (
											<span className="text-xs tabular-nums text-muted-foreground">{fieldValues.length} 个去重值</span>
										) : null}
									</div>

									{fieldValuesMutation.isError ? (
										<Alert variant="danger" title="提取失败">
											{toApiError(fieldValuesMutation.error).message}
										</Alert>
									) : null}

									{hasFieldValuesResult && fieldValuesMutation.data ? (
										fieldValuesMutation.data.values.length === 0 ? (
											<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
												该字段没有可用的非空值
											</p>
										) : (
											<div className="space-y-2 rounded-md border border-border bg-card p-2">
												<div className="flex flex-wrap items-center gap-2">
													<Input
														aria-label="搜索提取结果"
														value={valueKeyword}
														placeholder="搜索提取结果…"
														className="h-8 min-w-0 flex-1 text-xs sm:max-w-56"
														autoComplete="off"
														onChange={(event) => setValueKeyword(event.target.value)}
													/>
													<ActionButton
														disabled={selectableFilteredValues.length === 0}
														onClick={toggleSelectAllFilteredValues}
													>
														{allSelectableSelected ? "取消全选当前" : "全选当前可选项"}
													</ActionButton>
													<ActionButton disabled={selectedAvailableValues.length === 0} onClick={clearSelectedValues}>
														清空选择
													</ActionButton>
												</div>
												{fieldValuesMutation.data.truncated ? (
													<p className="text-xs text-muted-foreground">
														仅展示前 {fieldValuesMutation.data.values.length} 个高频值
													</p>
												) : null}
												<fieldset
													aria-label="字段去重值"
													className="m-0 min-w-0 max-h-56 space-y-0.5 overflow-y-auto border-0 p-0 pr-1"
												>
													{filteredFieldValues.length === 0 ? (
														<p className="px-2 py-3 text-center text-xs text-muted-foreground">没有匹配的值</p>
													) : (
														filteredFieldValues.map((item, index) => {
															const alreadyAdded = existingSources.has(item.value);
															const checkboxId = `${valueListId}-value-${index}`;
															return (
																<div
																	key={item.value}
																	className="flex items-center gap-2 rounded-md px-2 py-1 text-xs transition-colors hover:bg-muted/50"
																>
																	<Checkbox
																		id={checkboxId}
																		aria-label={`选择源值 ${item.value}`}
																		checked={alreadyAdded ? false : selectedValues.has(item.value)}
																		disabled={alreadyAdded}
																		onCheckedChange={(checked) => toggleSelectedValue(item.value, checked === true)}
																	/>
																	<label
																		htmlFor={checkboxId}
																		className={
																			alreadyAdded
																				? "min-w-0 flex-1 truncate font-mono text-muted-foreground"
																				: "min-w-0 flex-1 cursor-pointer truncate font-mono text-foreground"
																		}
																		title={item.value}
																	>
																		{item.value}
																	</label>
																	{alreadyAdded ? (
																		<Tag variant="outline" className="shrink-0 text-xs">
																			已添加
																		</Tag>
																	) : null}
																	<span className="w-10 shrink-0 text-right tabular-nums text-muted-foreground">
																		{item.count}
																	</span>
																</div>
															);
														})
													)}
												</fieldset>
												<div className="flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2">
													<span className="text-xs tabular-nums text-muted-foreground">
														已选 {selectedAvailableValues.length} 个
													</span>
													<div className="flex min-w-0 flex-wrap items-center gap-2">
														<Input
															aria-label="统一目标值（可选）"
															value={fillTarget}
															placeholder="统一目标值（可选）"
															className="h-8 w-44 min-w-0 text-xs"
															maxLength={191}
															autoComplete="off"
															onChange={(event) => setFillTarget(event.target.value)}
														/>
														<Button
															type="button"
															size="sm"
															variant="secondary"
															disabled={selectedAvailableValues.length === 0}
															onClick={fillRulesFromSelectedValues}
														>
															填入映射规则（{selectedAvailableValues.length}）
														</Button>
													</div>
												</div>
											</div>
										)
									) : null}
								</>
							)}
						</div>

						<div className="space-y-2">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<Label className="text-xs">映射规则（源值 → 目标值）</Label>
								<ActionButton
									onClick={() => {
										setLocalError(null);
										setValues((previous) => ({ ...previous, rules: [...previous.rules, { source: "", target: "" }] }));
									}}
								>
									新增规则
								</ActionButton>
							</div>

							{values.rules.length === 0 ? (
								<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
									还没有映射规则。可以保存为空映射,之后再补。
								</p>
							) : (
								<div className="space-y-1.5">
									{values.rules.map((rule, index) => (
										<div key={ruleKeys[index]} className="flex flex-wrap items-center gap-1.5">
											<Input
												aria-label={`第 ${index + 1} 条映射的源值`}
												value={rule.source}
												placeholder="源值…"
												className="h-8 min-w-0 flex-1 text-sm"
												maxLength={191}
												onChange={(event) => updateRule(index, { source: event.target.value })}
											/>
											<span aria-hidden="true" className="text-xs text-muted-foreground">
												→
											</span>
											<Input
												aria-label={`第 ${index + 1} 条映射的目标值`}
												value={rule.target}
												placeholder="目标值…"
												className="h-8 min-w-0 flex-1 text-sm"
												maxLength={191}
												onChange={(event) => updateRule(index, { target: event.target.value })}
											/>
											<ActionButton
												tone="danger"
												aria-label={`删除第 ${index + 1} 条映射`}
												onClick={() => {
													setLocalError(null);
													setValues((previous) => ({
														...previous,
														rules: previous.rules.filter((_, ruleIndex) => ruleIndex !== index),
													}));
												}}
											>
												删除
											</ActionButton>
										</div>
									))}
								</div>
							)}
						</div>

						<div className="space-y-2 rounded-md border border-border bg-muted/25 p-2.5">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<span className="text-xs font-medium text-muted-foreground">按目标分组预览</span>
								<span className="text-xs tabular-nums text-muted-foreground">{grouped.length} 个目标</span>
							</div>
							{grouped.length === 0 ? (
								<p className="text-xs text-muted-foreground">同时填写源值与目标值后,这里按目标值汇总展示。</p>
							) : (
								<div className="space-y-1.5">
									{grouped.map((group) => (
										<div key={group.target} className="flex flex-wrap items-center gap-1.5">
											<Tag variant="random" hashKey={group.target} className="font-medium">
												{group.target}
											</Tag>
											<span aria-hidden="true" className="text-xs text-muted-foreground">
												←
											</span>
											{group.sources.map((source) => (
												<Tag key={`${group.target}-${source}`} variant="outline">
													{source}
												</Tag>
											))}
										</div>
									))}
								</div>
							)}
						</div>
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title={localError ? "请先补全映射规则" : "保存失败"} className="mx-1 shrink-0">
							{displayError}
						</Alert>
					) : null}

					<DialogFooter>
						<Button type="button" variant="ghost" disabled={pending} onClick={onCancel}>
							取消
						</Button>
						<Button type="submit" loading={pending}>
							{editing ? "保存" : "创建"}
						</Button>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}
