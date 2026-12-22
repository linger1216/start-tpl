import { useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { type FormEvent, useEffect, useId, useMemo, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "#/components/ui/collapsible";
import { DateRangePicker } from "#/components/ui/date-range-picker";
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
import { SearchSelect, type SearchSelectOption } from "#/components/ui/search-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { useStableKeys } from "#/hooks/use-stable-keys";
import {
	type Aggregation,
	type AggregationType,
	biApi,
	type ColumnInfo,
	type ConditionGroup,
	type FilterJoin,
	isConditionGroup,
	type MetricConfig,
	type MetricGroup,
	type MetricInput,
	type MetricRow,
	type TotalConfig,
	type TotalStrategy,
	type TotalVariant,
} from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { formatLocalDate } from "#/lib/time";
import {
	ConditionEditor,
	compactConditionNode,
	normalizeConditionRoot,
	validateConditionTree,
} from "../condition-editor";
import { isInternalDataSourceType, sourceTypeLabel } from "../shared";
import { FieldSamplePopover } from "./field-sample-popover";
import { MetricPreviewTable } from "./preview";

type AggregationDraft = {
	type: AggregationType;
	field: string;
};

type TotalStrategyDraft = TotalStrategy | "unset";

type MetricFormValues = {
	name: string;
	description: string;
	share: boolean;
	status: boolean;
	dataSourceId: string;
	mainTableName: string;
	searchTimeField: string;
	aggregation: AggregationDraft[];
	groups: MetricGroup[];
	joins: FilterJoin[];
	conditions: ConditionGroup;
	total: Record<TotalVariant, TotalStrategyDraft>;
	timeRangeStart: string;
	timeRangeEnd: string;
};

const AGGREGATION_TYPE_OPTIONS: Array<{ value: AggregationType; label: string }> = [
	{ value: "SUM", label: "SUM 求和" },
	{ value: "AVG", label: "AVG 平均" },
	{ value: "COUNT", label: "COUNT 计数" },
	{ value: "MAX", label: "MAX 最大" },
	{ value: "MIN", label: "MIN 最小" },
];

const AGGREGATION_TYPES = AGGREGATION_TYPE_OPTIONS.map((option) => option.value);

const TOTAL_VARIANT_OPTIONS: Array<{ value: TotalVariant; label: string }> = [
	{ value: "current", label: "本期 current" },
	{ value: "ly", label: "去年同期 ly" },
	{ value: "lp", label: "上期 lp" },
	{ value: "yoy", label: "同比 yoy" },
	{ value: "mom", label: "环比 mom" },
	{ value: "share", label: "占比 share" },
];

const TOTAL_STRATEGY_OPTIONS: Array<{ value: TotalStrategyDraft; label: string }> = [
	{ value: "unset", label: "不设置" },
	{ value: "SUM", label: "SUM 求和" },
	{ value: "AVG", label: "AVG 平均" },
	{ value: "COUNT", label: "COUNT 计数" },
	{ value: "MAX", label: "MAX 最大" },
	{ value: "MIN", label: "MIN 最小" },
	{ value: "NONE", label: "NONE 留空" },
];

const TOTAL_STRATEGY_VALUES = TOTAL_STRATEGY_OPTIONS.map((option) => option.value);

const DEFAULT_TOTAL_STRATEGIES: Record<TotalVariant, TotalStrategyDraft> = {
	current: "SUM",
	ly: "SUM",
	lp: "SUM",
	yoy: "NONE",
	mom: "NONE",
	share: "NONE",
};

const JOIN_TYPE_OPTIONS: Array<{ value: FilterJoin["type"]; label: string }> = [
	{ value: "INNER JOIN", label: "INNER JOIN" },
	{ value: "LEFT JOIN", label: "LEFT JOIN" },
	{ value: "RIGHT JOIN", label: "RIGHT JOIN" },
];

const TIME_RANGE_PRESET_OPTIONS: Array<{ value: TimeRangePresetSelection; label: string }> = [
	{ value: "ytd", label: "今年至今" },
	{ value: "last30d", label: "最近 30 天" },
	{ value: "month", label: "本月" },
	{ value: "quarter", label: "本季度" },
	{ value: "custom", label: "自定义" },
];

const TIME_RANGE_PRESET_KEYS = ["ytd", "last30d", "month", "quarter"] as const;

const GROUP_MAPPING_NONE = "__none__";

const TIME_FIELD_TYPE_PATTERN = /(^|[^a-z])(datetime|timestamptz|timestamp|date|time|year)\d*([^a-z]|$)/i;
const NUMERIC_FIELD_TYPE_PATTERN =
	/(^|[^a-z])(tinyint|smallint|mediumint|bigint|integer|int|decimal|numeric|number|float|double|real|money|amount)\d*([^a-z]|$)/i;

type TimeRangePresetKey = (typeof TIME_RANGE_PRESET_KEYS)[number];
type TimeRangePresetSelection = TimeRangePresetKey | "custom";

type TimeRangePair = {
	startTime: string;
	endTime: string;
};

function emptyTotalStrategies(): Record<TotalVariant, TotalStrategyDraft> {
	return { current: "unset", ly: "unset", lp: "unset", yoy: "unset", mom: "unset", share: "unset" };
}

function defaultTotalStrategies(): Record<TotalVariant, TotalStrategyDraft> {
	return { ...DEFAULT_TOTAL_STRATEGIES };
}

function hasCustomTotalStrategies(total: Record<TotalVariant, TotalStrategyDraft>): boolean {
	const anySet = TOTAL_VARIANT_OPTIONS.some((option) => total[option.value] !== "unset");
	if (!anySet) return false;
	return TOTAL_VARIANT_OPTIONS.some((option) => total[option.value] !== DEFAULT_TOTAL_STRATEGIES[option.value]);
}

function buildTimeRangePresetValues(today: Date): Record<TimeRangePresetKey, TimeRangePair> {
	const endTime = formatLocalDate(today);
	const yearStart = new Date(today.getFullYear(), 0, 1);
	const last30Start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 29);
	const monthStart = new Date(today.getFullYear(), today.getMonth(), 1);
	const quarterStartMonth = Math.floor(today.getMonth() / 3) * 3;
	const quarterStart = new Date(today.getFullYear(), quarterStartMonth, 1);
	return {
		ytd: { startTime: formatLocalDate(yearStart), endTime },
		last30d: { startTime: formatLocalDate(last30Start), endTime },
		month: { startTime: formatLocalDate(monthStart), endTime },
		quarter: { startTime: formatLocalDate(quarterStart), endTime },
	};
}

function currentYearToDateRange(): TimeRangePair {
	return buildTimeRangePresetValues(new Date()).ytd;
}

function emptyMetricFormValues(): MetricFormValues {
	const defaultRange = currentYearToDateRange();
	return {
		name: "",
		description: "",
		share: true,
		status: true,
		dataSourceId: "",
		mainTableName: "",
		searchTimeField: "",
		aggregation: [{ type: "COUNT", field: "" }],
		groups: [],
		joins: [],
		conditions: { logic: "AND", items: [] },
		total: emptyTotalStrategies(),
		timeRangeStart: defaultRange.startTime,
		timeRangeEnd: defaultRange.endTime,
	};
}

function metricToFormValues(row: MetricRow): MetricFormValues {
	const config = row.config;
	const total = emptyTotalStrategies();
	for (const item of config.total ?? []) {
		if (item.variant in total) total[item.variant] = item.strategy;
	}
	return {
		name: row.name,
		description: row.description ?? "",
		share: row.share === 1,
		status: row.status === 1,
		dataSourceId: config.dataSourceId,
		mainTableName: config.mainTableName,
		searchTimeField: config.searchTimeField,
		aggregation:
			config.aggregation && config.aggregation.length > 0
				? config.aggregation.map((item) => ({ type: item.type, field: item.field ?? "" }))
				: [{ type: "COUNT", field: "" }],
		groups: (config.groups ?? []).map((group) => ({
			field: group.field,
			groupMappingId: group.groupMappingId ?? "",
			forceFill: Boolean(group.forceFill),
		})),
		joins: (config.filter?.joins ?? []).map((join) => ({ ...join })),
		conditions: normalizeConditionRoot(config.filter?.conditions),
		total,
		timeRangeStart: config.defaultTimeRange?.startTime ?? "",
		timeRangeEnd: config.defaultTimeRange?.endTime ?? "",
	};
}

function nextAggregationType(value: unknown): AggregationType {
	return AGGREGATION_TYPES.includes(value as AggregationType) ? (value as AggregationType) : "SUM";
}

function aggregationTypeLabel(value: AggregationType): string {
	return AGGREGATION_TYPE_OPTIONS.find((option) => option.value === value)?.label ?? value;
}

function nextTotalStrategy(value: unknown): TotalStrategyDraft {
	return TOTAL_STRATEGY_VALUES.includes(value as TotalStrategyDraft) ? (value as TotalStrategyDraft) : "unset";
}

function totalStrategyLabel(value: TotalStrategyDraft): string {
	return TOTAL_STRATEGY_OPTIONS.find((option) => option.value === value)?.label ?? value;
}

function nextJoinType(value: unknown): FilterJoin["type"] {
	if (value === "INNER JOIN" || value === "RIGHT JOIN") return value;
	return "LEFT JOIN";
}

function isTimeTypeColumn(column: ColumnInfo): boolean {
	return TIME_FIELD_TYPE_PATTERN.test(column.type);
}

function isNumericTypeColumn(column: ColumnInfo): boolean {
	return NUMERIC_FIELD_TYPE_PATTERN.test(column.type);
}

function matchesColumnTimeName(column: ColumnInfo): boolean {
	const name = column.name.toLowerCase();
	const comment = (column.comment ?? "").toLowerCase();
	return name.includes("time") || name.includes("时间") || comment.includes("time") || comment.includes("时间");
}

const PREFERRED_TIME_FIELD_NAMES = ["created_at", "updated_at", "created", "source_time"];

function pickAutoTimeField(columns: ColumnInfo[], isInternal: boolean): string {
	if (columns.length === 0) return "";
	// 先优先系统常见时间列:源端时间等业务列可能整列为空,直接选它会让默认查询区间无数据。
	let chosen: ColumnInfo | undefined;
	for (const candidate of PREFERRED_TIME_FIELD_NAMES) {
		const hit = columns.find((column) => column.name.toLowerCase() === candidate);
		if (hit) {
			chosen = hit;
			break;
		}
	}
	if (!chosen) chosen = columns.find((column) => isTimeTypeColumn(column));
	if (!chosen) chosen = columns.find((column) => matchesColumnTimeName(column));
	if (!chosen) {
		chosen = columns.find((column) => column.name.toLowerCase().includes("created"));
	}
	if (!chosen) return "";
	return isInternal ? chosen.name : `main.${chosen.name}`;
}

function pickAutoNumericField(columns: ColumnInfo[], isInternal: boolean): string {
	const hit = columns.find((column) => isNumericTypeColumn(column));
	if (!hit) return "";
	return isInternal ? hit.name : `main.${hit.name}`;
}

function buildTimeFieldOptions(columns: ColumnInfo[], isInternal: boolean): SearchSelectOption[] {
	const typeColumns: ColumnInfo[] = [];
	const nameColumns: ColumnInfo[] = [];
	const restColumns: ColumnInfo[] = [];
	for (const column of columns) {
		if (isTimeTypeColumn(column)) typeColumns.push(column);
		else if (matchesColumnTimeName(column)) nameColumns.push(column);
		else restColumns.push(column);
	}
	const sortByName = (list: ColumnInfo[]) => [...list].sort((first, second) => first.name.localeCompare(second.name));
	const toOption = (column: ColumnInfo): SearchSelectOption => {
		const value = isInternal ? column.name : `main.${column.name}`;
		return {
			value,
			label: column.comment ? `${value} · ${column.comment}` : value,
		};
	};
	return [...sortByName(typeColumns), ...sortByName(nameColumns), ...sortByName(restColumns)].map(toOption);
}

function ensureSearchOption(options: SearchSelectOption[], value: string, label?: string): SearchSelectOption[] {
	const trimmed = value.trim();
	if (!trimmed || options.some((option) => option.value === trimmed)) return options;
	return [{ value: trimmed, label: label ?? trimmed }, ...options];
}

function fieldBelongsToColumns(field: string, columns: ColumnInfo[]): boolean {
	const trimmed = field.trim();
	if (!trimmed) return true;
	const columnName = trimmed.startsWith("main.") ? trimmed.slice("main.".length) : trimmed;
	if (columnName.includes(".")) return false;
	return columns.some((column) => column.name === columnName);
}

function resolveFieldTableTarget(
	field: string,
	mainTableName: string,
	joins: FilterJoin[],
): { tableName: string; field: string } | null {
	const trimmed = field.trim();
	if (!trimmed || !mainTableName) return null;
	const dotIndex = trimmed.indexOf(".");
	if (dotIndex < 0) return { tableName: mainTableName, field: trimmed };
	const alias = trimmed.slice(0, dotIndex);
	const column = trimmed.slice(dotIndex + 1);
	if (!column) return null;
	if (alias === "main") return { tableName: mainTableName, field: column };
	const join = joins.find((item) => item.alias.trim() === alias && item.table.trim() !== "");
	if (join) return { tableName: join.table.trim(), field: column };
	return { tableName: mainTableName, field: trimmed };
}

function updateManualKeySet(
	setter: (updater: (previous: Set<string>) => Set<string>) => void,
	key: string,
	manual: boolean,
) {
	setter((previous) => {
		const next = new Set(previous);
		if (manual) next.add(key);
		else next.delete(key);
		return next;
	});
}

function validateMetricAggregationDraft(aggregation: AggregationDraft[]): string | null {
	if (aggregation.length === 0) return "至少需要配置一个聚合";
	for (const [index, item] of aggregation.entries()) {
		if (item.type !== "COUNT" && !item.field.trim()) {
			return `第 ${index + 1} 个聚合（${item.type}）需要填写字段`;
		}
	}
	return null;
}

function validateMetricConfigDraft(values: MetricFormValues): string | null {
	if (!values.dataSourceId) return "请选择数据源";
	if (!values.mainTableName.trim()) return "请填写主表名";
	if (!values.searchTimeField.trim()) return "请填写时间字段";
	const aggregationError = validateMetricAggregationDraft(values.aggregation);
	if (aggregationError) return aggregationError;
	for (const [index, group] of values.groups.entries()) {
		if (!group.field.trim()) return `第 ${index + 1} 个分组字段不能为空`;
	}
	for (const [index, join] of values.joins.entries()) {
		if (!join.table.trim()) return `第 ${index + 1} 个 JOIN 缺少关联表名`;
		if (!join.alias.trim()) return `第 ${index + 1} 个 JOIN 缺少别名`;
		if (!join.on.trim()) return `第 ${index + 1} 个 JOIN 缺少连接条件`;
	}
	const conditionError = validateConditionTree(values.conditions);
	if (conditionError) return conditionError;
	const start = values.timeRangeStart.trim();
	const end = values.timeRangeEnd.trim();
	if (!start || !end) return "请选择默认时间范围的开始与结束日期";
	if (start > end) return "默认时间范围的开始日期不能晚于结束日期";
	return null;
}

function validateMetricFormValues(values: MetricFormValues): string | null {
	if (!values.name.trim()) return "请填写指标名称";
	return validateMetricConfigDraft(values);
}

function buildMetricConfigFromForm(values: MetricFormValues): MetricConfig {
	const aggregation: Aggregation[] = values.aggregation.map((item) =>
		item.type === "COUNT" ? { type: item.type } : { type: item.type, field: item.field.trim() },
	);
	const conditions = compactConditionNode(values.conditions);
	const total: TotalConfig[] = TOTAL_VARIANT_OPTIONS.flatMap((option) => {
		const strategy = values.total[option.value];
		return strategy === "unset" ? [] : [{ variant: option.value, strategy }];
	});
	const config: MetricConfig = {
		dataSourceId: values.dataSourceId,
		mainTableName: values.mainTableName.trim(),
		searchTimeField: values.searchTimeField.trim(),
		groups: values.groups.map((group) => ({
			field: group.field.trim(),
			groupMappingId: group.groupMappingId,
			forceFill: group.forceFill,
		})),
		aggregation,
		filter: {
			joins: values.joins.map((join) => ({
				type: join.type,
				table: join.table.trim(),
				alias: join.alias.trim(),
				on: join.on.trim(),
			})),
			...(conditions ? { conditions } : {}),
		},
		defaultTimeRange: {
			startTime: values.timeRangeStart.trim(),
			endTime: values.timeRangeEnd.trim(),
		},
	};
	if (total.length > 0) config.total = total;
	return config;
}

/**
 * 指标新建 / 编辑弹窗。
 *
 * 数据源、主表、时间字段与聚合字段会在仅有唯一候选或仍是空值时自动预选(schema 可读时);
 * 字段控件优先可搜索下拉,仍保留手动输入兜底。聚合、分组、JOIN、条件树全部可增删;
 * 「预览」按当前表单配置试跑,只在手动点击时请求,保存前不落库。
 */
export function BiMetricForm({
	editing,
	pending,
	error,
	onCancel,
	onSubmit,
}: {
	editing: MetricRow | null;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: (input: MetricInput) => void;
}) {
	const [values, setValues] = useState<MetricFormValues>(() =>
		editing ? metricToFormValues(editing) : emptyMetricFormValues(),
	);
	const [localError, setLocalError] = useState<string | null>(null);
	const [previewInputError, setPreviewInputError] = useState<string | null>(null);
	const [tableInputMode, setTableInputMode] = useState(false);
	const [timeFieldInputMode, setTimeFieldInputMode] = useState(false);
	const [manualAggregationKeys, setManualAggregationKeys] = useState<Set<string>>(() => new Set());
	const [manualGroupKeys, setManualGroupKeys] = useState<Set<string>>(() => new Set());
	const [joinsOpen, setJoinsOpen] = useState(() => (editing?.config.filter?.joins?.length ?? 0) > 0);
	const [totalCustomOpen, setTotalCustomOpen] = useState(() => hasCustomTotalStrategies(values.total));
	const [customTimeRangeMode, setCustomTimeRangeMode] = useState(false);
	const aggregationKeys = useStableKeys(values.aggregation.length, "bi-metric-aggregation");
	const groupKeys = useStableKeys(values.groups.length, "bi-metric-group");
	const joinKeys = useStableKeys(values.joins.length, "bi-metric-join");
	const tableListId = useId();
	const columnListId = useId();

	const dataSourceQuery = useQuery(biApi.dataSources.all.queryOptions());
	const groupMappingQuery = useQuery(biApi.groupMappings.all.queryOptions());
	const schemaQuery = useQuery({
		...biApi.dataSources.schema.queryOptions(values.dataSourceId),
		enabled: Boolean(values.dataSourceId),
	});
	const previewMutation = useMutation(biApi.metrics.preview.mutationOptions());

	const dataSources = useMemo(() => dataSourceQuery.data ?? [], [dataSourceQuery.data]);
	const groupMappings = useMemo(() => groupMappingQuery.data ?? [], [groupMappingQuery.data]);
	const tables = useMemo(() => schemaQuery.data?.tables ?? [], [schemaQuery.data]);
	const mainTableName = values.mainTableName.trim();
	const selectedSource = dataSources.find((source) => source.id === values.dataSourceId);
	const isInternalDataset = selectedSource ? isInternalDataSourceType(selectedSource.sourceType) : false;
	const orderedDataSources = useMemo(
		() =>
			[...dataSources].sort(
				(first, second) =>
					Number(isInternalDataSourceType(first.sourceType)) - Number(isInternalDataSourceType(second.sourceType)),
			),
		[dataSources],
	);
	const selectedTable = useMemo(() => tables.find((table) => table.name === mainTableName), [tables, mainTableName]);
	const mainColumns = useMemo(() => selectedTable?.columns ?? [], [selectedTable]);
	const presetRanges = useMemo(() => buildTimeRangePresetValues(new Date()), []);
	const matchedTimeRangePreset = useMemo<TimeRangePresetSelection>(() => {
		if (customTimeRangeMode) return "custom";
		for (const key of TIME_RANGE_PRESET_KEYS) {
			const range = presetRanges[key];
			if (values.timeRangeStart === range.startTime && values.timeRangeEnd === range.endTime) return key;
		}
		return "custom";
	}, [customTimeRangeMode, presetRanges, values.timeRangeStart, values.timeRangeEnd]);

	const dataSourceOptions = useMemo<SearchSelectOption[]>(() => {
		const options = orderedDataSources.map((source) => ({
			value: source.id,
			label: `${source.name} · ${sourceTypeLabel(source.sourceType)}`,
		}));
		if (values.dataSourceId && !options.some((option) => option.value === values.dataSourceId)) {
			options.unshift({
				value: values.dataSourceId,
				label: `未找到数据源（${values.dataSourceId.slice(0, 8)}…）`,
			});
		}
		return options;
	}, [orderedDataSources, values.dataSourceId]);

	const tableOptions = useMemo<SearchSelectOption[]>(() => {
		const options = tables.map((table) => ({
			value: table.name,
			label: table.comment ? `${table.name} · ${table.comment}` : table.name,
		}));
		return ensureSearchOption(options, mainTableName);
	}, [tables, mainTableName]);

	const timeFieldOptions = useMemo(
		() => buildTimeFieldOptions(mainColumns, isInternalDataset),
		[mainColumns, isInternalDataset],
	);

	const fieldOptions = useMemo<SearchSelectOption[]>(() => {
		const options: SearchSelectOption[] = [];
		const pushColumns = (columns: ColumnInfo[], prefix: string) => {
			for (const column of columns) {
				const value = prefix ? `${prefix}.${column.name}` : column.name;
				options.push({
					value,
					label: column.comment ? `${value} · ${column.comment}` : value,
				});
			}
		};
		if (selectedTable) pushColumns(selectedTable.columns, isInternalDataset ? "" : "main");
		if (!isInternalDataset) {
			const seenAliases = new Set<string>();
			for (const join of values.joins) {
				const alias = join.alias.trim();
				const tableName = join.table.trim();
				if (!alias || seenAliases.has(alias)) continue;
				const table = tables.find((item) => item.name === tableName);
				if (!table) continue;
				seenAliases.add(alias);
				pushColumns(table.columns, alias);
			}
		}
		return options;
	}, [selectedTable, isInternalDataset, values.joins, tables]);

	useEffect(() => {
		if (editing) return;
		if (!dataSourceQuery.isSuccess) return;
		if (dataSources.length !== 1) return;
		const onlyId = dataSources[0].id;
		setValues((previous) => (previous.dataSourceId ? previous : { ...previous, dataSourceId: onlyId }));
	}, [editing, dataSourceQuery.isSuccess, dataSources]);

	useEffect(() => {
		if (!schemaQuery.isSuccess) return;
		if (tables.length !== 1) return;
		const onlyName = tables[0].name;
		setValues((previous) => (previous.mainTableName.trim() ? previous : { ...previous, mainTableName: onlyName }));
	}, [schemaQuery.isSuccess, tables]);

	useEffect(() => {
		if (!selectedSource || mainColumns.length === 0) return;
		const autoField = pickAutoTimeField(mainColumns, isInternalDataset);
		if (!autoField) return;
		setValues((previous) => (previous.searchTimeField.trim() ? previous : { ...previous, searchTimeField: autoField }));
	}, [selectedSource, mainColumns, isInternalDataset]);

	useEffect(() => {
		if (!selectedSource || mainColumns.length === 0) return;
		const autoField = pickAutoNumericField(mainColumns, isInternalDataset);
		if (!autoField) return;
		setValues((previous) => {
			let changed = false;
			const aggregation = previous.aggregation.map((item) => {
				if (item.type === "COUNT" || item.field.trim()) return item;
				changed = true;
				return { ...item, field: autoField };
			});
			return changed ? { ...previous, aggregation } : previous;
		});
	}, [selectedSource, mainColumns, isInternalDataset]);

	useEffect(() => {
		if (values.joins.length > 0) setJoinsOpen(true);
	}, [values.joins.length]);

	function patchMetricFormValues(updater: (previous: MetricFormValues) => MetricFormValues) {
		setLocalError(null);
		setPreviewInputError(null);
		previewMutation.reset();
		setValues(updater);
	}

	function changeMetricField(patch: Partial<MetricFormValues>) {
		patchMetricFormValues((previous) => ({ ...previous, ...patch }));
	}

	function changeMetricDataSource(nextId: string) {
		if (nextId === values.dataSourceId) return;
		setTableInputMode(false);
		setTimeFieldInputMode(false);
		setManualAggregationKeys(new Set());
		setManualGroupKeys(new Set());
		setJoinsOpen(false);
		patchMetricFormValues((previous) => ({
			...previous,
			dataSourceId: nextId,
			mainTableName: "",
			searchTimeField: "",
			joins: [],
		}));
	}

	function changeMetricMainTable(nextName: string) {
		if (nextName === values.mainTableName) return;
		const nextTable = tables.find((table) => table.name === nextName);
		const nextColumns = nextTable?.columns ?? [];
		patchMetricFormValues((previous) => ({
			...previous,
			mainTableName: nextName,
			searchTimeField: "",
			aggregation: previous.aggregation.map((item) =>
				item.type === "COUNT"
					? item
					: { ...item, field: fieldBelongsToColumns(item.field, nextColumns) ? item.field : "" },
			),
		}));
	}

	function changeMetricAggregation(index: number, patch: Partial<AggregationDraft>) {
		const autoField = pickAutoNumericField(mainColumns, isInternalDataset);
		patchMetricFormValues((previous) => {
			const current = previous.aggregation[index];
			if (!current) return previous;
			const nextItem = { ...current, ...patch };
			if (patch.type && patch.type !== "COUNT" && !nextItem.field.trim() && autoField) {
				nextItem.field = autoField;
			}
			return {
				...previous,
				aggregation: previous.aggregation.map((item, itemIndex) => (itemIndex === index ? nextItem : item)),
			};
		});
	}

	function addMetricAggregation() {
		const autoField = pickAutoNumericField(mainColumns, isInternalDataset);
		patchMetricFormValues((previous) => ({
			...previous,
			aggregation: [...previous.aggregation, { type: "SUM", field: autoField }],
		}));
	}

	function removeMetricAggregation(index: number) {
		patchMetricFormValues((previous) => ({
			...previous,
			aggregation: previous.aggregation.filter((_, itemIndex) => itemIndex !== index),
		}));
	}

	function changeMetricGroup(index: number, patch: Partial<MetricGroup>) {
		patchMetricFormValues((previous) => ({
			...previous,
			groups: previous.groups.map((group, groupIndex) => (groupIndex === index ? { ...group, ...patch } : group)),
		}));
	}

	function addMetricGroup() {
		patchMetricFormValues((previous) => ({
			...previous,
			groups: [...previous.groups, { field: "", groupMappingId: "", forceFill: false }],
		}));
	}

	function removeMetricGroup(index: number) {
		patchMetricFormValues((previous) => ({
			...previous,
			groups: previous.groups.filter((_, groupIndex) => groupIndex !== index),
		}));
	}

	function changeMetricJoin(index: number, patch: Partial<FilterJoin>) {
		patchMetricFormValues((previous) => ({
			...previous,
			joins: previous.joins.map((join, joinIndex) => (joinIndex === index ? { ...join, ...patch } : join)),
		}));
	}

	function addMetricJoin() {
		if (isInternalDataset) return;
		patchMetricFormValues((previous) => ({
			...previous,
			joins: [...previous.joins, { type: "LEFT JOIN", table: "", alias: "", on: "" }],
		}));
	}

	function removeMetricJoin(index: number) {
		patchMetricFormValues((previous) => ({
			...previous,
			joins: previous.joins.filter((_, joinIndex) => joinIndex !== index),
		}));
	}

	function changeMetricTotalEnabled(enabled: boolean) {
		patchMetricFormValues((previous) => ({
			...previous,
			total: enabled ? defaultTotalStrategies() : emptyTotalStrategies(),
		}));
	}

	function changeMetricTotalStrategy(variant: TotalVariant, strategy: TotalStrategyDraft) {
		patchMetricFormValues((previous) => ({
			...previous,
			total: { ...previous.total, [variant]: strategy },
		}));
	}

	function changeMetricTimeRangePreset(next: string) {
		if (next === "custom") {
			setCustomTimeRangeMode(true);
			if (!values.timeRangeStart.trim() || !values.timeRangeEnd.trim()) {
				const today = formatLocalDate(new Date());
				changeMetricField({
					timeRangeStart: values.timeRangeStart.trim() || today,
					timeRangeEnd: values.timeRangeEnd.trim() || today,
				});
			}
			return;
		}
		if (!TIME_RANGE_PRESET_KEYS.includes(next as TimeRangePresetKey)) return;
		setCustomTimeRangeMode(false);
		const range = presetRanges[next as TimeRangePresetKey];
		changeMetricField({ timeRangeStart: range.startTime, timeRangeEnd: range.endTime });
	}

	function runMetricPreview() {
		if (previewMutation.isPending) return;
		setLocalError(null);
		setPreviewInputError(null);
		const configError = validateMetricConfigDraft(values);
		if (configError) {
			previewMutation.reset();
			setPreviewInputError(configError);
			return;
		}
		previewMutation.mutate({
			config: buildMetricConfigFromForm(values),
			timeRange: {
				startTime: values.timeRangeStart.trim(),
				endTime: values.timeRangeEnd.trim(),
			},
		});
	}

	function submitMetricForm(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (pending) return;
		setLocalError(null);
		const validationError = validateMetricFormValues(values);
		if (validationError) {
			setLocalError(validationError);
			return;
		}
		onSubmit({
			name: values.name.trim(),
			description: values.description.trim(),
			config: buildMetricConfigFromForm(values),
			share: values.share ? 1 : 0,
			status: values.status ? 1 : 0,
		});
	}

	function mainTableHint(): string {
		if (!values.dataSourceId) return "先选择数据源，再选择或填写主表名。";
		if (schemaQuery.isPending) {
			return isInternalDataset ? "正在读取内置数据集的字段定义…" : "正在读取该数据源的表结构…";
		}
		if (schemaQuery.isError) {
			return isInternalDataset
				? `未能读取字段定义：${toApiError(schemaQuery.error).message}；确认引用的数据系统资源仍然存在后可重试。`
				: `未能读取表结构：${toApiError(schemaQuery.error).message}；可直接手动填写表名，或检查数据源连接后重新打开弹窗。`;
		}
		if (tables.length === 0) {
			return isInternalDataset
				? "该内置数据集没有返回虚拟表，可直接手动填写表名。"
				: "该数据源没有返回可选的表，可直接手动填写表名。";
		}
		if (isInternalDataset) {
			return tables.length === 1
				? `内置数据集虚拟表为 ${tables[0].name}，已自动填入。`
				: `共 ${tables.length} 个虚拟数据集可选。`;
		}
		if (tables.length === 1) {
			return `只有一张表 ${tables[0].name}，已自动填入；找不到时点「手动输入」直接填表名。`;
		}
		return `共 ${tables.length} 张表可选；找不到时点「手动输入」直接填表名。`;
	}

	function dataSourceHint(): string {
		if (dataSourceQuery.isPending) return "正在读取数据源列表…";
		if (dataSourceQuery.isError) {
			return `数据源列表读取失败：${toApiError(dataSourceQuery.error).message}；请刷新重试或到「数据源」页检查。`;
		}
		if (dataSources.length === 0) return "还没有可用数据源，请先到「数据源」页新建。";
		if (dataSources.length === 1) {
			return "只有一个可用数据源，已自动选中；主表、字段候选与查询都基于该数据源执行。";
		}
		if (isInternalDataset) {
			return "内置数据集的字段直接来自数据系统字段定义，主表与时间字段从上方选择。";
		}
		return "主表、字段候选与查询都基于该数据源执行。";
	}

	function timeFieldHint(): string {
		if (!isInternalDataset) {
			return "用于限定本期 / 同期 / 上期区间的主表时间列，如 main.created_at；写裸字段 created_at 等价。";
		}
		const available = new Set(mainColumns.map((column) => column.name));
		const candidates = ["created_at", "updated_at", "source_time"].filter((name) => available.has(name));
		if (!values.searchTimeField.trim() && candidates.length > 0) {
			return `内置数据集写裸字段名（不带 main. 前缀）；可用时间字段：${candidates.join(" / ")}。`;
		}
		return "内置数据集写裸字段名（不带 main. 前缀），如 created_at 或 updated_at。";
	}

	function groupMappingHint(): string {
		if (groupMappingQuery.isPending) return "正在读取分组映射…";
		if (groupMappingQuery.isError) {
			return `分组映射读取失败：${toApiError(groupMappingQuery.error).message}；暂只能选择不映射。`;
		}
		if (groupMappings.length === 0) return "还没有分组映射，可到「分组映射」页新建后再绑定。";
		return "可空（不映射）；绑定后按映射的目标值归并分组。";
	}

	const displayError = localError ?? error;
	const displayPreviewError =
		previewInputError ?? (previewMutation.isError ? toApiError(previewMutation.error).message : null);
	const tableSelectAvailable = tables.length > 0 && !tableInputMode;
	const timeFieldSelectAvailable = mainColumns.length > 0 && !timeFieldInputMode;
	const dataSourceEmpty = dataSourceQuery.isSuccess && dataSources.length === 0;
	const totalEnabled = TOTAL_VARIANT_OPTIONS.some((option) => values.total[option.value] !== "unset");
	const timeRangeInvalid =
		Boolean(values.timeRangeStart.trim()) &&
		Boolean(values.timeRangeEnd.trim()) &&
		values.timeRangeStart > values.timeRangeEnd;

	return (
		<Dialog
			open
			onOpenChange={(next) => {
				if (!next && !pending) onCancel();
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-4xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">{editing ? `编辑指标 · ${editing.name}` : "新增指标"}</DialogTitle>
					<DialogDescription>
						{isInternalDataset
							? "字段直接来自数据系统字段定义，主表与时间字段从上方选择；字段填裸字段名（不带 main. 前缀），内置数据集不支持跨表关联。预览只在点击时请求，不落库。"
							: "配置数据源、主表、聚合、分组与筛选条件。字段可写裸字段或 `别名.字段`；主表别名为 `main`，后端会给裸字段补全。预览只在点击时请求，不落库。"}
					</DialogDescription>
				</DialogHeader>

				<form className="contents" onSubmit={submitMetricForm}>
					<DialogBody className="flex flex-col gap-1 pr-1">
						{dataSourceEmpty ? (
							<Alert variant="info" title="还没有可用数据源" className="mb-2 shrink-0">
								指标需要基于数据源的表结构配置。
								<Link to="/bi/sources" className="ml-1 font-medium text-primary underline-offset-4 hover:underline">
									去数据源页新建连接
								</Link>
							</Alert>
						) : null}

						<section className="space-y-1 pb-1">
							<h3 className="font-heading text-sm font-semibold text-foreground">基本信息</h3>
							<DetailRow label="名称" htmlFor="bi-metric-name" align="center">
								<Input
									id="bi-metric-name"
									value={values.name}
									className="h-8 text-sm"
									placeholder="如 华东销售额…"
									autoComplete="off"
									maxLength={128}
									onChange={(event) => changeMetricField({ name: event.target.value })}
								/>
							</DetailRow>
							<DetailRow label="说明" htmlFor="bi-metric-description" align="center">
								<Input
									id="bi-metric-description"
									value={values.description}
									className="h-8 text-sm"
									placeholder="这个指标统计什么…"
									autoComplete="off"
									maxLength={2000}
									onChange={(event) => changeMetricField({ description: event.target.value })}
								/>
							</DetailRow>
							<DetailRow label="共享" align="center" hint="共享后其他有权限的用户可以查看并引用该指标。">
								<Switch
									aria-label="共享指标"
									checked={values.share}
									label={values.share ? "已共享" : "私有"}
									onCheckedChange={(next) => changeMetricField({ share: next })}
								/>
							</DetailRow>
							<DetailRow label="状态" align="center" hint="停用后不再作为新报表与报告的候选。">
								<Switch
									aria-label="启用指标"
									checked={values.status}
									label={values.status ? "启用" : "停用"}
									onCheckedChange={(next) => changeMetricField({ status: next })}
								/>
							</DetailRow>
						</section>

						<section className="space-y-1 border-t border-border pt-3">
							<h3 className="font-heading text-sm font-semibold text-foreground">数据源与主表</h3>
							<DetailRow label="数据源" align="center" hint={dataSourceHint()}>
								<SearchSelect
									label="数据源"
									value={values.dataSourceId || undefined}
									onValueChange={(next) => changeMetricDataSource(next)}
									options={dataSourceOptions}
									placeholder={dataSourceQuery.isPending ? "读取数据源…" : "选择数据源"}
									emptyText="无匹配数据源"
									disabled={dataSourceQuery.isPending || dataSources.length === 0}
									loading={dataSourceQuery.isPending}
								/>
							</DetailRow>

							<DetailRow label="主表" align="center" hint={mainTableHint()}>
								{tableSelectAvailable ? (
									<div className="flex flex-wrap items-center gap-2">
										<div className="min-w-0 flex-1 sm:max-w-72">
											<SearchSelect
												label="主表"
												value={mainTableName || undefined}
												onValueChange={(next) => changeMetricMainTable(next)}
												options={tableOptions}
												placeholder="选择主表"
												emptyText="无匹配表"
												disabled={schemaQuery.isPending}
											/>
										</div>
										<ActionButton onClick={() => setTableInputMode(true)}>手动输入</ActionButton>
									</div>
								) : (
									<div className="flex flex-wrap items-center gap-2">
										<Input
											id="bi-metric-main-table"
											value={values.mainTableName}
											list={tableListId}
											className="h-8 min-w-0 font-mono text-xs sm:max-w-72"
											placeholder="如 orders"
											autoComplete="off"
											translate="no"
											spellCheck={false}
											onChange={(event) => changeMetricField({ mainTableName: event.target.value })}
										/>
										{tables.length > 0 ? (
											<ActionButton onClick={() => setTableInputMode(false)}>从列表选择</ActionButton>
										) : null}
									</div>
								)}
							</DetailRow>
							<datalist id={tableListId}>
								{tables.map((table) => (
									<option key={table.name} value={table.name}>
										{table.comment || table.name}
									</option>
								))}
							</datalist>
							<datalist id={columnListId}>
								{mainColumns.map((column) => (
									<option key={column.name} value={isInternalDataset ? column.name : `main.${column.name}`}>
										{column.comment ? `${column.name} · ${column.comment}` : column.name}
									</option>
								))}
							</datalist>

							<DetailRow label="时间字段" align="center" hint={timeFieldHint()}>
								{timeFieldSelectAvailable ? (
									<div className="flex flex-wrap items-center gap-2">
										<div className="min-w-0 flex-1 sm:max-w-72">
											<SearchSelect
												label="时间字段"
												value={values.searchTimeField.trim() || undefined}
												onValueChange={(next) => changeMetricField({ searchTimeField: next })}
												options={ensureSearchOption(timeFieldOptions, values.searchTimeField)}
												placeholder="选择时间字段"
												emptyText="无匹配字段"
											/>
										</div>
										<ActionButton onClick={() => setTimeFieldInputMode(true)}>手动输入</ActionButton>
									</div>
								) : (
									<div className="flex flex-wrap items-center gap-2">
										<Input
											id="bi-metric-time-field"
											value={values.searchTimeField}
											list={columnListId}
											className="h-8 min-w-0 font-mono text-xs sm:max-w-72"
											placeholder={isInternalDataset ? "created_at 或 updated_at" : "main.created_at"}
											autoComplete="off"
											translate="no"
											spellCheck={false}
											onChange={(event) => changeMetricField({ searchTimeField: event.target.value })}
										/>
										{mainColumns.length > 0 ? (
											<ActionButton onClick={() => setTimeFieldInputMode(false)}>从列表选择</ActionButton>
										) : null}
									</div>
								)}
							</DetailRow>
						</section>

						<section className="space-y-3 border-t border-border pt-3">
							<div className="space-y-0.5">
								<h3 className="font-heading text-sm font-semibold text-foreground">聚合与分组</h3>
								<p className="text-xs text-muted-foreground">
									聚合决定指标值，分组决定按哪些维度拆分；分组绑定映射后按目标值归并。
								</p>
							</div>

							<div className="space-y-2">
								<div className="flex flex-wrap items-center justify-between gap-2">
									<div className="space-y-0.5">
										<h4 className="text-xs font-medium text-muted-foreground">聚合</h4>
										<p className="text-xs text-muted-foreground">
											至少保留 1 条；查询以第 1 条聚合作为指标值，COUNT 不需要字段。
										</p>
									</div>
									<ActionButton onClick={addMetricAggregation}>添加聚合</ActionButton>
								</div>
								<div className="space-y-1.5">
									{values.aggregation.map((item, index) => {
										const key = aggregationKeys[index];
										const manual = manualAggregationKeys.has(key);
										const selectAvailable = fieldOptions.length > 0 && !manual;
										return (
											<div
												key={key}
												className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[7.5rem_minmax(0,1fr)_auto] sm:items-center"
											>
												<Select
													value={item.type}
													onValueChange={(next) => changeMetricAggregation(index, { type: nextAggregationType(next) })}
												>
													<SelectTrigger
														aria-label={`第 ${index + 1} 个聚合的类型`}
														className="h-8 w-full min-w-0 text-xs"
													>
														<SelectValue>{aggregationTypeLabel(item.type)}</SelectValue>
													</SelectTrigger>
													<SelectContent alignItemWithTrigger={false} align="start">
														{AGGREGATION_TYPE_OPTIONS.map((option) => (
															<SelectItem key={option.value} value={option.value}>
																{option.label}
															</SelectItem>
														))}
													</SelectContent>
												</Select>
												{item.type === "COUNT" ? (
													<span className="flex h-8 items-center px-1 text-xs text-muted-foreground">
														统计行数，不需要字段
													</span>
												) : (
													<div className="flex min-w-0 items-center gap-1.5">
														{selectAvailable ? (
															<>
																<div className="min-w-0 flex-1">
																	<SearchSelect
																		label={`第 ${index + 1} 个聚合的字段`}
																		value={item.field.trim() || undefined}
																		onValueChange={(next) => changeMetricAggregation(index, { field: next })}
																		options={ensureSearchOption(fieldOptions, item.field)}
																		placeholder="选择聚合字段"
																		emptyText="无匹配字段"
																	/>
																</div>
																<ActionButton onClick={() => updateManualKeySet(setManualAggregationKeys, key, true)}>
																	手动输入
																</ActionButton>
															</>
														) : (
															<>
																<Input
																	aria-label={`第 ${index + 1} 个聚合的字段`}
																	value={item.field}
																	list={columnListId}
																	placeholder={isInternalDataset ? "字段，如 amount" : "字段，如 main.amount"}
																	className="h-8 min-w-0 flex-1 font-mono text-xs"
																	autoComplete="off"
																	translate="no"
																	spellCheck={false}
																	onChange={(event) => changeMetricAggregation(index, { field: event.target.value })}
																/>
																{fieldOptions.length > 0 ? (
																	<ActionButton
																		onClick={() => updateManualKeySet(setManualAggregationKeys, key, false)}
																	>
																		从列表选择
																	</ActionButton>
																) : null}
															</>
														)}
													</div>
												)}
												<ActionButton
													tone="danger"
													disabled={values.aggregation.length <= 1}
													aria-label={`删除第 ${index + 1} 个聚合`}
													onClick={() => removeMetricAggregation(index)}
												>
													删除
												</ActionButton>
											</div>
										);
									})}
								</div>
							</div>

							<div className="space-y-2">
								<div className="flex flex-wrap items-center justify-between gap-2">
									<div className="space-y-0.5">
										<h4 className="text-xs font-medium text-muted-foreground">分组</h4>
										<p className="text-xs text-muted-foreground">
											未配置分组字段时只输出整表的一个聚合值；强制补齐仅在绑定分组映射后生效。
										</p>
									</div>
									<ActionButton onClick={addMetricGroup}>添加分组</ActionButton>
								</div>
								{values.groups.length === 0 ? (
									<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
										还没有分组字段。需要按地区、渠道等维度拆分时点「添加分组」。
									</p>
								) : (
									<div className="space-y-1.5">
										{values.groups.map((group, index) => {
											const key = groupKeys[index];
											const manual = manualGroupKeys.has(key);
											const selectAvailable = fieldOptions.length > 0 && !manual;
											const sampleTarget = resolveFieldTableTarget(group.field, mainTableName, values.joins);
											return (
												<div
													key={key}
													className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[minmax(0,1fr)_minmax(0,11rem)_auto_auto] sm:items-center"
												>
													<div className="flex min-w-0 items-center gap-1.5">
														{selectAvailable ? (
															<>
																<div className="min-w-0 flex-1">
																	<SearchSelect
																		label={`第 ${index + 1} 个分组字段`}
																		value={group.field.trim() || undefined}
																		onValueChange={(next) => changeMetricGroup(index, { field: next })}
																		options={ensureSearchOption(fieldOptions, group.field)}
																		placeholder="选择分组字段"
																		emptyText="无匹配字段"
																	/>
																</div>
																<ActionButton onClick={() => updateManualKeySet(setManualGroupKeys, key, true)}>
																	手动输入
																</ActionButton>
															</>
														) : (
															<>
																<Input
																	aria-label={`第 ${index + 1} 个分组字段`}
																	value={group.field}
																	list={columnListId}
																	placeholder={isInternalDataset ? "分组字段，如 region" : "分组字段，如 main.region"}
																	className="h-8 min-w-0 flex-1 font-mono text-xs"
																	autoComplete="off"
																	translate="no"
																	spellCheck={false}
																	onChange={(event) => changeMetricGroup(index, { field: event.target.value })}
																/>
																{fieldOptions.length > 0 ? (
																	<ActionButton onClick={() => updateManualKeySet(setManualGroupKeys, key, false)}>
																		从列表选择
																	</ActionButton>
																) : null}
															</>
														)}
														<FieldSamplePopover
															dataSourceId={values.dataSourceId}
															tableName={sampleTarget?.tableName ?? ""}
															field={sampleTarget?.field ?? ""}
														/>
													</div>
													<Select
														value={group.groupMappingId || GROUP_MAPPING_NONE}
														onValueChange={(next) =>
															changeMetricGroup(
																index,
																next === GROUP_MAPPING_NONE
																	? { groupMappingId: "", forceFill: false }
																	: { groupMappingId: String(next ?? "") },
															)
														}
													>
														<SelectTrigger
															aria-label={`第 ${index + 1} 个分组的分组映射`}
															className="h-8 w-full min-w-0 text-xs"
														>
															<SelectValue>
																{group.groupMappingId
																	? (groupMappings.find((mapping) => mapping.id === group.groupMappingId)?.name ??
																		"未知分组映射")
																	: "不映射"}
															</SelectValue>
														</SelectTrigger>
														<SelectContent alignItemWithTrigger={false} align="start">
															<SelectItem value={GROUP_MAPPING_NONE}>不映射</SelectItem>
															{groupMappings.map((mapping) => (
																<SelectItem key={mapping.id} value={mapping.id}>
																	{mapping.name}
																</SelectItem>
															))}
														</SelectContent>
													</Select>
													<Switch
														aria-label={`第 ${index + 1} 个分组强制补齐`}
														checked={group.forceFill}
														disabled={!group.groupMappingId}
														label="强制补齐"
														onCheckedChange={(next) => changeMetricGroup(index, { forceFill: next })}
													/>
													<ActionButton
														tone="danger"
														aria-label={`删除第 ${index + 1} 个分组`}
														onClick={() => removeMetricGroup(index)}
													>
														删除
													</ActionButton>
												</div>
											);
										})}
									</div>
								)}
								{values.groups.length > 0 ? (
									<p className="text-xs text-muted-foreground">{groupMappingHint()}</p>
								) : null}
							</div>
						</section>

						<section className="space-y-2 border-t border-border pt-3">
							<div className="space-y-0.5">
								<h3 className="font-heading text-sm font-semibold text-foreground">筛选条件</h3>
								<p className="text-xs text-muted-foreground">
									配置数据筛选规则，支持多条件组合（AND/OR）；空条件组不参与筛选。
								</p>
							</div>

							<Collapsible open={joinsOpen} onOpenChange={setJoinsOpen} className="space-y-1.5">
								{!isInternalDataset ? (
									<div className="flex flex-wrap items-center justify-between gap-2">
										<CollapsibleTrigger className="group inline-flex items-center gap-1 rounded-sm text-xs font-medium text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary">
											<ChevronRight
												className="size-3.5 transition-transform group-data-[panel-open]:rotate-90"
												aria-hidden="true"
											/>
											关联表（可选）
											{values.joins.length > 0 ? <span className="tabular-nums">· {values.joins.length}</span> : null}
										</CollapsibleTrigger>
										{joinsOpen ? <ActionButton onClick={addMetricJoin}>新增 JOIN</ActionButton> : null}
									</div>
								) : (
									<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
										内置数据集不支持跨表关联，JOIN 区块已停用。
									</p>
								)}
								{!isInternalDataset ? (
									<CollapsibleContent>
										<div className="space-y-1.5 pt-1.5">
											{values.joins.length === 0 ? (
												<p className="rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
													未配置关联表时只查询主表；需要跨表取字段时点「新增 JOIN」。
												</p>
											) : (
												<div className="space-y-1.5">
													{values.joins.map((join, index) => (
														<div
															key={joinKeys[index]}
															className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[8.5rem_minmax(0,1fr)_7rem_minmax(0,1.3fr)_auto] sm:items-center"
														>
															<Select
																value={String(join.type || "LEFT JOIN")}
																onValueChange={(next) => changeMetricJoin(index, { type: nextJoinType(next) })}
															>
																<SelectTrigger
																	aria-label={`第 ${index + 1} 个 JOIN 的类型`}
																	className="h-8 w-full min-w-0 text-xs"
																>
																	<SelectValue>{String(join.type || "LEFT JOIN")}</SelectValue>
																</SelectTrigger>
																<SelectContent alignItemWithTrigger={false} align="start">
																	{JOIN_TYPE_OPTIONS.map((option) => (
																		<SelectItem key={option.value} value={option.value}>
																			{option.label}
																		</SelectItem>
																	))}
																</SelectContent>
															</Select>
															<Input
																aria-label={`第 ${index + 1} 个 JOIN 的表名`}
																value={join.table}
																list={tableListId}
																placeholder="关联表名"
																className="h-8 min-w-0 font-mono text-xs"
																autoComplete="off"
																translate="no"
																spellCheck={false}
																onChange={(event) => changeMetricJoin(index, { table: event.target.value })}
															/>
															<Input
																aria-label={`第 ${index + 1} 个 JOIN 的别名`}
																value={join.alias}
																placeholder="别名"
																className="h-8 min-w-0 font-mono text-xs"
																autoComplete="off"
																translate="no"
																spellCheck={false}
																onChange={(event) => changeMetricJoin(index, { alias: event.target.value })}
															/>
															<Input
																aria-label={`第 ${index + 1} 个 JOIN 的连接条件`}
																value={join.on}
																placeholder="连接条件,如 u.id = main.user_id"
																className="h-8 min-w-0 font-mono text-xs"
																autoComplete="off"
																translate="no"
																spellCheck={false}
																onChange={(event) => changeMetricJoin(index, { on: event.target.value })}
															/>
															<ActionButton
																tone="danger"
																aria-label={`删除第 ${index + 1} 个 JOIN`}
																onClick={() => removeMetricJoin(index)}
															>
																删除
															</ActionButton>
														</div>
													))}
												</div>
											)}
										</div>
									</CollapsibleContent>
								) : null}
							</Collapsible>

							<div className="space-y-1.5">
								<div className="flex flex-wrap items-center justify-between gap-2">
									<h4 className="text-xs font-medium text-muted-foreground">条件树</h4>
									<span className="text-xs text-muted-foreground">空条件组不参与筛选</span>
								</div>
								<ConditionEditor
									node={values.conditions}
									fieldListId={columnListId}
									onChange={(next) =>
										patchMetricFormValues((previous) => ({
											...previous,
											conditions: isConditionGroup(next) ? next : { logic: "AND", items: [next] },
										}))
									}
								/>
							</div>
						</section>

						<section className="space-y-2 border-t border-border pt-3">
							<div className="space-y-0.5">
								<h3 className="font-heading text-sm font-semibold text-foreground">默认时间范围</h3>
								<p className="text-xs text-muted-foreground">
									预览与报表默认按该区间查询；去年同期与上一周期由后端自动平移，开始日期不能晚于结束日期。
								</p>
							</div>
							<div className="flex flex-wrap items-center gap-2">
								<Select
									value={matchedTimeRangePreset}
									onValueChange={(next) => changeMetricTimeRangePreset(String(next ?? ""))}
								>
									<SelectTrigger aria-label="默认时间范围预设" className="h-8 w-36 text-xs">
										<SelectValue>
											{TIME_RANGE_PRESET_OPTIONS.find((option) => option.value === matchedTimeRangePreset)?.label ??
												"自定义"}
										</SelectValue>
									</SelectTrigger>
									<SelectContent alignItemWithTrigger={false} align="start">
										{TIME_RANGE_PRESET_OPTIONS.map((option) => (
											<SelectItem key={option.value} value={option.value}>
												{option.label}
											</SelectItem>
										))}
									</SelectContent>
								</Select>
								{matchedTimeRangePreset === "custom" ? (
									<DateRangePicker
										value={{ from: values.timeRangeStart, to: values.timeRangeEnd }}
										onChange={(next) =>
											changeMetricField({
												timeRangeStart: next.from ?? "",
												timeRangeEnd: next.to ?? "",
											})
										}
										placeholder="选择自定义日期范围"
										className="w-64"
									/>
								) : (
									<span className="text-xs tabular-nums text-muted-foreground">
										{values.timeRangeStart} 至 {values.timeRangeEnd}
									</span>
								)}
							</div>
							{timeRangeInvalid ? (
								<p role="alert" className="text-xs text-danger-fg">
									开始日期不能晚于结束日期。
								</p>
							) : null}
						</section>

						<section className="space-y-2 border-t border-border pt-3">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<div className="space-y-0.5">
									<h3 className="font-heading text-sm font-semibold text-foreground">合计行</h3>
									<p className="text-xs text-muted-foreground">
										开启后预览与报表末尾显示一行合计值：本期 / 去年同期 / 上期默认求和，同比 / 环比 /
										占比默认不合计；可在「按变体分别调整」里逐项修改（NONE 表示该变体留空）。关闭后不输出合计策略。
									</p>
								</div>
								<Switch
									aria-label="显示合计行"
									checked={totalEnabled}
									label={totalEnabled ? "显示" : "不显示"}
									onCheckedChange={changeMetricTotalEnabled}
								/>
							</div>
							{totalEnabled ? (
								<Collapsible open={totalCustomOpen} onOpenChange={setTotalCustomOpen}>
									<CollapsibleTrigger className="group inline-flex items-center gap-1 rounded-sm text-xs font-medium text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary">
										<ChevronRight
											className="size-3.5 transition-transform group-data-[panel-open]:rotate-90"
											aria-hidden="true"
										/>
										按变体分别调整
									</CollapsibleTrigger>
									<CollapsibleContent>
										<div className="grid gap-x-4 gap-y-1 pt-2 sm:grid-cols-2">
											{TOTAL_VARIANT_OPTIONS.map((option) => (
												<div key={option.value} className="flex items-center justify-between gap-2">
													<span className="text-xs text-muted-foreground">{option.label}</span>
													<Select
														value={values.total[option.value]}
														onValueChange={(next) => changeMetricTotalStrategy(option.value, nextTotalStrategy(next))}
													>
														<SelectTrigger aria-label={`${option.label}合计策略`} className="h-8 w-40 text-xs">
															<SelectValue>{totalStrategyLabel(values.total[option.value])}</SelectValue>
														</SelectTrigger>
														<SelectContent alignItemWithTrigger={false} align="start">
															{TOTAL_STRATEGY_OPTIONS.map((strategy) => (
																<SelectItem key={strategy.value} value={strategy.value}>
																	{strategy.label}
																</SelectItem>
															))}
														</SelectContent>
													</Select>
												</div>
											))}
										</div>
									</CollapsibleContent>
								</Collapsible>
							) : null}
						</section>

						<section className="space-y-2 border-t border-border pt-3">
							<div className="flex flex-wrap items-center justify-between gap-2">
								<div className="space-y-0.5">
									<h3 className="font-heading text-sm font-semibold text-foreground">数据预览</h3>
									<p className="text-xs text-muted-foreground">按当前表单配置与默认时间范围试跑一次，不保存指标。</p>
								</div>
								<Button
									type="button"
									size="sm"
									variant="outline"
									loading={previewMutation.isPending}
									onClick={runMetricPreview}
								>
									预览
								</Button>
							</div>
							<MetricPreviewTable
								result={previewMutation.data ?? null}
								busy={previewMutation.isPending}
								error={displayPreviewError}
							/>
						</section>
					</DialogBody>

					{displayError ? (
						<Alert variant="danger" title={localError ? "请先补全配置" : "保存失败"} className="mx-1 shrink-0">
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
