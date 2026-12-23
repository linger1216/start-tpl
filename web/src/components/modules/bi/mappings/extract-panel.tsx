import { useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useId, useMemo, useState } from "react";
import { toast } from "sonner";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { SearchSelect, type SearchSelectOption } from "#/components/ui/search-select";
import { Tag } from "#/components/ui/tag";
import { biApi, type ColumnInfo, type TableInfo } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { isInternalDataSourceType, sourceTypeLabel } from "../shared";

const FIELD_VALUES_LIMIT = 100;

/**
 * 分组映射的「从数据源提取源值」面板:自持数据源/表/字段选择与取值状态,
 * 勾选结果后通过 onFillRules 把 {source,target} 规则交给外层表单。
 */
export function MappingExtractPanel({
	existingSources,
	onFillRules,
}: {
	/** 已在映射规则里出现的源值(提取结果中禁用勾选并标「已添加」)。 */
	existingSources: Set<string>;
	onFillRules: (rules: Array<{ source: string; target: string }>) => void;
}) {
	const [extractSourceId, setExtractSourceId] = useState("");
	const [extractTableName, setExtractTableName] = useState("");
	const [extractFieldName, setExtractFieldName] = useState("");
	const [valueKeyword, setValueKeyword] = useState("");
	const [selectedValues, setSelectedValues] = useState<Set<string>>(() => new Set());
	const [fillTarget, setFillTarget] = useState("");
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
		onFillRules(addedRules);
		setSelectedValues(new Set());
		toast.success(`已填入 ${addedRules.length} 条映射规则`);
	}

	const hasFieldValuesResult = fieldValuesMutation.isSuccess && fieldValuesMutation.data !== undefined;

	return (
		<div className="space-y-2.5 rounded-md border border-border bg-muted/25 p-2.5">
			<div className="space-y-0.5">
				<span className="text-xs font-medium text-muted-foreground">从数据源提取源值</span>
				<p className="text-xs text-muted-foreground">选择数据源、数据表与字段，提取去重值后勾选填入下方映射规则。</p>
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
	);
}
