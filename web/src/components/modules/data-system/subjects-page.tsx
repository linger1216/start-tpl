import { useQuery } from "@tanstack/react-query";
import { Library } from "lucide-react";
import { useState } from "react";
import { DetailDialog } from "#/components/modules/shared/detail-dialog";
import { PaginationControl } from "#/components/modules/shared/pagination-control";
import { ActionButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Spinner } from "#/components/ui/spinner";
import { Switch } from "#/components/ui/switch";
import {
	type DataSubject,
	type DataSubjectInput,
	dataApi,
	type FieldValue,
	type SubjectAttribute,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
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
	valueTypes,
} from "./editor-kit";
import { FieldProvenance } from "./provenance";
import { type DataEditorProps, DataResourcePage } from "./resource-page";

const SUBJECT_NAME_HISTORY = "subjectName";
const booleanOptions = [
	{ value: "true", label: "是" },
	{ value: "false", label: "否" },
] as const;

type AttributeDraft = {
	key: string;
	type: SubjectAttribute["type"];
	lookup: boolean;
	editable: boolean;
	nextValue: string | null | undefined;
	original?: SubjectAttribute;
};

const emptyAttribute = (): AttributeDraft => ({
	key: "",
	type: "text",
	lookup: false,
	editable: true,
	nextValue: undefined,
});

function decimalSignature(value: string) {
	const match = /^([+-]?)([0-9]*)(?:\.([0-9]*))?(?:e([+-]?[0-9]+))?$/i.exec(value);
	if (!match) return null;
	const [, sign, whole = "", fraction = "", exponent = "0"] = match;
	const digits = (whole + fraction).replace(/^0+/, "");
	if (!digits) return "0";
	const significant = digits.replace(/0+$/, "");
	const scale = Number(exponent) - fraction.length + digits.length - significant.length;
	return `${sign === "-" ? "-" : ""}${significant}e${scale}`;
}

function parseAttributeValue(field: AttributeDraft): FieldValue | undefined {
	const value = field.nextValue;
	if (value == null) return value;
	if (field.type === "text") return value;
	if (value === "") return undefined;
	if (field.type === "boolean") return value === "true";
	if (field.type === "number") {
		const number = Number(value);
		if (!Number.isFinite(number)) throw new Error(`字段「${field.key}」需要有效数字`);
		if (
			(Number.isInteger(number) && !Number.isSafeInteger(number)) ||
			decimalSignature(value) !== decimalSignature(String(number))
		) {
			throw new Error(`字段「${field.key}」超出数字精度，需精确保留时请使用文本字段`);
		}
		return number;
	}
	return value;
}

function inputValue(field: AttributeDraft) {
	if (field.nextValue === null) return "";
	if (field.nextValue !== undefined) return field.nextValue;
	return field.original?.value == null ? "" : String(field.original.value);
}

function SubjectEditor({ initial, onSave, ...dialog }: DataEditorProps<DataSubject, DataSubjectInput>) {
	const [basics, setBasics] = useState(() => ({
		subjectName: initial?.subjectName ?? "",
		subjectType: initial?.subjectType ?? "",
		status: initial?.status ?? 1,
	}));
	const [attrs, setAttrs] = useState<RuleRow<AttributeDraft>[]>(() =>
		Object.entries(initial?.attrs ?? {}).map(([key, value]) =>
			ruleRow({ ...emptyAttribute(), key, ...value, original: value }),
		),
	);

	function saveSubject() {
		const subjectName = requiredText(basics.subjectName, "名称");
		const subjectType = requiredText(basics.subjectType, "主体类型");
		const fields = attrs.map(({ data }) => {
			const key = requiredText(data.key, "字段名称");
			if (key === SUBJECT_NAME_HISTORY) throw new Error(`字段名称「${SUBJECT_NAME_HISTORY}」由系统保留`);
			const value = parseAttributeValue(data);
			return [key, { type: data.type, lookup: data.lookup, editable: data.editable, value }] as const;
		});
		uniqueText(
			fields.map(([key]) => key),
			"字段名称",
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
			<DetailRow label="主体类型" htmlFor="data-subject-type" hint="填写类型编码，例如 house。同类主体使用相同编码。">
				<Input
					id="data-subject-type"
					readOnly={Boolean(initial)}
					maxLength={36}
					value={basics.subjectType}
					onChange={(event) => setBasics({ ...basics, subjectType: event.target.value })}
				/>
			</DetailRow>
			<RuleGrid
				label="档案字段"
				itemLabel="字段"
				template="grid-cols-[minmax(0,1fr)_6rem_minmax(0,1.4fr)_3.5rem_3.5rem_1.5rem]"
				header={["字段名称", "字段类型", "字段值", "查找", "可编辑"]}
				rows={attrs}
				create={emptyAttribute}
				onChange={setAttrs}
				canRemove={(field) => !field.original}
				render={(field, set) => {
					const lockedValue = field.original?.editable === false;
					const currentText = inputValue(field);
					const explicitlyCleared = field.nextValue === null;
					return [
						<Input
							key="k"
							aria-label="字段名称"
							readOnly={Boolean(field.original)}
							value={field.key}
							placeholder="如 房屋编码"
							onChange={(event) => set({ ...field, key: event.target.value })}
						/>,
						<RuleSelect
							key="t"
							label="字段类型"
							value={field.type}
							options={valueTypeOptions}
							disabled={field.original?.value !== undefined}
							onChange={(type) => {
								if (type) set({ ...field, type, nextValue: undefined });
							}}
						/>,
						<div key="v" className="flex min-w-0 items-center gap-1.5">
							{lockedValue ? (
								<span className="truncate">{fieldValueText(field.original?.value)}</span>
							) : field.type === "boolean" ? (
								<span className="min-w-0 flex-1">
									<RuleSelect
										label="字段值"
										value={currentText === "true" || currentText === "false" ? currentText : ""}
										options={booleanOptions}
										emptyLabel="未填写"
										onChange={(nextValue) => set({ ...field, nextValue })}
									/>
								</span>
							) : (
								<Input
									aria-label="字段值"
									className="min-w-0 flex-1"
									value={currentText}
									type={field.type === "text" ? "text" : field.type}
									step={field.type === "number" ? "any" : undefined}
									onChange={(event) => set({ ...field, nextValue: event.target.value })}
								/>
							)}
							{!lockedValue && (currentText !== "" || field.original?.value !== undefined || explicitlyCleared) ? (
								<ActionButton onClick={() => set({ ...field, nextValue: explicitlyCleared ? undefined : null })}>
									{explicitlyCleared ? "撤销清空" : "清空"}
								</ActionButton>
							) : null}
						</div>,
						<Switch
							key="l"
							aria-label="参与主体查找"
							checked={field.lookup}
							onCheckedChange={(lookup) => set({ ...field, lookup })}
						/>,
						<Switch
							key="e"
							aria-label="允许手工编辑"
							checked={field.editable}
							onCheckedChange={(editable) => set({ ...field, editable })}
						/>,
					];
				}}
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
	return (
		<DetailDialog
			open
			title={`字段历史 · ${fieldKey === SUBJECT_NAME_HISTORY ? "主体名称" : fieldKey}`}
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
			<DetailTable
				title="档案字段"
				count={attrs.length}
				template="grid-cols-[2rem_minmax(0,1fr)_minmax(0,1.2fr)_3.5rem_2.75rem_2.75rem_3rem]"
				header={["", "字段名", "当前值", "类型", "查找", "可编辑", "历史"]}
				rows={attrs.map(([key, attr], index) => ({
					key,
					cells: [
						<RowIndex key="i" index={index} />,
						<span key="k" className="truncate font-mono text-xs" title={key}>
							{key}
						</span>,
						<span key="v" className="truncate" title={fieldValueText(attr.value)}>
							{fieldValueText(attr.value)}
						</span>,
						<span key="t">{valueTypes[attr.type]}</span>,
						<span key="l" className="text-xs text-muted-foreground">
							{attr.lookup ? "是" : "—"}
						</span>,
						<span key="e" className="text-xs text-muted-foreground">
							{attr.editable ? "是" : "—"}
						</span>,
						<span key="h">
							<ActionButton aria-label={`${key}历史`} onClick={() => setFieldKey(key)}>
								历史
							</ActionButton>
						</span>,
					],
				}))}
			/>
			{fieldKey ? (
				<FieldHistoryDialog key={fieldKey} record={record} fieldKey={fieldKey} onClose={() => setFieldKey(null)} />
			) : null}
		</div>
	);
}

export function DataSubjectsPage() {
	return (
		<DataResourcePage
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
		/>
	);
}
