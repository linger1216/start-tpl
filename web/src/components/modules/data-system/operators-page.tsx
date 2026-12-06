import { useMutation } from "@tanstack/react-query";
import { Play, SlidersHorizontal, X } from "lucide-react";
import { useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import { Input } from "#/components/ui/input";
import { Tag } from "#/components/ui/tag";
import type { DataOperator, DataOperatorInput, OperatorOp } from "#/lib/api/data-system";
import { dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { newId } from "#/lib/ids";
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
		<div className="space-y-4">
			<div>
				<DetailRow label="操作">
					<Tag variant="outline">{opLabels[record.op]}</Tag>
				</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
				{record.op === "normalize_date" ? (
					<DetailRow label="日期格式">
						<span className="font-mono text-xs">{(record.params.formats ?? []).join("、") || "—"}</span>
					</DetailRow>
				) : null}
			</div>
			<OperatorPreview operator={record} />
			<p className="text-xs text-muted-foreground">算子只定义「怎么做」；输入与输出字段在引用它的治理步骤里绑定。</p>
		</div>
	);
}

/**
 * 算子预览 —— 用几条样例跑一遍算子,直接看输出。
 *
 * 样例可改:默认样例覆盖常见形态(带空格 / 多种日期写法 / 姓名手机号),
 * 用户想试自己的数据就改输入框。预览不落库、不影响任何配置。
 */
function OperatorPreview({ operator }: { operator: DataOperator }) {
	const [samples, setSamples] = useState(() => defaultSamples(operator.op).map((value) => ({ id: newId(), value })));
	const preview = useMutation(dataApi.operatorPreview.mutationOptions(operator.id));
	const rows = preview.data?.samples ?? null;

	return (
		<section className="space-y-2">
			<div className="flex items-center justify-between gap-2">
				<h3 className="text-sm font-medium">效果预览</h3>
				<Button
					variant="outline"
					size="sm"
					disabled={preview.isPending}
					onClick={() => preview.mutate(samples.map((sample) => sample.value))}
				>
					<Play className="size-3.5" />
					{preview.isPending ? "运行中…" : "运行预览"}
				</Button>
			</div>
			<div className="space-y-1.5 rounded-md border border-border p-2">
				{samples.map((sample, index) => (
					<div key={sample.id} className="flex items-center gap-2">
						<span className="w-8 shrink-0 text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>
						<Input
							aria-label={`样例 ${index + 1}`}
							className="h-8 min-w-0 flex-1 font-mono text-xs"
							value={sample.value}
							onChange={(event) =>
								setSamples((prev) =>
									prev.map((item) => (item.id === sample.id ? { ...item, value: event.target.value } : item)),
								)
							}
						/>
						<ActionIconButton
							label={`移除样例 ${index + 1}`}
							onClick={() => setSamples((prev) => prev.filter((item) => item.id !== sample.id))}
						>
							<X className="size-3.5" />
						</ActionIconButton>
					</div>
				))}
				<ActionButton onClick={() => setSamples((prev) => [...prev, { id: newId(), value: "" }])}>
					新增样例
				</ActionButton>
			</div>
			{preview.isError ? (
				<p role="alert" className="text-sm text-destructive">
					{toApiError(preview.error).message}
				</p>
			) : null}
			{rows ? (
				<div className="overflow-hidden rounded-lg border border-border">
					<div className="grid grid-cols-[2rem_minmax(0,1fr)_minmax(0,1.4fr)] items-center gap-2 border-b border-border bg-card px-2.5 py-1.5 text-xs font-medium tracking-[0.05em] text-muted-foreground">
						<span />
						<span>输入</span>
						<span>输出</span>
					</div>
					{rows.map((row, index) => {
						const outputs = Object.entries(row.outputs).filter(([, value]) => value !== "");
						return (
							<div
								key={row.input}
								className="grid grid-cols-[2rem_minmax(0,1fr)_minmax(0,1.4fr)] items-start gap-2 border-b border-border/60 px-2.5 py-1.5 text-sm last:border-0"
							>
								<span className="text-right text-xs text-muted-foreground tabular-nums">{index + 1}</span>
								<span className="wrap-break-word font-mono text-xs" title={row.input}>
									{row.input || "（空）"}
								</span>
								{row.error ? (
									<span className="text-xs text-destructive">{row.error}</span>
								) : outputs.length ? (
									<span className="flex flex-wrap gap-x-3 gap-y-1 font-mono text-xs">
										{outputs.map(([label, value]) => (
											<span key={label} className="wrap-break-word">
												<span className="text-muted-foreground">{label}：</span>
												{value}
											</span>
										))}
									</span>
								) : (
									<span className="text-xs text-muted-foreground">（空）</span>
								)}
							</div>
						);
					})}
				</div>
			) : (
				<p className="text-xs text-muted-foreground">点「运行预览」，用上面的样例看这个算子的实际输出。</p>
			)}
		</section>
	);
}

function defaultSamples(op: OperatorOp) {
	if (op === "normalize_date") return ["05/12/2026", "2026年1月2日", "不是日期"];
	if (op === "split_contact") return ["张三（19988232211）", "李四(138 0013 8000)"];
	return [" 张三 ", "  H-001  "];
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
