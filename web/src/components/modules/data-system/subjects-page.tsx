import { useQuery } from "@tanstack/react-query";
import { Library } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Spinner } from "#/components/ui/spinner";
import { Switch } from "#/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { type DataSubject, type DataSubjectInput, dataApi, type SubjectAttribute } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { pinyinKey } from "#/lib/pinyin-key";
import { formatLocalDateTime } from "#/lib/time";
import { DetailTable, RowIndex } from "./detail-kit";
import {
	ConfigBasics,
	DataEditorDialog,
	fieldValueText,
	RuleGrid,
	type RuleRow,
	RuleSelect,
	requiredText,
	ruleRow,
	uniqueText,
	valueTypeOptions,
} from "./editor-kit";
import { FieldProvenance } from "./provenance";
import { type DataEditorProps, DataResourcePage } from "./resource-page";
import { RelatedDataView, SubjectRelationsView } from "./subject-relations";

const SUBJECT_NAME_HISTORY = "subjectName";

/** 已有档案的主体类型,给新建时的下拉参考。 */
function uniqueTypes(rows: DataSubject[]): string[] {
	return Array.from(new Set(rows.map((row) => row.subjectType).filter(Boolean))).sort();
}

type AttributeDraft = {
	/** 用户写的中文名;业务键由它自动转拼音,也可以手改。 */
	label: string;
	key: string;
	keyEdited: boolean;
	type: SubjectAttribute["type"];
	lookup: boolean;
	original?: SubjectAttribute;
};

const emptyAttribute = (): AttributeDraft => ({
	label: "",
	key: "",
	keyEdited: false,
	type: "text",
	lookup: false,
});

function SubjectEditor({ initial, prefill, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
	// 已有类型给下拉参考:手填新编码仍然允许,但多数情况是从已有类型里选。
	const known = useQuery({ ...dataApi.subjects.all.queryOptions({}), select: (rows) => uniqueTypes(rows) });
	const knownTypes = known.data ?? [];
	const [basics, setBasics] = useState(() => ({
		subjectName: initial?.subjectName ?? "",
		subjectType: initial?.subjectType ?? "",
		status: initial?.status ?? 1,
	}));
	const [attrs, setAttrs] = useState<RuleRow<AttributeDraft>[]>(() =>
		Object.entries(initial?.attrs ?? {}).map(([key, value]) =>
			ruleRow({ ...emptyAttribute(), key, keyEdited: true, label: value.label ?? "", ...value, original: value }),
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
		const fields = attrs.map(({ data }) => {
			const label = data.label.trim();
			const key = requiredText(data.key.trim() || pinyinKey(label), "业务键");
			if (key === SUBJECT_NAME_HISTORY) throw new Error(`业务键「${SUBJECT_NAME_HISTORY}」由系统保留`);
			// 档案值只从导入写入,这里只维护字段定义;不带 value 时服务端保留原值。
			return [key, { type: data.type, lookup: data.lookup, ...(label ? { label } : {}) }] as const;
		});
		uniqueText(
			fields.map(([key]) => key),
			"业务键",
		);
		onSave({ ...basics, subjectName, subjectType, attrs: Object.fromEntries(fields) });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑主体档案" : "新建主体档案"}
			description="为当前主体定义档案字段和参与查找的标识。"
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
				hint="同类主体使用相同编码;下面的数据流程按它过滤,写错一个字母档案就会另起一类。"
			>
				{/* 建档后类型不可改,所以编辑时退成只读文本;新建时给已有类型下拉,也允许填新编码。 */}
				{initial ? (
					<Input id="data-subject-type" readOnly value={basics.subjectType} />
				) : (
					<>
						<Input
							id="data-subject-type"
							list="data-subject-type-options"
							maxLength={36}
							placeholder="如 house"
							value={basics.subjectType}
							onChange={(event) => setBasics({ ...basics, subjectType: event.target.value })}
						/>
						<datalist id="data-subject-type-options">
							{knownTypes.map((type) => (
								<option key={type} value={type} />
							))}
						</datalist>
					</>
				)}
			</DetailRow>
			<RuleGrid
				label="档案字段"
				itemLabel="字段"
				template="grid-cols-[minmax(0,1fr)_minmax(0,1fr)_6rem_3.5rem_1.5rem]"
				header={["字段名", "业务键", "字段类型", "查找"]}
				rows={attrs}
				create={emptyAttribute}
				onChange={setAttrs}
				canRemove={(field) => !field.original}
				render={(field, set) => [
					<Input
						key="n"
						aria-label="字段名"
						value={field.label}
						placeholder="如 房屋编码"
						onChange={(event) => {
							const label = event.target.value;
							// 没手改过业务键就跟着中文名走;改过之后保持用户的选择。
							set({ ...field, label, ...(field.keyEdited ? {} : { key: pinyinKey(label) }) });
						}}
					/>,
					<Input
						key="k"
						aria-label="业务键"
						className="font-mono text-xs"
						value={field.key}
						readOnly={Boolean(field.original)}
						title={field.original ? "已有数据映射引用此业务键，不能修改" : undefined}
						placeholder="自动生成"
						onChange={(event) => set({ ...field, key: event.target.value, keyEdited: true })}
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
					<Switch
						key="l"
						aria-label="参与主体查找"
						checked={field.lookup}
						onCheckedChange={(lookup) => set({ ...field, lookup })}
					/>,
				]}
			/>
		</DataEditorDialog>
	);
}

function FieldHistoryDialog({
	record,
	fieldKey,
	onClose,
}: {
	record: DataSubject;
	fieldKey: string;
	onClose: () => void;
}) {
	const [page, setPage] = useState(1);
	const pageSize = 20;
	const history = useQuery(dataApi.fieldHistory.queryOptions(record.id, fieldKey, page, pageSize));
	const rows = history.data?.rows ?? [];
	// 标题用字段的中文名,业务键只在没有中文名时兜底。
	const fieldName = fieldKey === SUBJECT_NAME_HISTORY ? "主体名称" : record.attrs[fieldKey]?.label || fieldKey;
	return (
		<DetailDialog
			open
			title={`字段历史 · ${fieldName}`}
			description={record.subjectName}
			onOpenChange={(open) => {
				if (!open) onClose();
			}}
		>
			{history.isPending ? <Spinner className="size-4" /> : null}
			{history.isError ? <Alert variant="danger">{toApiError(history.error).message}</Alert> : null}
			{history.isSuccess && !rows.length ? <p className="text-sm text-muted-foreground">暂无历史值。</p> : null}
			{rows.length ? (
				<ol className="space-y-2">
					{rows.map((entry) => (
						<li key={entry.version} className="rounded-md border border-border px-3 py-2">
							<div className="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-2 text-xs text-muted-foreground">
								<span className="font-medium text-foreground">
									{fieldValueText(entry.beforePresent ? entry.before : undefined)} → {fieldValueText(entry.value)}
								</span>
								<time dateTime={entry.updatedAt}>{formatLocalDateTime(entry.updatedAt) || entry.updatedAt}</time>
							</div>
							<DetailRow label="操作人">{entry.actorId}</DetailRow>
							<DetailRow label="来源">
								<FieldProvenance source={entry.source} />
							</DetailRow>
						</li>
					))}
				</ol>
			) : null}
			{(history.data?.total ?? 0) > pageSize ? (
				<PaginationControl page={page} pageSize={pageSize} total={history.data?.total ?? 0} onPageChange={setPage} />
			) : null}
		</DetailDialog>
	);
}

function SubjectDetails({ record }: { record: DataSubject }) {
	const [fieldKey, setFieldKey] = useState<string | null>(null);
	const attrs = Object.entries(record.attrs ?? {});
	return (
		<div className="space-y-4">
			<div>
				<DetailRow label="主体名称">
					<div className="flex items-baseline justify-between gap-3">
						<span>{record.subjectName}</span>
						<ActionButton aria-label="主体名称历史" onClick={() => setFieldKey(SUBJECT_NAME_HISTORY)}>
							历史
						</ActionButton>
					</div>
				</DetailRow>
				<DetailRow label="主体类型">{record.subjectType}</DetailRow>
			</div>
			{/* 业务键、字段类型、查找这些是配置,在编辑器里维护;详情看的是数据本身和它的来路。 */}
			<Tabs variant="card" defaultValue="data">
				<TabsList>
					<TabsTrigger value="data">数据关联</TabsTrigger>
					<TabsTrigger value="structure">关系构成</TabsTrigger>
				</TabsList>
				<TabsContent value="data" className="space-y-4">
					<DetailTable
						title="档案字段"
						count={attrs.length}
						template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,2fr)_3rem]"
						header={["", "字段名", "当前值", "历史"]}
						rows={attrs.map(([key, attr], index) => ({
							key,
							cells: [
								<RowIndex key="i" index={index} />,
								<span key="n" className="truncate" title={attr.label ?? key}>
									{attr.label || key}
								</span>,
								<span key="v" className="truncate" title={fieldValueText(attr.value)}>
									{fieldValueText(attr.value)}
								</span>,
								<span key="h">
									<ActionButton aria-label={`${attr.label || key}历史`} onClick={() => setFieldKey(key)}>
										历史
									</ActionButton>
								</span>,
							],
						}))}
					/>
					<RelatedDataView id={record.id} />
				</TabsContent>
				<TabsContent value="structure">
					<SubjectRelationsView id={record.id} name={record.subjectName} type={record.subjectType} />
				</TabsContent>
			</Tabs>
			{fieldKey ? (
				<FieldHistoryDialog key={fieldKey} record={record} fieldKey={fieldKey} onClose={() => setFieldKey(null)} />
			) : null}
		</div>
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
	return (
		<DataResourcePage
			openId={openId}
			initialSubjectType={subjectType}
			createId={createType}
			title="主体档案"
			description="手工建立主体，维护档案字段和查找标识，查看每个字段的变更来源。"
			Icon={Library}
			permission="data_subject"
			resource={dataApi.subjects}
			getName={(row) => row.subjectName}
			columns={[{ key: "type", label: "主体类型", render: (row) => row.subjectType }]}
			Editor={SubjectEditor}
			Details={SubjectDetails}
			subjectTypeFilter
			detailSizeClass="sm:max-w-3xl"
		/>
	);
}
