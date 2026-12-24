import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ChevronDown, ChevronUp, Database, HelpCircle, ListChecks, User, X } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Button, buttonVariants } from "#/components/ui/button";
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
import { MultiSelect } from "#/components/ui/multi-select";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { SearchSelect } from "#/components/ui/search-select";
import { SkeletonDetail, SkeletonText } from "#/components/ui/skeleton";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import {
	type DataMapping,
	type DataMappingInput,
	dataApi,
	type FieldMapping,
	type MatchMode,
	operatorsApi,
	previewApi,
	type SubjectFieldSchema,
	type SubjectTypeSchema,
	type ValueType,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { pinyinKey } from "#/lib/pinyin-key";
import { formatLocalMinute } from "#/lib/time";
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
	valueTypeOptions,
} from "./editor-kit";
import { type DataEditorProps, DataResourcePage, DataStatus } from "./resource-page";

type StrategyPair = { target: string; from: string; fromY: string; mode: MatchMode };
type WritePair = { target: string; from: string[] };
type StrategyDraft = { pairs: RuleRow<StrategyPair>[] };
type WriteDraft = WritePair & {
	writeMode: NonNullable<FieldMapping["writeMode"]>;
	presence: NonNullable<FieldMapping["presence"]>;
};

const emptyStrategyPair = (): StrategyPair => ({ target: "", from: "", fromY: "", mode: "value" });
const emptyStrategy = (): StrategyDraft => ({ pairs: [ruleRow(emptyStrategyPair())] });
const emptyWrite = (): WriteDraft => ({ target: "", from: [], writeMode: "update", presence: "any" });

const CREATE_SUBJECT_FIELD = "__create_subject_field__";
type FieldPrefill = { label: string; key: string; type: ValueType };
type FieldDialogTarget = { kind: "strategy"; rowId: string; pairId: string } | { kind: "write"; rowId: string };
type FieldDialogState = { subjectType: SubjectTypeSchema; prefill: FieldPrefill; target: FieldDialogTarget };

function asValueType(type: string | undefined): ValueType {
	return type === "date" || type === "number" || type === "boolean" || type === "array" ? type : "text";
}

/** 兼容旧映射配置里单字符串 from;新配置始终是多选数组。 */
function sourceKeys(value: unknown): string[] {
	if (Array.isArray(value)) return value.filter((item): item is string => typeof item === "string");
	return typeof value === "string" && value ? [value] : [];
}

/** 在映射编辑器内直接给目标主体类型补一个字段,保存后立即回填到当前行。 */
function SubjectFieldDialog({
	subjectType,
	prefill,
	onClose,
	onCreated,
}: {
	subjectType: SubjectTypeSchema;
	prefill: FieldPrefill;
	onClose: () => void;
	onCreated: (field: SubjectFieldSchema) => void;
}) {
	const queryClient = useQueryClient();
	const [label, setLabel] = useState(prefill.label);
	const [key, setKey] = useState(prefill.key);
	const [keyEdited, setKeyEdited] = useState(false);
	const [type, setType] = useState<ValueType>(prefill.type);
	const [masked, setMasked] = useState(false);
	const save = useMutation({
		...dataApi.subjectTypes.save.mutationOptions(),
		onSuccess: (updated) => {
			const queryKey = dataApi.subjectTypes.all.queryOptions().queryKey;
			// 查询缓存里存的是接口原始形状 { rows }, select 只在读取时展开;
			// setQueryData 的回调拿到的是原始数据,不能直接当数组 map。
			queryClient.setQueryData<{ rows: SubjectTypeSchema[] }>(queryKey, (previous) => {
				const rows = previous?.rows ?? [];
				return {
					rows: rows.some((item) => item.type === updated.type)
						? rows.map((item) => (item.type === updated.type ? updated : item))
						: [...rows, updated],
				};
			});
			void queryClient.invalidateQueries({ queryKey });
			const added = updated.fields.at(-1);
			if (added) onCreated(added);
			else onClose();
		},
	});

	function submit() {
		const cleanLabel = requiredText(label, "显示名");
		const cleanKey = key.trim() || pinyinKey(cleanLabel);
		if (!cleanKey) throw new Error("请填写业务键");
		if (subjectType.fields.some((field) => field.key === cleanKey)) {
			throw new Error(`业务键「${cleanKey}」已存在`);
		}
		const field: SubjectFieldSchema = {
			key: cleanKey,
			label: cleanLabel,
			type,
			fixed: true,
			masked,
		};
		save.mutate({
			id: subjectType.id,
			input: {
				code: subjectType.type,
				name: subjectType.label || subjectType.type,
				fields: [...subjectType.fields, field],
			},
		});
	}

	return (
		<DataEditorDialog
			title="新建主体字段"
			description={`添加到主体类型「${subjectType.label || subjectType.type}」；保存后可直接用于当前映射。`}
			pending={save.isPending}
			error={save.isError ? toApiError(save.error).message : null}
			onCancel={onClose}
			onSubmit={submit}
			className="sm:max-w-lg"
		>
			<DetailRow label="显示名" htmlFor="mapping-subject-field-label">
				<Input
					id="mapping-subject-field-label"
					aria-label="显示名"
					value={label}
					maxLength={128}
					placeholder="如 手机号"
					onChange={(event) => {
						const next = event.target.value;
						setLabel(next);
						if (!keyEdited) setKey(pinyinKey(next.trim()));
					}}
				/>
			</DetailRow>
			<DetailRow label="业务键" htmlFor="mapping-subject-field-key" hint="默认按显示名生成；保存后作为主体字段的键。">
				<Input
					id="mapping-subject-field-key"
					aria-label="业务键"
					value={key}
					maxLength={128}
					placeholder="默认按显示名生成"
					className="font-mono text-xs"
					onChange={(event) => {
						setKey(event.target.value);
						setKeyEdited(true);
					}}
				/>
			</DetailRow>
			<DetailRow label="字段类型">
				<RuleSelect
					label="字段类型"
					value={type}
					options={valueTypeOptions}
					onChange={(next) => {
						if (next) setType(asValueType(next));
					}}
				/>
			</DetailRow>
			<DetailRow label="脱敏" hint="页面上把字段值打码显示；导出仍给原值。">
				<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
					<Switch aria-label="脱敏" checked={masked} onCheckedChange={setMasked} />
					脱敏显示
				</span>
			</DetailRow>
		</DataEditorDialog>
	);
}

function WriteSourceSelect({
	label,
	value,
	options,
	disabled,
	onChange,
}: {
	label: string;
	value: string[];
	options: ReadonlyArray<{ value: string; label: string }>;
	disabled?: boolean;
	onChange: (value: string[]) => void;
}) {
	const selectedLabels = value.map((item) => options.find((option) => option.value === item)?.label ?? item);
	const placeholder = disabled ? "先选治理 Pipeline" : "请选择";
	return (
		<Popover>
			<PopoverTrigger
				type="button"
				aria-label={label}
				disabled={disabled}
				className={buttonVariants({
					variant: "outline",
					size: "sm",
					className: "h-8 w-full min-w-0 justify-between gap-1.5 border-input bg-card px-2.5 font-normal",
				})}
			>
				<span className={`min-w-0 flex-1 truncate text-left ${value.length ? "" : "text-muted-foreground"}`}>
					{selectedLabels.length ? selectedLabels.join(" + ") : placeholder}
				</span>
				<ChevronDown className="size-3.5 shrink-0 text-muted-foreground" />
			</PopoverTrigger>
			<PopoverContent align="start" className="w-80 p-2.5">
				<MultiSelect
					options={options}
					value={value}
					onChange={onChange}
					placeholder="搜索数据源字段…"
					emptyText="没有匹配的数据源字段"
					minHeight={80}
					maxHeight={200}
					disabled={disabled}
				/>
			</PopoverContent>
		</Popover>
	);
}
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
const writeModeLabels: Record<string, string> = Object.fromEntries(writeModes.map((mode) => [mode.value, mode.label]));
const presenceLabels: Record<string, string> = Object.fromEntries(
	presenceModes.map((mode) => [mode.value, mode.label]),
);
const missingModes = [
	{ value: "skip", label: "跳过该行" },
	{ value: "create", label: "新建档案" },
] as const;
const matchModes = [
	{ value: "value", label: "值匹配" },
	{ value: "contains", label: "包含" },
	{ value: "within", label: "被包含" },
] as const;
const matchModeLabels: Record<string, string> = Object.fromEntries(matchModes.map((mode) => [mode.value, mode.label]));

function asMatchMode(value: string | undefined): MatchMode {
	return value === "contains" || value === "within" ? value : "value";
}

function isSpatialMatchMode(mode: string): boolean {
	return mode === "contains" || mode === "within";
}
const mappingModes = [
	{ value: "copy", label: "复制字段" },
	{ value: "link", label: "仅关联记录" },
] as const;

function MappingEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataMapping, DataMappingInput>) {
	const canEditSubject = useHasPerm("sys:data_subject:edit");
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
	const [helpOpen, setHelpOpen] = useState(false);
	const [fieldDialog, setFieldDialog] = useState<FieldDialogState | null>(null);
	const [strategies, setStrategies] = useState<RuleRow<StrategyDraft>[]>(() =>
		initial
			? initial.mapping.matchStrategies.map((strategy) =>
					ruleRow({
						pairs: Object.entries(strategy.match).map(([target, from]) =>
							ruleRow({
								target,
								from,
								fromY: strategy.sourceY?.[target] ?? "",
								mode: asMatchMode(strategy.modes?.[target]),
							}),
						),
					}),
				)
			: [ruleRow(emptyStrategy())],
	);
	const [writes, setWrites] = useState<RuleRow<WriteDraft>[]>(() =>
		initial
			? Object.entries(initial.mapping.fieldMap ?? {}).map(([target, value]) =>
					ruleRow({
						target,
						from: sourceKeys(value.from),
						writeMode: value.writeMode ?? "update",
						presence: value.presence ?? "any",
					}),
				)
			: [ruleRow(emptyWrite())],
	);
	const pipelineQuery = useQuery(dataApi.pipelines.options.queryOptions());
	const operatorQuery = useQuery(operatorsApi.list.all.queryOptions());
	// 字段声明类型可能是 text,但实际值是数组(如地址标准化输出)。
	// 用治理预览的前几行识别真实数组列,新建主体字段推断类型时才不会被声明类型误导。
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
	const dataOptions = (pipeline?.fields ?? []).map((field) => ({
		value: field.key,
		label: outputLabels.get(field.key) ?? field.label ?? field.key,
	}));
	const dataFieldTypes = new Map((pipeline?.fields ?? []).map((field) => [field.key, field.type]));
	const subjectTypesQuery = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypes = subjectTypesQuery.data ?? [];
	const subjectTypeOptions = subjectTypes.map((item) => ({ value: item.type, label: item.label || item.type }));
	const subjectFields = subjectTypes.find((item) => item.type === basics.targetSubjectType)?.fields ?? [];
	const subjectFieldKeys = new Set(subjectFields.map((field) => field.key));
	// 「主体字段」只列这类主体当前定义的字段 —— 不能拿数据源字段凑数,
	// 否则用户会以为这些字段已经是主体的一部分。有权限时可下拉直接新建。
	const subjectOptions = subjectFields.map((field) => ({ value: field.key, label: field.label || field.key }));
	const subjectSelectOptions =
		basics.targetSubjectType && canEditSubject
			? [...subjectOptions, { value: CREATE_SUBJECT_FIELD, label: "＋ 新建主体字段…" }]
			: subjectOptions;

	function subjectFieldPrefill(froms: string[]): FieldPrefill {
		const label = froms
			.map((key) => dataOptions.find((option) => option.value === key)?.label ?? key)
			.filter(Boolean)
			.join(" + ");
		const type: ValueType =
			froms.length === 1
				? arrayFieldKeys.has(froms[0])
					? "array"
					: asValueType(dataFieldTypes.get(froms[0]))
				: froms.length > 1 && froms.every((key) => dataFieldTypes.get(key) === "number")
					? "number"
					: "text";
		return { label, key: label ? pinyinKey(label) : "", type };
	}

	function openFieldDialog(target: FieldDialogTarget, froms: string[], spatial = false) {
		const subjectType = subjectTypes.find((item) => item.type === basics.targetSubjectType);
		if (!subjectType || !canEditSubject) return;
		setFieldDialog({
			subjectType,
			prefill: spatial ? { label: "GeoJSON", key: "geojson", type: "text" } : subjectFieldPrefill(froms),
			target,
		});
	}

	function selectCreatedSubjectField(target: FieldDialogTarget, fieldKey: string) {
		if (target.kind === "write") {
			setWrites((previous) =>
				previous.map((row) => (row.id === target.rowId ? { ...row, data: { ...row.data, target: fieldKey } } : row)),
			);
			return;
		}
		setStrategies((previous) =>
			previous.map((row) =>
				row.id === target.rowId
					? {
							...row,
							data: {
								...row.data,
								pairs: row.data.pairs.map((pair) =>
									pair.id === target.pairId ? { ...pair, data: { ...pair.data, target: fieldKey } } : pair,
								),
							},
						}
					: row,
			),
		);
	}

	// 任一关键输入变化都清掉上一次的预览结果/错误,避免旧统计对应新配置。
	const previewKey = JSON.stringify([
		basics.pipelineId,
		basics.targetSubjectType,
		basics.mode,
		basics.onMissing,
		strategies.map((item) => item.data),
		writes.map((item) => item.data),
	]);
	const resetPreview = preview.reset;
	// biome-ignore lint/correctness/useExhaustiveDependencies: 任一映射输入变化都需要清掉上一次预览
	useEffect(() => {
		resetPreview();
		setPreviewError("");
	}, [previewKey, resetPreview]);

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
					from: [option.value],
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
		function validatePairs(pairs: RuleRow<StrategyPair>[]) {
			const valid = pairs.map(({ data }) => {
				const target = requiredText(data.target, "主体字段");
				if (!dataOptions.some((option) => option.value === data.from)) throw new Error("请选择有效的数据源字段");
				const mode = asMatchMode(data.mode);
				const fromY = isSpatialMatchMode(mode) ? data.fromY.trim() : "";
				if (fromY) {
					if (!dataOptions.some((option) => option.value === fromY)) throw new Error("请选择有效的 Y 字段");
					if (fromY === data.from) throw new Error("X、Y 字段不能相同");
				}
				return { target, from: data.from, fromY, mode };
			});
			uniqueText(
				valid.map((pair) => pair.target),
				"主体字段",
			);
			return valid;
		}
		const matchStrategies = strategies.map(({ data }, index) => {
			if (!data.pairs.length) throw new Error(`策略 ${index + 1} 需要至少一个匹配条件`);
			const validPairs = validatePairs(data.pairs);
			const match = Object.fromEntries(validPairs.map(({ target, from }) => [target, from]));
			const modes: Record<string, MatchMode> = {};
			const sourceY: Record<string, string> = {};
			for (const pair of validPairs) {
				if (pair.mode === "value") continue;
				modes[pair.target] = pair.mode;
				if (pair.fromY) sourceY[pair.target] = pair.fromY;
			}
			// 策略名只做内部标识,按顺序自动编号,用户不用起名。
			return {
				key: `策略${index + 1}`,
				match,
				...(Object.keys(modes).length ? { modes } : {}),
				...(Object.keys(sourceY).length ? { sourceY } : {}),
			};
		});
		const fieldMap =
			basics.mode === "link"
				? {}
				: Object.fromEntries(
						writes.map(({ data }) => {
							if (data.from.length === 0) throw new Error("写入字段至少选择一个数据源字段");
							for (const from of data.from) {
								if (!dataOptions.some((option) => option.value === from)) throw new Error("请选择有效的数据源字段");
							}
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
		if (!basics.pipelineId) throw new Error("请选择治理 Pipeline");
		const built = buildMapping();
		onSave({
			name,
			pipelineId: basics.pipelineId,
			targetSubjectType: built.targetSubjectType,
			mapping: built.mapping,
			status: basics.status,
		});
	}

	/** 预览不落库:有原始数据就按治理后的前 100 行试跑一遍。 */
	function previewMapping() {
		setPreviewError("");
		preview.reset();
		try {
			preview.mutate({ ...buildMapping(), limit: 100 });
		} catch (error) {
			setPreviewError(error instanceof Error ? error.message : String(error));
		}
	}

	return (
		<>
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
					{preview.isPending ? <SkeletonText lines={2} className="pt-1" /> : null}
					{previewError ? <Alert variant="danger">{previewError}</Alert> : null}
					{preview.isError ? <Alert variant="danger">{toApiError(preview.error).message}</Alert> : null}
					{preview.data && !preview.isPending ? (
						<div className="space-y-1 rounded-md border border-border bg-muted/40 px-2.5 py-2 text-xs">
							<p>
								读取 {preview.data.rows} 行 · 命中档案 {preview.data.matched} 份 · 新建档案 {preview.data.created} 份 ·
								写入 {preview.data.changes} 个字段
								{preview.data.links ? ` · 建立关联 ${preview.data.links} 条` : ""}
							</p>
							{(preview.data.issueCounts ?? []).map((issue) => (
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
								按顺序尝试，命中即止。同一策略内条件要同时满足；值匹配按标量相等、数组自动判断归属/包含/任意相等。
							</p>
							<p className="text-xs leading-relaxed text-muted-foreground">
								空间匹配方向以「数据源 → 主体」为准：「包含」是数据源包含主体，「被包含」是数据源被主体包含；例如案件 xy
								坐标落在小区 GeoJSON / WKT 范围内选「被包含」。坐标可填单个 x,y 字段，或分别选 X/Y 字段。
							</p>
						</div>
						<ActionButton onClick={() => setStrategies([...strategies, ruleRow(emptyStrategy())])}>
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
								align="start"
								label="匹配条件"
								itemLabel="条件"
								template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6.5rem_1.5rem]"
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
								create={emptyStrategyPair}
								onChange={(pairs) =>
									setStrategies(
										strategies.map((item) => (item.id === row.id ? { ...item, data: { ...item.data, pairs } } : item)),
									)
								}
								render={(pair, set, pairId) => {
									const spatial = isSpatialMatchMode(pair.mode);
									return [
										<div key="f" className="min-w-0 space-y-1">
											<RuleSelect
												label={spatial ? "数据源坐标字段" : "数据源字段"}
												value={pair.from}
												options={dataOptions}
												emptyLabel={basics.pipelineId ? (spatial ? "选坐标 / X 字段" : "请选择") : "先选治理 Pipeline"}
												disabled={!basics.pipelineId}
												onChange={(from) => set({ ...pair, from })}
											/>
											{spatial ? (
												<RuleSelect
													label="数据源 Y 字段（可选）"
													value={pair.fromY}
													options={dataOptions.filter((option) => option.value !== pair.from)}
													emptyLabel={basics.pipelineId ? "Y 字段（可选，单字段留空）" : "先选治理 Pipeline"}
													disabled={!basics.pipelineId}
													onChange={(fromY) => set({ ...pair, fromY })}
												/>
											) : null}
										</div>,
										<RuleSelect
											key="t"
											label={spatial ? "主体边界字段（GeoJSON / WKT）" : "主体字段"}
											value={pair.target}
											options={subjectSelectOptions}
											emptyLabel={
												basics.targetSubjectType ? (spatial ? "选 GeoJSON / WKT 字段" : "请选择") : "先选目标主体"
											}
											disabled={!basics.targetSubjectType}
											onChange={(target) => {
												if (target === CREATE_SUBJECT_FIELD) {
													openFieldDialog(
														{ kind: "strategy", rowId: row.id, pairId },
														pair.from ? [pair.from] : [],
														spatial,
													);
													return;
												}
												set({ ...pair, target });
											}}
										/>,
										<RuleSelect
											key="op"
											label="匹配方式"
											value={pair.mode}
											options={matchModes}
											onChange={(mode) => {
												if (!mode) return;
												const next = asMatchMode(mode);
												set({ ...pair, mode: next, ...(isSpatialMatchMode(next) ? {} : { fromY: "" }) });
											}}
										/>,
									];
								}}
							/>
						</div>
					))}
				</section>
				{basics.mode === "copy" ? (
					<RuleGrid
						label="写入档案"
						itemLabel="写入字段"
						hint={
							canEditSubject
								? "数据源字段可多选：目标为数字类型时自动加和，其他类型按选择顺序拼接；字段不够时可在下拉里新建主体字段。"
								: "数据源字段可多选：目标为数字类型时自动加和，其他类型按选择顺序拼接。"
						}
						template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_8rem_8.5rem_1.5rem]"
						header={["数据源字段", "写入字段", "写入方式", "存在方式"]}
						rows={writes}
						create={emptyWrite}
						onChange={setWrites}
						extra={
							<>
								<ActionIconButton label="写入方式和存在方式说明" onClick={() => setHelpOpen(true)}>
									<HelpCircle className="size-3.5" />
								</ActionIconButton>
								<ActionButton
									onClick={() => {
										setWrites((previous) => [
											...previous,
											...dataOptions
												.filter((option) => !previous.some((row) => row.data.from.includes(option.value)))
												.map((option) =>
													ruleRow({
														from: [option.value],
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
							</>
						}
						render={(write, set, rowId) => [
							<WriteSourceSelect
								key="f"
								label="数据源字段"
								value={write.from}
								options={dataOptions}
								disabled={!basics.pipelineId}
								onChange={(from) => set({ ...write, from })}
							/>,
							<RuleSelect
								key="t"
								label="写入字段"
								value={write.target}
								options={subjectSelectOptions}
								emptyLabel={!basics.targetSubjectType ? "先选目标主体" : "请选择"}
								disabled={!basics.targetSubjectType}
								onChange={(target) => {
									if (target === CREATE_SUBJECT_FIELD) {
										openFieldDialog({ kind: "write", rowId }, write.from);
										return;
									}
									set({ ...write, target });
								}}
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
			<WriteModeHelpDialog open={helpOpen} onOpenChange={setHelpOpen} />
			{fieldDialog ? (
				<SubjectFieldDialog
					subjectType={fieldDialog.subjectType}
					prefill={fieldDialog.prefill}
					onClose={() => setFieldDialog(null)}
					onCreated={(field) => {
						selectCreatedSubjectField(fieldDialog.target, field.key);
						setFieldDialog(null);
					}}
				/>
			) : null}
		</>
	);
}

const helpExamples = [
	{
		title: "例 1 · 值不同，正常更新",
		source: "投诉人手机号 = 13900000000",
		subject: "人档案「张三」手机号码 = 13800000000",
		options: "仅更新不同值 + 更新或新建",
		result: "会更新",
		changed: true,
	},
	{
		title: "例 2 · 值相同，不重复写",
		source: "投诉人手机号 = 13800000000",
		subject: "人档案「张三」手机号码 = 13800000000",
		options: "仅更新不同值 + 更新或新建",
		result: "不更新",
		changed: false,
	},
	{
		title: "例 3 · 已有值，不覆盖人工修改",
		source: "投诉人 = 张小三",
		subject: "人档案「张三」姓名 = 张三",
		options: "仅填充空值 + 更新或新建",
		result: "不更新",
		changed: false,
	},
	{
		title: "例 4 · 字段为空，补上",
		source: "投诉内容 = 路灯不亮",
		subject: "人档案「张三」投诉内容 = 空",
		options: "仅填充空值 + 更新或新建",
		result: "会更新",
		changed: true,
	},
	{
		title: "例 5 · 主体没有这个字段，新建字段",
		source: "街镇 = 古美路街道",
		subject: "人档案「张三」没有「街镇」字段",
		options: "仅更新不同值 + 更新或新建",
		result: "会更新",
		changed: true,
	},
	{
		title: "例 6 · 主体没有这个字段，只更新已有",
		source: "街镇 = 古美路街道",
		subject: "人档案「张三」没有「街镇」字段",
		options: "仅更新不同值 + 只更新已有",
		result: "跳过",
		changed: false,
	},
	{
		title: "例 7 · 主体已有值，只新建缺失",
		source: "投诉人 = 李四",
		subject: "人档案「张三」姓名 = 张三",
		options: "仅更新不同值 + 只新建缺失",
		result: "不更新",
		changed: false,
	},
	{
		title: "例 8 · 无条件覆盖，相同也写",
		source: "投诉人 = 张三",
		subject: "人档案「张三」姓名 = 张三",
		options: "无条件覆盖 + 更新或新建",
		result: "仍写一次",
		changed: true,
	},
];

/** 「写入方式 / 存在方式」的说明弹窗。 */
function WriteModeHelpDialog({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader>
					<DialogTitle>写入方式与存在方式</DialogTitle>
					<DialogDescription>
						两列各管一件事：写入方式决定「已有值要不要改」，存在方式决定「字段不存在时怎么处理」。
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="space-y-3 pr-1 text-sm leading-relaxed">
					<p className="text-xs text-muted-foreground">
						写入方式 = 已有值怎么处理；存在方式 = 档案里没有这个字段怎么处理。看例子最快：
					</p>
					<div className="grid gap-2 sm:grid-cols-2">
						{helpExamples.map((item) => (
							<section key={item.title} className="rounded-md border border-border p-2.5">
								<div className="flex items-center justify-between gap-2 text-xs">
									<span className="font-medium text-foreground">{item.title}</span>
									<span className={item.changed ? "text-primary" : "text-muted-foreground"}>{item.result}</span>
								</div>
								<dl className="mt-1.5 space-y-0.5 text-xs text-muted-foreground">
									<div>源数据：{item.source}</div>
									<div>主体：{item.subject}</div>
									<div>选择：{item.options}</div>
								</dl>
							</section>
						))}
					</div>
					<p className="rounded-md border border-border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
						多数情况选「仅更新不同值 + 更新或新建」。怕冲掉人工修改选「仅填充空值 +
						更新或新建」；只补缺失字段选「仅更新不同值 +
						只新建缺失」。新建档案没有旧字段：存在方式选「只更新已有」时不会写这一行字段。
					</p>
				</DialogBody>
				<DialogFooter>
					<Button type="button" onClick={() => onOpenChange(false)}>
						知道了
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

function MappingDetails({ record }: { record: DataMapping }) {
	const subjectTypes = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypeLabel = new Map((subjectTypes.data ?? []).map((item) => [item.type, item.label || item.type]));
	// 主体字段也显示显示名:档案字段的定义里有 label,查不到再退回业务键。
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
	if (subjectTypes.isPending || pipeline.isPending || operatorQuery.isPending) {
		return <SkeletonDetail rows={4} />;
	}
	// 多个策略的条件摊平成一张表 —— 一行一个匹配条件,策略名带上,比「策略一栏、条件下再一栏」更好对。
	const matches = strategies.flatMap((strategy) =>
		Object.entries(strategy.match).map(([target, from]) => ({
			strategy,
			target,
			from,
			mode: asMatchMode(strategy.modes?.[target]),
			sourceY: strategy.sourceY?.[target] ?? "",
		})),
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
				template="grid-cols-[2rem_6.5rem_minmax(0,1fr)_minmax(0,1fr)_6rem]"
				header={["", "策略", "数据源字段", "主体字段", "匹配方式"]}
				rows={matches.map(({ strategy, target, from, mode, sourceY }, index) => {
					const sourceText = sourceY ? `${label(from)} / ${label(sourceY)}` : label(from);
					return {
						key: `${strategy.key}-${target}`,
						cells: [
							<RowIndex key="i" index={index} />,
							<span key="s" className="flex items-center gap-1.5">
								<span className="truncate">{strategy.key}</span>
							</span>,
							<span key="f" className="truncate text-muted-foreground" title={sourceText}>
								{sourceText}
							</span>,
							<span key="t" className="truncate" title={target}>
								{subjectFieldLabels.get(target) ?? target}
							</span>,
							<span key="m">{matchModeLabels[mode] ?? "值匹配"}</span>,
						],
					};
				})}
			/>
			{record.mapping.mode === "link" ? null : (
				<DetailTable
					title="写入档案"
					count={Object.keys(record.mapping.fieldMap ?? {}).length}
					template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1fr)_6rem_7rem]"
					header={["", "数据源字段", "写入字段", "写入方式", "存在方式"]}
					rows={Object.entries(record.mapping.fieldMap ?? {}).map(([target, rule], index) => {
						const sourceLabels = sourceKeys(rule.from).map(label);
						return {
							key: target,
							cells: [
								<RowIndex key="i" index={index} />,
								<span key="f" className="truncate text-muted-foreground" title={sourceLabels.join(" + ")}>
									{sourceLabels.length ? sourceLabels.join(" + ") : "—"}
								</span>,
								<span key="t" className="truncate" title={target}>
									{subjectFieldLabels.get(target) ?? target}
								</span>,
								<span key="m">{writeModeLabels[rule.writeMode ?? "update"] ?? "仅更新不同值"}</span>,
								<span key="p">{presenceLabels[rule.presence ?? "any"] ?? "更新或新建"}</span>,
							],
						};
					})}
				/>
			)}
		</div>
	);
}

export function DataMappingsPage({ openId, createId }: { openId?: string; createId?: string }) {
	const queryClient = useQueryClient();
	const subjectTypes = useQuery(dataApi.subjectTypes.all.queryOptions());
	const subjectTypeLabel = new Map((subjectTypes.data ?? []).map((item) => [item.type, item.label || item.type]));
	const pipelines = useQuery(dataApi.pipelines.options.queryOptions());
	const pipelineLabel = new Map((pipelines.data ?? []).map((item) => [item.id, item.name]));
	return (
		<DataResourcePage
			openId={openId}
			createId={createId}
			title="数据映射"
			description="定义如何查找已有主体，以及用哪些治理字段更新档案。"
			Icon={ListChecks}
			permission="data_mapping"
			resource={dataApi.mappings}
			impactTarget="data_mapping"
			getName={(row) => row.name}
			card={{
				icon: () => ListChecks,
				badges: (row) => (
					<>
						<DataStatus value={row.status} />
						<Tag
							variant="outline"
							className={
								row.mapping.mode === "link"
									? "border-transparent bg-hue-violet-soft text-hue-violet-fg"
									: "border-transparent bg-hue-blue-soft text-hue-blue-fg"
							}
						>
							{row.mapping.mode === "link" ? "仅关联记录" : "复制字段"}
						</Tag>
					</>
				),
				summary: (row) => {
					const missing = row.mapping.onMissing === "create" ? "未匹配时新建档案" : "未匹配时跳过";
					return `治理：${pipelineLabel.get(row.pipelineId) ?? row.pipelineId} · ${row.mapping.mode === "link" ? "只关联原始记录，不写档案字段" : missing}`;
				},
				metrics: (row) => {
					const target = subjectTypeLabel.get(row.targetSubjectType) ?? row.targetSubjectType;
					return [
						{ label: "目标主体", value: target, title: target },
						{ label: "查找策略", value: `${row.mapping.matchStrategies?.length ?? 0} 条` },
						{ label: "写入字段", value: `${Object.keys(row.mapping.fieldMap ?? {}).length} 个` },
					];
				},
				footer: (row) => {
					const updated = formatLocalMinute(row.updatedAt);
					return updated ? `更新于 ${updated}` : "暂无更新时间";
				},
			}}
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
