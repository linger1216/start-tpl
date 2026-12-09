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
import { useEffect, useRef, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { ConfirmDialog } from "#/components/modules/shared/confirm-dialog";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { ExcelExportButton } from "#/components/modules/shared/excel-actions";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Card } from "#/components/ui/card";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Switch } from "#/components/ui/switch";
import { Tag } from "#/components/ui/tag";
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
import { maskValue } from "#/lib/mask";
import { pinyinKey } from "#/lib/pinyin-key";
import {
	ConfigBasics,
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
	/** 用户写的中文名;新字段的业务键由它自动转拼音。 */
	label: string;
	key: string;
	type: SubjectAttribute["type"];
	/** 值按文本编辑,保存时按类型转换。 */
	value: string;
	/** 类型定义里的字段:页面上打码显示,导出仍给原值。 */
	masked?: boolean;
	original?: SubjectAttribute;
};

const emptyAttribute = (): AttributeDraft => ({
	label: "",
	key: "",
	type: "text",
	value: "",
});

/** 把界面上的文本转成档案里的值:数字转数字,布尔转布尔,日期补全到秒。 */
function attributeValue(label: string, type: SubjectAttribute["type"], text: string): FieldValue {
	const trimmed = text.trim();
	if (type === "number") {
		if (!trimmed) return "";
		const value = Number(trimmed);
		if (!Number.isFinite(value)) throw new Error(`字段「${label}」的值必须是数字`);
		return value;
	}
	if (type === "boolean") return text === "是";
	if (type === "date") {
		if (!trimmed) return "";
		// 只写日期时补成当天零点:服务端的日期字段统一按 YYYY-MM-DD HH:MM:SS 存。
		return /^\d{4}-\d{2}-\d{2}$/.test(trimmed) ? `${trimmed} 00:00:00` : trimmed;
	}
	return text;
}

export function SubjectEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
	const { options: typeOptions, labelOf } = useSubjectTypes();
	const [basics, setBasics] = useState(() => ({
		subjectName: initial?.subjectName ?? "",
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
					type: attr.type,
					value: attr.value === undefined || attr.value === null ? "" : String(attr.value),
					original: attr,
				}),
			),
	);
	// 从数据流程页「未配置」点进来:直接把主体类型填好。
	const prefilled = useRef(false);
	useEffect(() => {
		if (!prefill || initial || prefilled.current) return;
		prefilled.current = true;
		setBasics((previous) => ({ ...previous, subjectType: previous.subjectType || prefill }));
	}, [prefill, initial]);

	function saveSubject() {
		const subjectName = requiredText(basics.subjectName, "名称");
		const subjectType = requiredText(basics.subjectType, "主体类型");
		const defs = fields.map((row) => {
			const label = requiredText(row.data.label, "字段名");
			const key = row.data.original ? row.data.key : pinyinKey(label);
			const value = attributeValue(label, row.data.type, row.data.value);
			return { label, key, value, type: row.data.type };
		});
		uniqueText(
			defs.map((def) => def.key),
			"字段名",
		);
		const attrs = Object.fromEntries(
			defs.map((def) => [def.key, { type: def.type, label: def.label, value: def.value } satisfies SubjectAttribute]),
		);
		const removeAttrs = Object.keys(initial?.attrs ?? {}).filter((key) => !(key in attrs));
		onSave({
			...basics,
			subjectName,
			subjectType,
			attrs,
			...(removeAttrs.length ? { removeAttrs } : {}),
		});
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑主体档案" : "新建主体档案"}
			description="档案名称、所属类型与各字段的值。字段可以随时新增、修改或删除。"
			onSubmit={saveSubject}
		>
			<ConfigBasics
				name={basics.subjectName}
				onName={(subjectName) => setBasics({ ...basics, subjectName })}
				status={basics.status}
				onStatus={(status) => setBasics({ ...basics, status })}
			/>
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
			<RuleGrid
				label="档案字段"
				itemLabel="字段"
				template="grid-cols-[minmax(0,1fr)_6rem_minmax(0,1.4fr)_1.5rem]"
				header={["字段名", "类型", "值"]}
				hint="字段名用中文;新字段的业务键按它自动生成。删除字段只从这份档案里去掉,源数据不受影响。"
				rows={fields}
				create={emptyAttribute}
				onChange={setFields}
				canRemove={() => true}
				render={(field, set) => [
					<Input
						key="label"
						aria-label="字段名"
						value={field.label}
						placeholder="如 手机号"
						onChange={(event) => set({ ...field, label: event.target.value })}
					/>,
					<RuleSelect
						key="type"
						label="字段类型"
						value={field.type}
						options={valueTypeOptions}
						disabled={field.original?.value !== undefined && field.original?.value !== ""}
						onChange={(type) => set({ ...field, type: type as SubjectAttribute["type"] })}
					/>,
					field.type === "boolean" ? (
						<RuleSelect
							key="value"
							label="字段值"
							value={field.value}
							options={[
								{ value: "", label: "空" },
								{ value: "是", label: "是" },
								{ value: "否", label: "否" },
							]}
							onChange={(value) => set({ ...field, value })}
						/>
					) : (
						<Input
							key="value"
							aria-label="字段值"
							value={field.value}
							inputMode={field.type === "number" ? "decimal" : undefined}
							placeholder={field.type === "date" ? "YYYY-MM-DD HH:MM:SS" : "值"}
							onChange={(event) => set({ ...field, value: event.target.value })}
						/>
					),
				]}
			/>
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
	const { types, labelOf } = useSubjectTypes();
	const canAdd = useHasPerm("sys:data_subject:add");
	const [typesOpen, setTypesOpen] = useState(false);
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
						canCreate={canAdd}
						onOpen={(type) => void navigate({ to: "/data-system/subjects", search: { subjectType: type } })}
					/>
					{types.length === 0 ? <p className="text-sm text-muted-foreground">还没有主体类型。</p> : null}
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
				getName={(row) => row.subjectName}
				columns={
					subjectType
						? fixedColumns(types.find((item) => item.type === subjectType)?.fields ?? [])
						: [{ key: "type", label: "主体类型", render: (row) => labelOf(row.subjectType) }]
				}
				Editor={SubjectEditor}
				onDetails={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
				onRowClick={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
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
	const all = useQuery({ ...dataApi.subjects.all.queryOptions({ subjectType }), enabled: Boolean(subjectType) });
	const columns = [
		{ key: "name", label: "主体名称" },
		...fixed.map((field) => ({ key: field.key, label: field.label || field.key })),
	];
	const rows = (all.data ?? []).map((row) => ({
		name: row.subjectName,
		...Object.fromEntries(fixed.map((field) => [field.key, row.attrs?.[field.key]?.value ?? ""])),
	}));
	return <ExcelExportButton columns={columns} rows={rows} fileName={`${typeLabel}档案`} />;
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
	canCreate,
	onOpen,
}: {
	types: SubjectTypeSchema[];
	canCreate: boolean;
	onOpen: (type: string) => void;
}) {
	const queryClient = useQueryClient();
	const [editingType, setEditingType] = useState<SubjectTypeSchema | "new" | null>(null);
	const [removing, setRemoving] = useState<{ type: SubjectTypeSchema; count: number } | null>(null);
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
	return (
		<>
			<div className="flex items-center justify-between gap-2">
				<StatCards items={stats} />
				{canCreate ? (
					<Button size="sm" className="shrink-0" onClick={() => setEditingType("new")}>
						<Plus className="size-3.5" /> 新建类型
					</Button>
				) : null}
			</div>
			<div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
				{types.map((type, index) => (
					<SubjectTypeCard
						key={type.type}
						type={type}
						count={counts[index]?.data ?? 0}
						onOpen={() => onOpen(type.type)}
						onRename={() => setEditingType(type)}
						onRemove={(count) => {
							if (count > 0) {
								toast.error(`「${type.label || type.type}」还有 ${count} 份档案，先删除档案再删类型`);
								return;
							}
							setRemoving({ type, count });
						}}
					/>
				))}
			</div>
			{editingType ? (
				<SubjectTypeEditor type={editingType === "new" ? null : editingType} onClose={() => setEditingType(null)} />
			) : null}
			<ConfirmDialog
				open={Boolean(removing)}
				onOpenChange={(open) => {
					if (!open && !remove.isPending) setRemoving(null);
				}}
				title={removing ? `删除类型「${removing.type.label || removing.type.type}」？` : "删除类型"}
				description="只会删除类型定义,不会删除任何档案。"
				isPending={remove.isPending}
				confirmText="删除"
				onConfirm={() => {
					if (removing?.type.id) remove.mutate(removing.type.id);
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
}: {
	type: SubjectTypeSchema;
	count: number;
	onOpen: () => void;
	onRename: () => void;
	onRemove: (count: number) => void;
}) {
	const fields = type.fields ?? [];
	const Icon = TYPE_ICONS[type.type] ?? FolderOpen;
	const label = type.label || type.type;
	return (
		<Card className="group relative flex h-48 min-w-0 flex-col gap-0 bg-card p-4 transition-[border-color] hover:border-primary/50">
			<button
				type="button"
				aria-label={`打开${label}的档案清单`}
				onClick={onOpen}
				className="absolute inset-0 rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
			/>
			<div className="flex min-w-0 items-start justify-between gap-3">
				<h3 className="min-w-0 flex-1 line-clamp-2 text-lg leading-snug font-semibold text-foreground">{label}</h3>
				<span className="grid size-6 shrink-0 place-items-center rounded-md bg-brand-soft text-primary">
					<Icon className="size-3.5" aria-hidden />
				</span>
			</div>
			<div className="mt-2 flex min-h-7 items-center justify-between gap-2">
				<Tag variant="outline">{count} 份档案</Tag>
				<div className="relative z-10 flex shrink-0 items-center gap-3">
					<ActionButton onClick={onOpen}>查看清单</ActionButton>
				</div>
			</div>
			<p className="mt-1 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
				{fields.length
					? fields.map((field) => field.label || field.key).join(" · ")
					: "还没有字段，进入后可以新建档案并定义字段。"}
			</p>
			<div className="mt-auto flex min-w-0 items-center gap-3 border-t border-border/60 pt-2 text-xs text-muted-foreground">
				<span>{fields.length} 个字段</span>
				<span className="ml-auto inline-flex items-center gap-1">
					<Users className="size-3" aria-hidden />共 {count} 份
				</span>
				<span className="relative z-10 flex shrink-0 items-center gap-1">
					<ActionIconButton label={`编辑${label}类型`} onClick={onRename}>
						<Pencil className="size-3.5" />
					</ActionIconButton>
					<ActionIconButton label={`删除类型${label}`} tone="danger" onClick={() => onRemove(count)}>
						<Trash2 className="size-3.5" />
					</ActionIconButton>
				</span>
			</div>
		</Card>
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
			if (!label) throw new Error("请填写字段名");
			return {
				key: data.original ? data.key : pinyinKey(label),
				label,
				type: data.type,
				fixed: true,
				masked: Boolean(data.masked),
			};
		});
		uniqueText(
			defs.map((field) => field.key),
			"字段名",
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
				template="grid-cols-[minmax(0,1fr)_6.5rem_5rem_6rem_1.5rem]"
				header={["字段名", "字段类型", "脱敏", ""]}
				hint="固定字段默认出现在档案清单的列里,也参与搜索。转为扩展字段后档案里的值和历史都保留,随时可以再固定回来。"
				rows={fields}
				create={emptyAttribute}
				onChange={setFields}
				canRemove={() => false}
				rowActions={(_field, _set, id) => (
					<ActionButton onClick={() => setFields(fields.filter((row) => row.id !== id))}>转为扩展</ActionButton>
				)}
				render={(field, set) => [
					<Input
						key="n"
						aria-label="字段名"
						value={field.label}
						placeholder="如 房屋编码"
						onChange={(event) => set({ ...field, label: event.target.value })}
					/>,
					<RuleSelect
						key="t"
						label="字段类型"
						value={field.type}
						options={valueTypeOptions}
						disabled={field.original !== undefined}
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
			{query.isPending ? <p className="text-xs text-muted-foreground">读取中…</p> : null}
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
										<span className="ml-1 opacity-60">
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
