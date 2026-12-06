import { SlidersHorizontal } from "lucide-react";
import { useState } from "react";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Tag } from "#/components/ui/tag";
import type { DataOperator, DataOperatorInput, OperatorOp } from "#/lib/api/data-system";
import { dataApi } from "#/lib/api/data-system";
import { ConfigBasics, DataEditorDialog, RuleSelect, requiredText } from "./editor-kit";
import { type DataEditorProps, DataResourcePage } from "./resource-page";

export const opLabels: Record<OperatorOp, string> = {
	trim: "去首尾空格",
	normalize_date: "日期标准化",
	split_contact: "联系人拆分",
};
const opOptions = (Object.entries(opLabels) as Array<[OperatorOp, string]>).map(([value, label]) => ({ value, label }));

export const DATE_FORMATS = [
	"YYYY-MM-DD",
	"YYYY/MM/DD",
	"YYYY-M-D",
	"YYYY/M/D",
	"DD/MM/YYYY",
	"D/M/YYYY",
	"MM/DD/YYYY",
	"M/D/YYYY",
	"DD-MM-YYYY",
	"MM-DD-YYYY",
	"M/D/YY",
	"M-D-YY",
] as const;

type OperatorDraft = {
	name: string;
	op: OperatorOp;
	formats: string;
	share: 0 | 1;
	status: 0 | 1;
};

function operatorDraft(initial: DataOperator | null): OperatorDraft {
	return {
		name: initial?.name ?? "",
		op: initial?.op ?? "trim",
		formats: initial?.params?.formats?.length ? initial.params.formats.join("，") : "",
		share: initial?.share ?? 0,
		status: initial?.status ?? 1,
	};
}

function OperatorEditor({ initial, onSave, ...dialog }: DataEditorProps<DataOperator, DataOperatorInput>) {
	const [draft, setDraft] = useState(() => operatorDraft(initial));

	function saveOperator() {
		const name = requiredText(draft.name, "名称");
		const params: DataOperatorInput["params"] = { formats: [] };
		if (draft.op === "normalize_date") {
			const formats = draft.formats
				.split(/[,，]/)
				.map((format) => format.trim())
				.filter(Boolean);
			if (!formats.length) throw new Error("日期标准化需要至少一种日期格式");
			params.formats = formats;
		}
		onSave({ name, op: draft.op, params, share: draft.share, status: draft.status });
	}

	return (
		<DataEditorDialog
			{...dialog}
			title={initial ? "编辑治理算子" : "新建治理算子"}
			description="算子是一次配好、可复用的治理规则。治理步骤引用它，并绑定实际字段。"
			onSubmit={saveOperator}
		>
			<ConfigBasics
				name={draft.name}
				onName={(name) => setDraft({ ...draft, name })}
				status={draft.status}
				onStatus={(status) => setDraft({ ...draft, status })}
				shared={draft.share}
				onShared={(share) => setDraft({ ...draft, share })}
			/>
			<DetailRow label="操作" hint="算子被治理步骤引用后，改这里会立即对所有引用生效。">
				<RuleSelect
					label="治理操作"
					value={draft.op}
					options={opOptions}
					onChange={(op) => {
						if (op) setDraft({ ...draft, op });
					}}
				/>
			</DetailRow>
			{draft.op === "normalize_date" ? (
				<DetailRow label="日期格式" htmlFor="data-operator-formats" hint="按先后顺序尝试，多个格式用逗号隔开。">
					<Input
						id="data-operator-formats"
						value={draft.formats}
						placeholder="如 DD/MM/YYYY，YYYY-MM-DD"
						onChange={(event) => setDraft({ ...draft, formats: event.target.value })}
					/>
				</DetailRow>
			) : null}
			<p className="text-xs text-muted-foreground">
				输入与输出由使用它的治理步骤决定：多数算子取一列、产出一列；联系人拆分取一列、产出姓名与手机号两列。
			</p>
		</DataEditorDialog>
	);
}

function OperatorDetails({ record }: { record: DataOperator }) {
	return (
		<div>
			<DetailRow label="操作">
				<Tag variant="outline">{opLabels[record.op]}</Tag>
			</DetailRow>
			<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
			{record.op === "normalize_date" ? (
				<DetailRow label="日期格式">
					<span className="font-mono text-xs">{(record.params.formats ?? []).join("、") || "—"}</span>
				</DetailRow>
			) : (
				<DetailRow label="参数">
					<span className="text-muted-foreground">—</span>
				</DetailRow>
			)}
			<p className="pt-2 text-xs text-muted-foreground">
				算子只定义「怎么做」；输入与输出字段在引用它的治理步骤里绑定。
			</p>
		</div>
	);
}

export function DataOperatorsPage() {
	return (
		<DataResourcePage
			title="治理算子"
			description="把治理操作和参数配成可复用的规则，供数据治理的步骤引用。"
			Icon={SlidersHorizontal}
			permission="data_operator"
			resource={dataApi.operators}
			getName={(row) => row.name}
			columns={[
				{ key: "op", label: "操作", render: (row) => opLabels[row.op] },
				{
					key: "params",
					label: "参数",
					render: (row) => (row.op === "normalize_date" ? (row.params.formats ?? []).join("、") || "—" : "—"),
				},
				{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
			]}
			Editor={OperatorEditor}
			Details={OperatorDetails}
		/>
	);
}
