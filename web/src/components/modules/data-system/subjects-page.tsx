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
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Card } from "#/components/ui/card";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import {
	type DataSubject,
	type DataSubjectInput,
	dataApi,
	type SubjectAttribute,
	type SubjectTypeSchema,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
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

const NEW_TYPE = "__new__";

type AttributeDraft = {
	/** 用户写的中文名;业务键由它自动转拼音。 */
	label: string;
	key: string;
	type: SubjectAttribute["type"];
	original?: SubjectAttribute;
};

const emptyAttribute = (): AttributeDraft => ({
	label: "",
	key: "",
	type: "text",
});

export function SubjectEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
	const { options: typeOptions, labelOf } = useSubjectTypes();
	const [basics, setBasics] = useState(() => ({
		subjectName: initial?.subjectName ?? "",
		subjectType: initial?.subjectType ?? "",
		status: initial?.status ?? 1,
	}));
	// 新建类型时才展开编码输入框;平时只从已有的中文类型里选。
	const [newTypeCode, setNewTypeCode] = useState("");
	const [attrs, setAttrs] = useState<RuleRow<AttributeDraft>[]>(() =>
		Object.entries(initial?.attrs ?? {}).map(([key, value]) =>
			ruleRow({ ...emptyAttribute(), ...value, key, label: value.label ?? "", original: value }),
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
		const subjectType =
			basics.subjectType === NEW_TYPE
				? requiredText(newTypeCode, "类型编码")
				: requiredText(basics.subjectType, "主体类型");
		const fields = attrs.map(({ data }) => {
			// 已有字段没起中文名也能保存(显示时退回业务键);新字段必须有名字。
			const label = data.label.trim() || (data.original ? data.key : "");
			if (!label) throw new Error("请填写字段名");
			// 业务键由中文名自动生成,已有字段沿用原键;界面不再让人维护它。
			const key = data.original ? data.key : pinyinKey(label);
			if (!key) throw new Error(`字段「${label}」无法生成业务键，请换个名称`);
			// 档案值只从导入写入,这里只维护字段定义;不带 value 时服务端保留原值。
			return [key, { type: data.type, label }] as const;
		});
		uniqueText(
			fields.map(([key]) => key),
			"字段名",
		);
		// 删掉的字段要显式告诉服务端:没出现在 attrs 里不代表要删。
		const kept = new Set(fields.map(([key]) => key));
		const removeAttrs = Object.keys(initial?.attrs ?? {}).filter((key) => !kept.has(key));
		onSave({
			...basics,
			subjectName,
			subjectType,
			attrs: Object.fromEntries(fields),
			...(removeAttrs.length ? { removeAttrs } : {}),
		});
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑主体档案" : "新建主体档案"}
			description="定义这类档案有哪些字段。字段名用中文,导入的数据按字段写入。"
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
				{/* 编辑时只读显示中文类型;新建时从已有类型里选,确实要新开一类才展开编码输入。 */}
				{initial ? (
					<Input id="data-subject-type" readOnly value={labelOf(basics.subjectType)} />
				) : (
					<div className="space-y-2">
						<RuleSelect
							id="data-subject-type"
							label="主体类型"
							value={basics.subjectType}
							options={[...typeOptions, { value: NEW_TYPE, label: "新建类型…" }]}
							emptyLabel="请选择"
							onChange={(subjectType) => setBasics({ ...basics, subjectType })}
						/>
						{basics.subjectType === NEW_TYPE ? (
							<Input
								aria-label="新类型编码"
								placeholder="新类型的编码，如 visitor"
								maxLength={36}
								value={newTypeCode}
								onChange={(event) => setNewTypeCode(event.target.value)}
							/>
						) : null}
					</div>
				)}
			</DetailRow>
			<RuleGrid
				label="档案字段"
				itemLabel="字段"
				template="grid-cols-[minmax(0,1fr)_7rem_1.5rem]"
				header={["字段名", "字段类型"]}
				hint="字段名用中文,业务键按它自动生成。档案里有没有取值,由导入的数据决定;映射里选中的字段都能参与查找。"
				rows={attrs}
				create={emptyAttribute}
				onChange={setAttrs}
				canRemove={() => true}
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
						disabled={field.original?.value !== undefined}
						onChange={(type) => {
							if (type) set({ ...field, type });
						}}
					/>,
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
	const queryClient = useQueryClient();
	const { types, labelOf } = useSubjectTypes();
	const [typesOpen, setTypesOpen] = useState(false);
	// 卡片页也要能直接建档,不然得先点进某个类型才行。
	const canAdd = useHasPerm("sys:data_subject:add");
	const [creating, setCreating] = useState(false);
	const create = useMutation({
		...dataApi.subjects.save.mutationOptions(),
		onSuccess: () => {
			toast.success("已保存");
			setCreating(false);
			void queryClient.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
			void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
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
				<Button size="sm" onClick={() => setCreating(true)}>
					<Plus className="size-3.5" /> 新建档案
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
						onOpen={(type) => void navigate({ to: "/data-system/subjects", search: { subjectType: type } })}
					/>
					{types.length === 0 ? <p className="text-sm text-muted-foreground">还没有主体类型。</p> : null}
				</PageFrame>
				{dialogs}
				{creating ? (
					<SubjectEditor
						initial={null}
						pending={create.isPending}
						error={create.isError ? toApiError(create.error).message : null}
						onCancel={() => setCreating(false)}
						onSave={(input) => create.mutate({ input })}
					/>
				) : null}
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
				columns={subjectType ? [] : [{ key: "type", label: "主体类型", render: (row) => labelOf(row.subjectType) }]}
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
						{basics}
					</>
				}
			/>
			{dialogs}
		</>
	);
}

const TYPE_ICONS: Record<string, typeof Users> = {
	people: Users,
	company: Building2,
	house: Home,
	area: MapPin,
};

/** 主体类型的卡片栅格:版式与「我的任务」的卡片一致 —— 卡片本身可点,按钮浮在上层。 */
function SubjectTypeCards({ types, onOpen }: { types: SubjectTypeSchema[]; onOpen: (type: string) => void }) {
	const queryClient = useQueryClient();
	const [renaming, setRenaming] = useState<{ type: SubjectTypeSchema; label: string } | null>(null);
	const [removing, setRemoving] = useState<{ type: SubjectTypeSchema; count: number } | null>(null);
	const refresh = () => {
		void queryClient.invalidateQueries({ queryKey: dataApi.subjectTypes.all.queryOptions().queryKey });
		void queryClient.invalidateQueries({ queryKey: dataApi.subjects.queryKey });
	};
	const save = useMutation({
		...dataApi.subjects.save.mutationOptions(),
		onSuccess: () => {
			toast.success("已保存");
			setRenaming(null);
			refresh();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	const remove = useMutation({
		...dataApi.subjects.remove.mutationOptions(),
		onSuccess: () => {
			toast.success("已删除");
			setRemoving(null);
			refresh();
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	// 改名写进类型定义档案;没有定义档案时补建一份(只带字段结构,不出现数据)。
	function renameType(type: SubjectTypeSchema, label: string) {
		const name = label.trim();
		if (!name) return;
		if (type.definitionId) {
			save.mutate({
				id: type.definitionId,
				input: { subjectName: name, subjectType: type.type, attrs: {}, status: 0 },
			});
			return;
		}
		const attrs = Object.fromEntries(
			type.fields.map((field) => [field.key, { type: field.type as SubjectAttribute["type"], label: field.label }]),
		);
		save.mutate({ input: { subjectName: name, subjectType: type.type, attrs, status: 0 } });
	}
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
			<StatCards items={stats} />
			<div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
				{types.map((type, index) => (
					<SubjectTypeCard
						key={type.type}
						type={type}
						count={counts[index]?.data ?? 0}
						onOpen={() => onOpen(type.type)}
						onRename={() => setRenaming({ type, label: type.label || type.type })}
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
			{renaming ? (
				<DataEditorDialog
					title="修改类型名称"
					description="类型名只影响卡片与页签上的显示,不会改动档案里的字段。"
					pending={save.isPending}
					error={save.isError ? toApiError(save.error).message : null}
					onCancel={() => setRenaming(null)}
					onSubmit={() => renameType(renaming.type, renaming.label)}
				>
					<Input
						aria-label="类型名称"
						value={renaming.label}
						autoFocus
						onChange={(event) => setRenaming({ ...renaming, label: event.target.value })}
					/>
				</DataEditorDialog>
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
					if (removing?.type.definitionId) remove.mutate(removing.type.definitionId);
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
					<ActionIconButton label={`修改${label}的类型名`} onClick={onRename}>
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
