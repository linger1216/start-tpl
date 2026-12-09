import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { Info, Library } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import {
	type DataSubject,
	type DataSubjectInput,
	dataApi,
	type SubjectAttribute,
	type SubjectTypeSchema,
} from "#/lib/api/data-system";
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

function SubjectEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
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
	const { types, options: typeOptions, labelOf } = useSubjectTypes();
	const [typesOpen, setTypesOpen] = useState(false);
	// 老链接用 `?open=` 打开弹窗,现在统一跳到档案详情页。
	const opened = useRef<string | null>(null);
	useEffect(() => {
		if (!openId || opened.current === openId) return;
		opened.current = openId;
		void navigate({ to: "/data-system/subjects/$id", params: { id: openId }, replace: true });
	}, [openId, navigate]);

	return (
		<>
			<DataResourcePage
				initialSubjectType={subjectType}
				createId={createType}
				title="主体档案"
				description="主体档案的清单。点开一份档案查看它的公共字段与各数据源写进来的扩展字段。"
				Icon={Library}
				permission="data_subject"
				resource={dataApi.subjects}
				getName={(row) => row.subjectName}
				columns={[{ key: "type", label: "主体类型", render: (row) => labelOf(row.subjectType) }]}
				Editor={SubjectEditor}
				onDetails={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
				onRowClick={(row) => void navigate({ to: "/data-system/subjects/$id", params: { id: row.id } })}
				subjectTypeFilter
				subjectTypeOptions={typeOptions}
				typeTabs
				headerActions={
					<Button variant="outline" size="sm" onClick={() => setTypesOpen(true)}>
						<Info className="size-3.5" /> 基本信息
					</Button>
				}
			/>
			<SubjectTypesDialog open={typesOpen} types={types} onClose={() => setTypesOpen(false)} />
		</>
	);
}

/** 基本信息 = 每种主体类型有哪些字段。类型本身不是档案,数据都在下面的页签清单里。 */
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
