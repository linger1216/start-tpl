import { Sigma, Trash2 } from "lucide-react";
import { useMemo, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Input } from "#/components/ui/input";
import { SearchSelect } from "#/components/ui/search-select";
import type { SheetColumnConfig } from "#/lib/api/bi";
import {
	collectLeafColumns,
	describeFormulaTokens,
	readFormulaTokens,
	type SheetFormulaToken,
	validateFormulaTokens,
} from "./model";

function formulaTokenKey(token: SheetFormulaToken, index: number): string {
	if (token.type === "ref") return `${index}-ref-${token.columnId}`;
	if (token.type === "op") return `${index}-op-${token.operator}`;
	return `${index}-num-${token.value}`;
}

const OPERATORS: Array<{ value: "+" | "-" | "*" | "/"; label: string }> = [
	{ value: "+", label: "+" },
	{ value: "-", label: "−" },
	{ value: "*", label: "×" },
	{ value: "/", label: "÷" },
];

function FormulaChip({
	tone,
	label,
	onRemove,
	missing,
}: {
	tone: "ref" | "op" | "num";
	label: string;
	onRemove: () => void;
	missing?: boolean;
}) {
	const toneClass =
		tone === "ref"
			? missing
				? "border-danger/30 bg-danger-soft text-danger-fg"
				: "border-hue-blue-line bg-hue-blue-soft text-hue-blue-fg"
			: tone === "op"
				? "border-border bg-background text-foreground"
				: "border-hue-amber-line bg-hue-amber-soft text-hue-amber-fg";
	return (
		<span
			className={`inline-flex items-center gap-1 rounded-md border px-1.5 py-0.5 font-mono text-[11px] ${toneClass}`}
		>
			{label}
			<button
				type="button"
				title="移除该片段"
				aria-label={`移除 ${label}`}
				onClick={onRemove}
				className="inline-flex size-4 items-center justify-center rounded-sm opacity-70 transition-opacity hover:opacity-100 focus-visible:outline-2 focus-visible:outline-primary"
			>
				<Trash2 className="size-2.5" aria-hidden="true" />
			</button>
		</span>
	);
}

export function FormulaConfig({
	column,
	columns,
	onChange,
}: {
	column: SheetColumnConfig;
	columns: SheetColumnConfig[];
	onChange: (recipe: (draft: SheetColumnConfig) => void) => void;
}) {
	const leaves = useMemo(() => collectLeafColumns(columns), [columns]);
	const labelById = useMemo(() => new Map(leaves.map((leaf) => [leaf.id, leaf.label.trim() || "未命名列"])), [leaves]);
	const referenceColumns = useMemo(() => leaves.filter((leaf) => leaf.id !== column.id), [leaves, column.id]);
	const allowedIds = useMemo(() => referenceColumns.map((leaf) => leaf.id), [referenceColumns]);
	const expression = column.mode === "formula" ? readFormulaTokens(column.data) : [];
	const validation = validateFormulaTokens(expression, allowedIds);
	const [numberDraft, setNumberDraft] = useState("");

	const updateExpression = (next: SheetFormulaToken[]) =>
		onChange((draft) => {
			if (draft.mode === "formula") draft.data = next;
		});

	const filteredExpression = expression as SheetFormulaToken[];

	return (
		<div className="space-y-2.5">
			<div className="flex items-center justify-between">
				<span className="text-xs text-muted-foreground">公式</span>
				{expression.length > 0 ? <ActionButton onClick={() => updateExpression([])}>清空</ActionButton> : null}
			</div>

			<div className="flex min-h-16 flex-wrap items-center gap-1 rounded-md border border-border bg-secondary/40 p-2">
				{filteredExpression.length === 0 ? (
					<span className="text-xs text-muted-foreground">空公式，从下方添加列引用、运算符与数字。</span>
				) : (
					filteredExpression.map((token, index) => {
						if (token.type === "ref") {
							return (
								<FormulaChip
									key={formulaTokenKey(token, index)}
									tone="ref"
									label={`[${labelById.get(token.columnId) ?? token.columnId}]`}
									missing={!labelById.has(token.columnId)}
									onRemove={() => updateExpression(filteredExpression.filter((_, i) => i !== index))}
								/>
							);
						}
						if (token.type === "op") {
							return (
								<FormulaChip
									key={formulaTokenKey(token, index)}
									tone="op"
									label={OPERATORS.find((operator) => operator.value === token.operator)?.label ?? token.operator}
									onRemove={() => updateExpression(filteredExpression.filter((_, i) => i !== index))}
								/>
							);
						}
						return (
							<FormulaChip
								key={formulaTokenKey(token, index)}
								tone="num"
								label={String(token.value)}
								onRemove={() => updateExpression(filteredExpression.filter((_, i) => i !== index))}
							/>
						);
					})
				)}
			</div>

			<p className="text-xs text-muted-foreground">
				预览:{" "}
				<span className="font-mono text-foreground">
					{describeFormulaTokens(filteredExpression, (id) => labelById.get(id) ?? id) || "—"}
				</span>
			</p>

			{filteredExpression.length > 0 && !validation.ok ? (
				<p role="alert" className="text-xs text-danger-fg">
					{validation.error}
				</p>
			) : null}

			<div className="space-y-1.5">
				<SearchSelect
					label="添加列引用"
					value={undefined}
					onValueChange={(columnId) => {
						if (columnId) updateExpression([...filteredExpression, { type: "ref", columnId }]);
					}}
					options={referenceColumns.map((leaf) => ({
						value: leaf.id,
						label: leaf.label.trim() || "未命名列",
					}))}
					placeholder="+ 添加列引用"
					emptyText="没有可引用的列"
				/>
				<div className="grid grid-cols-4 gap-1">
					{OPERATORS.map((operator) => (
						<button
							key={operator.value}
							type="button"
							title={`添加运算符 ${operator.value}`}
							aria-label={`添加运算符 ${operator.value}`}
							onClick={() => updateExpression([...filteredExpression, { type: "op", operator: operator.value }])}
							className="h-7 rounded-md border border-border bg-background text-sm text-foreground transition-colors hover:border-primary/45 hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
						>
							{operator.label}
						</button>
					))}
				</div>
				<div className="flex items-center gap-1.5">
					<Input
						type="number"
						step="any"
						value={numberDraft}
						placeholder="数字，如 100 或 0.5"
						aria-label="公式数字"
						onClick={(event) => event.stopPropagation()}
						onChange={(event) => setNumberDraft(event.target.value)}
						className="h-8 min-w-0 flex-1 text-xs tabular-nums"
					/>
					<ActionButton
						disabled={!numberDraft.trim() || !Number.isFinite(Number(numberDraft))}
						onClick={() => {
							const value = Number(numberDraft);
							if (!Number.isFinite(value)) return;
							updateExpression([...filteredExpression, { type: "num", value }]);
							setNumberDraft("");
						}}
					>
						添加
					</ActionButton>
				</div>
			</div>

			<p className="flex items-start gap-1 text-xs text-muted-foreground">
				<Sigma className="mt-0.5 size-3 shrink-0" aria-hidden="true" />
				公式按列 id 引用其他叶子列;支持 + − × ÷ 并遵循先乘除后加减，除零显示「-」。
			</p>
		</div>
	);
}
