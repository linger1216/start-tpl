import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import {
	ArrowLeft,
	Building2,
	FolderOpen,
	Home,
	Info,
	Library,
	MapPin,
	Pencil,
	Plus,
	Trash2,
	Users,
} from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { DeleteImpactDialog } from "#/components/modules/shared/delete-impact-dialog";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { ExcelExportButton } from "#/components/modules/shared/excel-actions";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { SkeletonCards, SkeletonList } from "#/components/ui/skeleton";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
import { Textarea } from "#/components/ui/textarea";
import { useHasPerm } from "#/hooks/use-perms";
import {
	type DataSubject,
	type DataSubjectInput,
	dataApi,
	type FieldValue,
	type SubjectAttribute,
	type SubjectFieldSchema,
	type SubjectFieldUsage,
	type SubjectTypeSchema,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { boundaryWkt, formatCoordinate, parseBoundaryPolygons } from "#/lib/geo";
import { maskValue } from "#/lib/mask";
import { pinyinKey } from "#/lib/pinyin-key";
import { arrayItemText, parseArrayCell } from "./array-cell";
import { CatalogCard, CatalogCardSkeletons } from "./catalog-card";
import {
	DataEditorDialog,
	RuleGrid,
	type RuleRow,
	RuleSelect,
	requiredText,
	ruleRow,
	uniqueText,
	valueTypeOptions,
} from "./editor-kit";
import { type DataEditorProps, DataResourcePage } from "./resource-page";
import { SubjectFieldFilterBar } from "./subject-field-filters";
import { SubjectMap } from "./subject-map";

/** 已有档案的主体类型,新建时从里面挑;类型的中文名取自服务端汇总。 */
function useSubjectTypes() {
	const query = useQuery(dataApi.subjectTypes.all.queryOptions());
	const types = query.data ?? [];
	return {
		query,
		types,
		options: types.map((item) => ({ value: item.type, label: item.label || item.type })),
		labelOf: (type: string) => types.find((item) => item.type === type)?.label || type,
	};
}

type AttributeDraft = {
	/** 用户写的显示名;新字段的业务键由它自动转拼音。 */
	label: string;
	key: string;
	/** 用户改过业务键后,显示名再变也不覆盖它。 */
	keyEdited?: boolean;
	type: SubjectAttribute["type"];
	/** 值按文本编辑,保存时按类型转换。 */
	value: string;
	/** 类型定义里的字段:页面上打码显示,导出仍给原值。 */
	masked?: boolean;
	original?: SubjectAttribute;
	/** 是否属于主体类型的字段定义;新增字段默认写进类型,扩展字段为 false。 */
	inType?: boolean;
	schema?: SubjectFieldSchema;
};

const emptyAttribute = (): AttributeDraft => ({
	label: "",
	key: "",
	keyEdited: false,
	type: "text",
	value: "",
	inType: true,
});

/** 把界面上的文本转成档案里的值:数字转数字,布尔转布尔,日期补全到秒。 */
function attributeValue(label: string, type: SubjectAttribute["type"], text: string): FieldValue {
	const trimmed = text.trim();
	if (type === "number") {
		if (!trimmed) return null;
		const value = Number(trimmed);
		if (!Number.isFinite(value)) throw new Error(`字段「${label}」的值必须是数字`);
		return value;
	}
	if (type === "boolean") {
		if (!trimmed) return null;
		if (trimmed === "是") return true;
		if (trimmed === "否") return false;
		return null;
	}
	if (type === "array") return arrayDraftLines(text);
	if (type === "date") {
		if (!trimmed) return null;
		// 只写日期时补成当天零点:服务端的日期字段统一按 YYYY-MM-DD HH:MM:SS 存。
		return /^\d{4}-\d{2}-\d{2}$/.test(trimmed) ? `${trimmed} 00:00:00` : trimmed;
	}
	return trimmed ? text : null;
}

/** 数组编辑草稿按行拆分:一行一个值,空行忽略。 */
function arrayDraftLines(text: string): string[] {
	return text
		.split(/\r?\n/)
		.map((line) => line.trim())
		.filter(Boolean);
}

/** 数组草稿按行还原;文本相同的旧元素保留原始 JSON 类型(数字、对象、布尔),新行按字符串处理。 */
function arrayValueFromText(text: string, original: SubjectAttribute | undefined): FieldValue[] {
	const lines = arrayDraftLines(text);
	if (!original || original.type !== "array" || !Array.isArray(original.value)) return lines;
	const originalItems = original.value as FieldValue[];
	const used = originalItems.map(() => false);
	return lines.map((line) => {
		const index = originalItems.findIndex((item, itemIndex) => {
			return !used[itemIndex] && arrayItemText(item) === line;
		});
		if (index >= 0) {
			used[index] = true;
			return originalItems[index];
		}
		return line;
	});
}

/** 字段文本转数字;空串或非数字都当作没填。 */
function numberOfText(text: string) {
	const trimmed = text.trim();
	if (!trimmed) return null;
	const value = Number(trimmed);
	return Number.isFinite(value) ? value : null;
}

/** 档案里的值转成编辑器里的文本。 */
function attributeText(attr: SubjectAttribute | undefined): string {
	if (!attr || attr.value === undefined || attr.value === null) return "";
	if (attr.type === "array" && Array.isArray(attr.value)) {
		return attr.value.map(arrayItemText).join("\n");
	}
	if (attr.type === "boolean") {
		return attr.value === true ? "是" : attr.value === false ? "否" : "";
	}
	return typeof attr.value === "string" ? attr.value : JSON.stringify(attr.value);
}

export function SubjectEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
	const { options: typeOptions, labelOf, types } = useSubjectTypes();
	const [basics, setBasics] = useState(() => ({
		subjectType: initial?.subjectType ?? "",
		status: initial?.status ?? 1,
	}));
	const [fields, setFields] = useState<RuleRow<AttributeDraft>[]>(() =>
		Object.entries(initial?.attrs ?? {})
			.sort(([a], [b]) => a.localeCompare(b))
			.map(([key, attr]) =>
				ruleRow({
					label: attr.label || key,
					key,
					keyEdited: true,
					type: attr.type,
					value: attributeText(attr),
					original: attr,
					inType: false,
				}),
			),
	);
	// 类型字段即使档案里还没有值也要显示,才能在编辑时补值、改名或删除。
	const seededType = useRef("");
	useEffect(() => {
		const type = types.find((item) => item.type === basics.subjectType);
		if (!type || seededType.current === type.type) return;
		const firstSeed = seededType.current === "";
		seededType.current = type.type;
		setFields((previous) => {
			if (!initial && !firstSeed) {
				return type.fields.map((field) =>
					ruleRow({
						label: field.label || field.key,
						key: field.key,
						keyEdited: true,
						type: field.type as SubjectAttribute["type"],
						value: "",
						inType: true,
						schema: field,
					}),
				);
			}
			const byKey = new Map(previous.map((row) => [row.data.key, row]));
			const typeRows = type.fields.map((field) => {
				const row = byKey.get(field.key);
				if (row) {
					byKey.delete(field.key);
					return {
						...row,
						data: {
							...row.data,
							label: field.label || field.key,
							type: field.type as SubjectAttribute["type"],
							inType: true,
							schema: field,
						},
					};
				}
				return ruleRow({
					label: field.label || field.key,
					key: field.key,
					keyEdited: true,
					type: field.type as SubjectAttribute["type"],
					value: attributeText(initial?.attrs?.[field.key]),
					original: initial?.attrs?.[field.key],
					inType: true,
					schema: field,
				});
			});
			return [...typeRows, ...byKey.values()];
		});
	}, [basics.subjectType, types, initial]);
	// 从数据流程页「未配置」点进来:直接把主体类型填好。
	const prefilled = useRef(false);
	useEffect(() => {
		if (!prefill || initial || prefilled.current) return;
		prefilled.current = true;
		setBasics((previous) => ({ ...previous, subjectType: previous.subjectType || prefill }));
	}, [prefill, initial]);

	// 地图标注:类型里带经纬度字段(经度/纬度 或 中心经度/中心纬度)或边界字段时,才给地图选点/画面。
	const pointKeys = useMemo(() => {
		const keys = new Set(fields.map((row) => row.data.key));
		if (keys.has("jing_du") && keys.has("wei_du")) return { lng: "jing_du", lat: "wei_du" };
		if (keys.has("center_lng") && keys.has("center_lat")) return { lng: "center_lng", lat: "center_lat" };
		return null;
	}, [fields]);
	const faceKey = useMemo(() => (fields.some((row) => row.data.key === "boundary") ? "boundary" : null), [fields]);
	const geometry = useQuery(dataApi.subjectGeometry.queryOptions(initial?.id ?? ""));
	const fieldText = (key: string | null) => (key ? (fields.find((row) => row.data.key === key)?.data.value ?? "") : "");
	const pointLng = numberOfText(fieldText(pointKeys?.lng ?? null));
	const pointLat = numberOfText(fieldText(pointKeys?.lat ?? null));
	const mapPoint = pointLng !== null && pointLat !== null ? { lng: pointLng, lat: pointLat } : null;
	const boundaryText = fieldText(faceKey);
	const mapFace = useMemo(() => {
		if (!boundaryText.trim()) return null;
		const polygons = parseBoundaryPolygons(boundaryText);
		return polygons.length ? { polygons } : null;
	}, [boundaryText]);
	const hasMap = Boolean(pointKeys || faceKey);

	function updateFieldValue(key: string, value: string) {
		setFields((previous) =>
			previous.map((item) => (item.data.key === key ? { ...item, data: { ...item.data, value } } : item)),
		);
	}

	function saveSubject() {
		const subjectType = requiredText(basics.subjectType, "主体类型");
		const attrs = Object.fromEntries(
			fields
				.filter((row) => row.data.original || row.data.value !== "")
				.map((row) => [
					row.data.key,
					{
						type: row.data.type,
						label: row.data.label,
						value:
							row.data.type === "array"
								? arrayValueFromText(row.data.value, row.data.original)
								: attributeValue(row.data.label, row.data.type, row.data.value),
					} satisfies SubjectAttribute,
				]),
		);
		onSave({ ...basics, subjectType, attrs });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑主体档案" : "新建主体档案"}
			description="只维护这份档案的字段值；显示名、业务键、类型和字段增删请在主体类型里配置。"
			onSubmit={saveSubject}
		>
			<DetailRow label="状态">
				<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
					<Switch
						aria-label="启用"
						checked={basics.status === 1}
						onCheckedChange={(on) => setBasics({ ...basics, status: on ? 1 : 0 })}
					/>
					启用
				</span>
			</DetailRow>
			<DetailRow
				label="主体类型"
				htmlFor="data-subject-type"
				hint="同类主体使用相同类型;数据流程按它过滤。建档后类型不可修改。"
			>
				{/* 编辑时只读显示中文类型;新建时从已有类型里选 —— 类型在卡片页上单独建。 */}
				{initial ? (
					<Input id="data-subject-type" readOnly value={labelOf(basics.subjectType)} />
				) : (
					<RuleSelect
						id="data-subject-type"
						label="主体类型"
						value={basics.subjectType}
						options={typeOptions}
						emptyLabel="请选择类型"
						onChange={(subjectType) => setBasics({ ...basics, subjectType })}
					/>
				)}
			</DetailRow>
			{hasMap ? (
				<section className="space-y-2">
					<div>
						<h3 className="text-sm font-medium">地图标注</h3>
						<p className="text-xs text-muted-foreground">
							在地图上选点写回经纬度{faceKey ? ";「标注面」可画面并拖动顶点改面,写回边界字段" : ""}。
						</p>
					</div>
					<SubjectMap
						point={mapPoint}
						face={mapFace}
						layers={geometry.data?.layers}
						editable={{
							onPickPoint: pointKeys
								? (point) => {
										updateFieldValue(pointKeys.lng, formatCoordinate(point.lng));
										updateFieldValue(pointKeys.lat, formatCoordinate(point.lat));
									}
								: undefined,
							onFaceChange: faceKey
								? (polygons) => updateFieldValue(faceKey, polygons?.length ? boundaryWkt(polygons) : "")
								: undefined,
						}}
						fitKey={initial?.id ?? "new"}
						className="h-72"
					/>
				</section>
			) : null}
			<section className="space-y-1">
				<div>
					<h3 className="text-sm font-medium">档案字段</h3>
					<p className="text-xs text-muted-foreground">
						这里只编辑当前档案的值；显示名、业务键和类型由主体类型统一维护。
					</p>
				</div>
				{fields.length === 0 ? (
					<p className="rounded-md border border-dashed border-border px-3 py-4 text-center text-sm text-muted-foreground">
						{basics.subjectType
							? "该类型还没有字段，请先在「基本信息」中编辑主体类型。"
							: "选择主体类型后填写档案字段。"}
					</p>
				) : (
					<div className="rounded-md border border-border px-3">
						{fields.map((row) => {
							const field = row.data;
							const inputId = `data-subject-field-${field.key}`;
							const isArray = field.type === "array";
							// 字段类型从数组改成文本后，存量数组值要用多行文本原样呈现，避免单行输入框吞掉换行。
							const legacyArrayText =
								field.type === "text" && field.original?.type === "array" && Array.isArray(field.original.value);
							const multiline = isArray || legacyArrayText;
							const setValue = (value: string) =>
								setFields((previous) =>
									previous.map((item) => (item.id === row.id ? { ...item, data: { ...item.data, value } } : item)),
								);
							return (
								<DetailRow
									key={row.id}
									label={field.label || field.key}
									htmlFor={inputId}
									align={multiline ? "start" : "center"}
									hint={
										isArray
											? `每行保存为一个数组项，空行忽略 · ${arrayDraftLines(field.value).length} 项`
											: legacyArrayText
												? "字段类型已改为文本，这里保留原数组的逐行内容，保存后按文本写入"
												: undefined
									}
									className="border-b border-border/60 last:border-b-0"
								>
									{multiline ? (
										<Textarea
											id={inputId}
											className="max-h-48 min-h-16 resize-y overflow-y-auto"
											rows={Math.min(Math.max(arrayDraftLines(field.value).length + 1, 2), 8)}
											value={field.value}
											placeholder={"一行一个值，例如：\n上海市闵行区…\n上海市闵行区…"}
											onChange={(event) => setValue(event.target.value)}
										/>
									) : field.type === "boolean" ? (
										<RuleSelect
											id={inputId}
											label={field.label || field.key}
											value={field.value}
											options={[
												{ value: "", label: "空" },
												{ value: "是", label: "是" },
												{ value: "否", label: "否" },
											]}
											onChange={setValue}
										/>
									) : (
										<Input
											id={inputId}
											aria-label={field.label || field.key}
											value={field.value}
											inputMode={field.type === "number" ? "decimal" : undefined}
											placeholder={field.type === "date" ? "YYYY-MM-DD HH:MM:SS" : "未填写"}
											onChange={(event) => setValue(event.target.value)}
										/>
									)}
								</DetailRow>
							);
						})}
					</div>
				)}
			</section>
		</DataEditorDialog>
	);
}

export function DataSubjectsPage({
	openId,
	subjectType,
	createType,
}: {
	openId?: string;
	subjectType?: string;
	createType?: string;
}) {
	const navigate = useNavigate();
	const queryClient = useQueryClient();
	const { query: typesQuery, types, labelOf } = useSubjectTypes();
	const canAdd = useHasPerm("sys:data_subject:add");
	const [typesOpen, setTypesOpen] = useState(false);
	const [editingType, setEditingType] = useState<SubjectTypeSchema | "new" | null>(null);
	const [filterState, setFilterState] = useState<{ subjectType?: string; json: string }>({
		subjectType,
		json: "",
	});
	const filterQuery = filterState.subjectType === subjectType ? filterState.json : "";
	// 老链接用 `?open=` 打开弹窗,现在统一跳到档案详情页。
	const opened = useRef<string | null>(null);
	useEffect(() => {
		if (!openId || opened.current === openId) return;
		opened.current = openId;
		void navigate({ to: "/data-system/subjects/$id", params: { id: openId }, replace: true });
	}, [openId, navigate]);

	const basics = (
		<div className="flex items-center gap-2">
			<Button variant="outline" size="sm" onClick={() => setTypesOpen(true)}>
				<Info className="size-3.5" /> 基本信息
			</Button>
			{canAdd ? (
				<Button size="sm" onClick={() => setEditingType("new")}>
					<Plus className="size-3.5" /> 新建类型
				</Button>
			) : null}
		</div>
	);
	const dialogs = <SubjectTypesDialog open={typesOpen} types={types} onClose={() => setTypesOpen(false)} />;

	// 未选类型时先看类型卡片;选了类型才进入这类档案的数据清单。
	if (!subjectType && !createType) {
		return (
			<>
				<PageFrame>
					<PageHeader
						title="主体档案"
						description="按主体类型浏览。点一张卡片进入这类档案的数据清单,再点一份档案看它的字段与来源。"
						actions={basics}
					/>
					<SubjectTypeCards
						types={types}
						loading={typesQuery.isPending}
						editingType={editingType}
						onEditingTypeChange={setEditingType}
						onOpen={(type) => void navigate({ to: "/data-system/subjects", search: { subjectType: type } })}
					/>
					{!typesQuery.isPending && types.length === 0 ? (
						<p className="text-sm text-muted-foreground">还没有主体类型。</p>
					) : null}
				</PageFrame>
				{dialogs}
			</>
		);
	}

	return (
		<>
			<DataResourcePage
				initialSubjectType={subjectType}
				createId={createType}
				title={subjectType ? `${labelOf(subjectType)}档案` : "主体档案"}
				description="这类档案的数据清单。点一份档案看它的公共字段与各数据源写进来的扩展字段。"
				Icon={Library}
				permission="data_subject"
				resource={dataApi.subjects}
				impactTarget="data_subject"
				getName={(row) => row.subjectName}
				showNameColumn={!subjectType}
				columns={
					subjectType
						? fixedColumns(types.find((item) => item.type === subjectType)?.fields ?? [])
						: [{ key: "type", label: "主体类型", render: (row) => labelOf(row.subjectType) }]
				}
				Editor={SubjectEditor}
				onSaved={() => {
					void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
				}}
				onDetails={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
				onRowClick={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
				filters={filterQuery}
				filterBar={
					subjectType ? (
						<SubjectFieldFilterBar
							key={subjectType}
							subjectType={subjectType}
							onChange={(json) => setFilterState({ subjectType, json })}
						/>
					) : null
				}
				headerActions={
					<>
						<Button
							variant="outline"
							size="sm"
							onClick={() => void navigate({ to: "/data-system/subjects", search: {} })}
						>
							<ArrowLeft className="size-3.5" /> 全部类型
						</Button>
						{subjectType ? (
							<SubjectExportButton
								subjectType={subjectType}
								typeLabel={labelOf(subjectType)}
								fields={types.find((item) => item.type === subjectType)?.fields ?? []}
							/>
						) : null}
						{basics}
					</>
				}
			/>
			{dialogs}
		</>
	);
}

/** 导出这类档案的全部固定字段。脱敏只影响页面显示,导出给原值。 */
function SubjectExportButton({
	subjectType,
	typeLabel,
	fields,
}: {
	subjectType: string;
	typeLabel: string;
	fields: SubjectFieldSchema[];
}) {
	const fixed = fields.filter((field) => field.fixed);
	const client = useQueryClient();
	const columns = [
		{ key: "name", label: "主体名称" },
		...fixed.map((field) => ({ key: field.key, label: field.label || field.key })),
	];
	// 导出才取全量:列清单页一打开就拉几十万行,会把后台分页接口打满。
	const loadRows = async () => {
		const all = await client.fetchQuery(dataApi.subjects.all.queryOptions({ subjectType }));
		return all.map((row) => ({
			name: row.subjectName,
			...Object.fromEntries(fixed.map((field) => [field.key, row.attrs?.[field.key]?.value ?? ""])),
		}));
	};
	return <ExcelExportButton columns={columns} rows={[]} loadRows={loadRows} fileName={`${typeLabel}档案`} />;
}

/** 档案清单的数组单元格:列宽有限,只露第一个值,其余用 +N 标示。 */
function SubjectArrayCell({ items, masked }: { items: unknown[]; masked?: boolean }) {
	if (items.length === 0) return <span className="text-muted-foreground">—</span>;
	const texts = items.map((item) => arrayItemText(item));
	const shown = texts.map((text) => (masked ? maskValue(text) : text));
	return (
		<span className="flex min-w-0 items-center gap-1.5" title={shown.join("\n")}>
			<span className="min-w-0 truncate">{shown[0]}</span>
			{shown.length > 1 ? (
				<span
					className="shrink-0 rounded-full bg-secondary px-1.5 py-0.5 text-xs leading-none font-medium text-muted-foreground tabular-nums"
					title={`还有 ${shown.length - 1} 项`}
				>
					+{shown.length - 1}
				</span>
			) : null}
		</span>
	);
}

/** 固定字段直接当清单列;值是 JSON 标量,这里只做展示。 */
function fixedColumns(fields: SubjectFieldSchema[]) {
	return fields
		.filter((field) => field.fixed)
		.map((field) => ({
			key: field.key,
			label: field.label || field.key,
			render: (row: DataSubject) => {
				const value = row.attrs?.[field.key]?.value;
				if (value === undefined || value === null || value === "") return "—";
				if (field.type === "array") {
					const items = Array.isArray(value) ? value : typeof value === "string" ? parseArrayCell(value) : null;
					if (items) return <SubjectArrayCell items={items} masked={field.masked} />;
				}
				const text = String(value);
				return field.masked ? maskValue(text) : text;
			},
		}));
}

const TYPE_ICONS: Record<string, typeof Users> = {
	people: Users,
	company: Building2,
	house: Home,
	area: MapPin,
};

/** 主体类型的卡片栅格:版式与「我的任务」的卡片一致 —— 卡片本身可点,按钮浮在上层。 */
function SubjectTypeCards({
	types,
	loading,
	editingType,
	onEditingTypeChange,
	onOpen,
}: {
	types: SubjectTypeSchema[];
	loading: boolean;
	editingType: SubjectTypeSchema | "new" | null;
	onEditingTypeChange: (next: SubjectTypeSchema | "new" | null) => void;
	onOpen: (type: string) => void;
}) {
	const queryClient = useQueryClient();
	const canEditType = useHasPerm("sys:data_subject:edit");
	const canRemoveType = useHasPerm("sys:data_subject:remove");
	const setEditingType = onEditingTypeChange;
	const [removing, setRemoving] = useState<{ type: SubjectTypeSchema; count: number } | null>(null);
	const impactQuery = useQuery({
		...dataApi.deleteImpact.queryOptions("data_subject_type", removing?.type.id ? [removing.type.id] : []),
		enabled: Boolean(removing?.type.id),
	});
	const refresh = () => {
		void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
		void queryClient.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
	};
	const remove = useMutation({
		...dataApi.subjectTypes.remove.mutationOptions(),
		onSuccess: () => {
			toast.success("已删除");
			setRemoving(null);
			refresh();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	// 每个类型各查一次总数(每页 1 行),数量少,够用。
	const counts = useQueries({
		queries: types.map((type) => ({
			...dataApi.subjects.list.queryOptions({ page: 1, pageSize: 1, subjectType: type.type }),
			select: (page: { total: number }) => page.total,
		})),
	});
	const totalSubjects = counts.reduce((sum, count) => sum + (count.data ?? 0), 0);
	const totalFields = types.reduce((sum, type) => sum + (type.fields?.length ?? 0), 0);
	const stats: StatItem[] = [
		{
			key: "types",
			label: "主体类型",
			value: types.length,
			Icon: FolderOpen,
			tone: "bg-hue-violet-soft text-hue-violet-fg",
			unit: "类",
		},
		{
			key: "subjects",
			label: "档案总数",
			value: totalSubjects,
			Icon: Users,
			tone: "bg-hue-blue-soft text-hue-blue-fg",
			unit: "份",
		},
		{
			key: "fields",
			label: "字段定义",
			value: totalFields,
			Icon: Library,
			tone: "bg-hue-teal-soft text-hue-teal-fg",
			unit: "个",
		},
	];
	if (loading || counts.some((query) => query.isPending)) {
		return (
			<>
				<SkeletonCards count={3} />
				<CatalogCardSkeletons />
			</>
		);
	}
	return (
		<>
			<StatCards items={stats} />
			<div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
				{types.map((type, index) => (
					<SubjectTypeCard
						key={type.type}
						type={type}
						count={counts[index]?.data ?? 0}
						onOpen={() => onOpen(type.type)}
						onRename={() => setEditingType(type)}
						onRemove={(count) => setRemoving({ type, count })}
						canEdit={canEditType}
						canRemove={canRemoveType}
					/>
				))}
			</div>
			{editingType ? (
				<SubjectTypeEditor type={editingType === "new" ? null : editingType} onClose={() => setEditingType(null)} />
			) : null}
			<DeleteImpactDialog
				open={Boolean(removing)}
				onOpenChange={(open) => {
					if (!open && !remove.isPending) setRemoving(null);
				}}
				title={removing ? `删除类型「${removing.type.label || removing.type.type}」？` : "删除类型"}
				impact={impactQuery.data}
				loading={impactQuery.isPending}
				error={impactQuery.isError ? toApiError(impactQuery.error).message : null}
				onRetry={() => void impactQuery.refetch()}
				pending={remove.isPending}
				onConfirm={({ force, choice }) => {
					if (removing?.type.id) remove.mutate({ id: removing.type.id, force, choice });
					else setRemoving(null);
				}}
			/>
		</>
	);
}

function SubjectTypeCard({
	type,
	count,
	onOpen,
	onRename,
	onRemove,
	canEdit,
	canRemove,
}: {
	type: SubjectTypeSchema;
	count: number;
	onOpen: () => void;
	onRename: () => void;
	onRemove: (count: number) => void;
	canEdit: boolean;
	canRemove: boolean;
}) {
	const fields = type.fields ?? [];
	const Icon = TYPE_ICONS[type.type] ?? FolderOpen;
	const label = type.label || type.type;
	return (
		<CatalogCard
			title={label}
			icon={Icon}
			ariaLabel={`打开${label}的档案清单`}
			badges={
				<Tag variant="outline" className="border-transparent bg-hue-blue-soft text-hue-blue-fg">
					{count} 份档案
				</Tag>
			}
			summary={
				fields.length
					? fields.map((field) => field.label || field.key).join(" · ")
					: "还没有字段，进入后可以新建档案并定义字段。"
			}
			metrics={[
				{ label: "字段", value: `${fields.length} 个` },
				{ label: "固定字段", value: `${fields.filter((field) => field.fixed).length} 个` },
				{ label: "档案", value: `${count} 份` },
			]}
			footer={`共 ${count} 份档案`}
			onOpen={onOpen}
			actions={
				canEdit || canRemove ? (
					<>
						{canEdit ? (
							<ActionIconButton label={`编辑${label}类型`} onClick={onRename}>
								<Pencil className="size-3.5" />
							</ActionIconButton>
						) : null}
						{canRemove ? (
							<ActionIconButton label={`删除类型${label}`} tone="danger" onClick={() => onRemove(count)}>
								<Trash2 className="size-3.5" />
							</ActionIconButton>
						) : null}
					</>
				) : undefined
			}
		/>
	);
}

/** 类型定义编辑:显示名 + 字段结构。档案里只存值,字段结构统一从这里维护。 */
function SubjectTypeEditor({ type, onClose }: { type: SubjectTypeSchema | null; onClose: () => void }) {
	const queryClient = useQueryClient();
	const [name, setName] = useState(type?.label ?? "");
	const [code, setCode] = useState(type?.type ?? "");
	const [fields, setFields] = useState<RuleRow<AttributeDraft>[]>(() =>
		(type?.fields ?? []).map((field) =>
			ruleRow({
				label: field.label ?? "",
				key: field.key,
				keyEdited: true,
				type: field.type as SubjectAttribute["type"],
				value: "",
				masked: field.masked,
				original: { type: field.type as SubjectAttribute["type"], label: field.label },
			}),
		),
	);
	const save = useMutation({
		...dataApi.subjectTypes.save.mutationOptions(),
		onSuccess: () => {
			toast.success("已保存");
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
			onClose();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	function submit() {
		const trimmed = requiredText(name, "类型名称");
		const defs = fields.map(({ data }) => {
			const label = data.label.trim() || data.key;
			if (!label) throw new Error("请填写显示名");
			return {
				key: data.key.trim() || pinyinKey(label),
				label,
				type: data.type,
				fixed: true,
				masked: Boolean(data.masked),
			};
		});
		uniqueText(
			defs.map((field) => field.key),
			"业务键",
		);
		save.mutate({ id: type?.id, input: { code: requiredText(code, "类型码"), name: trimmed, fields: defs } });
	}
	return (
		<DataEditorDialog
			title={type ? "编辑主体类型" : "新建主体类型"}
			description="类型是档案的容器:类型名显示在卡片上,字段结构决定这类档案有哪些字段。"
			pending={save.isPending}
			error={save.isError ? toApiError(save.error).message : null}
			onCancel={onClose}
			onSubmit={submit}
		>
			{type ? null : (
				<DetailRow label="类型码" htmlFor="data-subject-type-code" hint="程序内部用它区分类型,建档后不常改;如 people。">
					<Input
						id="data-subject-type-code"
						value={code}
						maxLength={36}
						placeholder="如 visitor"
						onChange={(event) => setCode(event.target.value)}
					/>
				</DetailRow>
			)}
			<DetailRow label="类型名称" htmlFor="data-subject-type-name">
				<Input
					id="data-subject-type-name"
					aria-label="类型名称"
					value={name}
					maxLength={128}
					onChange={(event) => setName(event.target.value)}
				/>
			</DetailRow>
			<RuleGrid
				label="固定字段"
				itemLabel="字段"
				template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6.5rem_5rem_6rem_1.5rem]"
				header={["显示名", "业务键", "字段类型", "脱敏", ""]}
				hint="固定字段默认出现在档案清单的列里,也参与搜索。业务键默认按显示名生成,可以改;删除字段只去掉固定列定义,档案里已有的值保留为扩展字段,随时可以再固定回来。"
				rows={fields}
				create={emptyAttribute}
				onChange={setFields}
				canRemove={() => true}
				render={(field, set) => [
					<Input
						key="n"
						aria-label="显示名"
						value={field.label}
						placeholder="如 房屋编码"
						onChange={(event) => {
							const label = event.target.value;
							set({ ...field, label, ...(field.keyEdited ? {} : { key: pinyinKey(label.trim()) }) });
						}}
					/>,
					<Input
						key="k"
						aria-label="业务键"
						value={field.key}
						placeholder="默认按显示名生成"
						className="font-mono text-xs"
						onChange={(event) => set({ ...field, key: event.target.value, keyEdited: true })}
					/>,
					<RuleSelect
						key="t"
						label="字段类型"
						value={field.type}
						options={valueTypeOptions}
						onChange={(next) => {
							if (next) set({ ...field, type: next });
						}}
					/>,
					<span key="m" className="flex items-center justify-center">
						<Switch
							aria-label={`${field.label || "该字段"}脱敏`}
							checked={Boolean(field.masked)}
							onCheckedChange={(next) => set({ ...field, masked: next })}
						/>
					</span>,
				]}
			/>
			{type?.id ? (
				<ExtensionFields
					typeId={type.id}
					fixedKeys={fields.map(({ data }) => data.key)}
					onPromote={(field) =>
						setFields([
							...fields,
							ruleRow({
								label: field.label || field.key,
								key: field.key,
								keyEdited: true,
								type: field.type as SubjectAttribute["type"],
								value: "",
								original: { type: field.type as SubjectAttribute["type"], label: field.label },
							}),
						])
					}
				/>
			) : null}
		</DataEditorDialog>
	);
}

/** 扩展字段统计:不在固定字段里、但档案里已经有值的键,可以一键升为固定字段。 */
function ExtensionFields({
	typeId,
	fixedKeys,
	onPromote,
}: {
	typeId: string;
	fixedKeys: string[];
	onPromote: (field: SubjectFieldUsage) => void;
}) {
	const query = useQuery(dataApi.subjectTypes.extensions.queryOptions(typeId));
	const rows = (query.data ?? []).filter((field) => !fixedKeys.includes(field.key));
	return (
		<div className="space-y-2">
			<div className="text-sm font-medium">扩展字段</div>
			<p className="text-xs text-muted-foreground">
				导入时自动出现、没有设为固定的字段。升为固定后会进入清单列,值和历史都不变。
			</p>
			{query.isPending ? <SkeletonList rows={2} avatar={false} /> : null}
			{!query.isPending && rows.length === 0 ? <p className="text-xs text-muted-foreground">还没有扩展字段。</p> : null}
			<div className="max-h-48 space-y-1 overflow-auto">
				{rows.map((field) => (
					<div key={field.key} className="flex items-center gap-2 rounded-md border border-border px-2 py-1.5">
						<span className="min-w-0 flex-1 truncate text-sm">{field.label || field.key}</span>
						<span className="text-xs text-muted-foreground">
							{field.count}/{field.total} 份有值
						</span>
						<ActionButton onClick={() => onPromote(field)}>设为固定</ActionButton>
					</div>
				))}
			</div>
		</div>
	);
}

function SubjectTypesDialog({
	open,
	types,
	onClose,
}: {
	open: boolean;
	types: SubjectTypeSchema[];
	onClose: () => void;
}) {
	return (
		<DetailDialog
			open={open}
			onOpenChange={(next) => (next ? null : onClose())}
			title="主体类型"
			sizeClass="sm:max-w-2xl"
		>
			{types.length === 0 ? <p className="text-sm text-muted-foreground">还没有主体类型。</p> : null}
			<div className="space-y-4">
				{types.map((type) => (
					<div key={type.type} className="space-y-1.5">
						<div className="text-sm font-medium">{type.label || type.type}</div>
						<ul className="grid grid-cols-2 gap-x-4 gap-y-1 text-xs text-muted-foreground sm:grid-cols-3">
							{(type.fields ?? []).map((field) => (
								<li key={field.key} className="truncate">
									{field.label || field.key}
									{field.type !== "text" ? (
										<span className="ml-1 text-muted-foreground">
											{valueTypeOptions.find((option) => option.value === field.type)?.label || field.type}
										</span>
									) : null}
								</li>
							))}
						</ul>
					</div>
				))}
			</div>
		</DetailDialog>
	);
}
