import { useEffect, useMemo, useRef, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Input } from "#/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { useStableKeys } from "#/hooks/use-stable-keys";
import {
	type ConditionGroup,
	type ConditionLeaf,
	type ConditionNode,
	type ConditionOperator,
	type FilterLogic,
	isConditionGroup,
} from "#/lib/api/bi";
import { cn } from "#/lib/utils";

export const CONDITION_OPERATOR_OPTIONS: ConditionOperator[] = [
	"=",
	"!=",
	">=",
	"<=",
	"IN",
	"NOT IN",
	"IS NULL",
	"IS NOT NULL",
	"LIKE",
	"BETWEEN",
];

const LOGIC_OPTIONS: FilterLogic[] = ["AND", "OR"];

export function cloneConditionNode(node: ConditionNode): ConditionNode {
	if (isConditionGroup(node)) {
		return {
			logic: node.logic === "OR" ? "OR" : "AND",
			items: (node.items ?? []).map(cloneConditionNode),
		};
	}
	const value = Array.isArray(node.value) ? [...node.value] : node.value;
	return { field: node.field, operator: node.operator, ...(value !== undefined ? { value } : {}) };
}

/** 把任意条件节点规整成可编辑的根条件组(空条件 / 单个叶子都能编辑)。 */
export function normalizeConditionRoot(node?: ConditionNode | null): ConditionGroup {
	if (!node) return { logic: "AND", items: [] };
	if (isConditionGroup(node)) {
		return {
			logic: node.logic === "OR" ? "OR" : "AND",
			items: (node.items ?? []).map(cloneConditionNode),
		};
	}
	return { logic: "AND", items: [cloneConditionNode(node)] };
}

/** 按操作符把旧值转成对应形态:单值 / 数组 / 两值 / 无值。 */
export function normalizeConditionValue(operator: ConditionOperator, value: unknown): unknown {
	if (operator === "IS NULL" || operator === "IS NOT NULL") return undefined;
	if (operator === "IN" || operator === "NOT IN") {
		if (Array.isArray(value)) return value.map((item) => String(item));
		if (value === undefined || value === null || value === "") return [];
		return [String(value)];
	}
	if (operator === "BETWEEN") {
		if (Array.isArray(value)) return [String(value[0] ?? ""), String(value[1] ?? "")];
		if (value === undefined || value === null) return ["", ""];
		return [String(value), ""];
	}
	if (Array.isArray(value)) return value[0] === undefined ? "" : String(value[0]);
	if (value === undefined || value === null) return "";
	return typeof value === "string" ? value : String(value);
}

function isConditionOperator(value: string): value is ConditionOperator {
	return CONDITION_OPERATOR_OPTIONS.includes(value as ConditionOperator);
}

function emptyConditionLeaf(): ConditionLeaf {
	return { field: "", operator: "=", value: "" };
}

function emptyConditionGroup(): ConditionGroup {
	return { logic: "OR", items: [] };
}

function parseMultiValueText(raw: string): string[] {
	return raw
		.split(",")
		.map((item) => item.trim())
		.filter(Boolean);
}

function MultiValueInput({ value, onChange }: { value: unknown; onChange: (next: string[]) => void }) {
	const external = useMemo(() => (Array.isArray(value) ? value.map((item) => String(item)) : []), [value]);
	const externalKey = external.join("\u0000");
	const [text, setText] = useState(() => external.join(", "));
	const emittedRef = useRef<string | null>(null);

	useEffect(() => {
		if (emittedRef.current === externalKey) return;
		emittedRef.current = null;
		setText(external.join(", "));
	}, [external, externalKey]);

	return (
		<Input
			aria-label="筛选值（多个值用逗号分隔）"
			value={text}
			placeholder="多个值用逗号分隔，如 华东, 华南"
			className="h-8 min-w-0 text-xs"
			onChange={(event) => {
				const raw = event.target.value;
				setText(raw);
				const next = parseMultiValueText(raw);
				emittedRef.current = next.join("\u0000");
				onChange(next);
			}}
			onBlur={() => setText(parseMultiValueText(text).join(", "))}
		/>
	);
}

function ConditionValueInput({
	operator,
	value,
	onChange,
}: {
	operator: ConditionOperator;
	value: unknown;
	onChange: (next: unknown) => void;
}) {
	if (operator === "IS NULL" || operator === "IS NOT NULL") {
		return <span className="flex h-8 items-center text-xs text-muted-foreground">无需填写值</span>;
	}
	if (operator === "IN" || operator === "NOT IN") {
		return <MultiValueInput value={value} onChange={onChange} />;
	}
	if (operator === "BETWEEN") {
		const pair = Array.isArray(value) ? value : [];
		const start = pair[0] === undefined || pair[0] === null ? "" : String(pair[0]);
		const end = pair[1] === undefined || pair[1] === null ? "" : String(pair[1]);
		return (
			<div className="flex min-w-0 items-center gap-1.5">
				<Input
					aria-label="起始值"
					value={start}
					placeholder="起始值"
					className="h-8 min-w-0 flex-1 text-xs"
					onChange={(event) => onChange([event.target.value, end])}
				/>
				<span aria-hidden="true" className="shrink-0 text-xs text-muted-foreground">
					至
				</span>
				<Input
					aria-label="结束值"
					value={end}
					placeholder="结束值"
					className="h-8 min-w-0 flex-1 text-xs"
					onChange={(event) => onChange([start, event.target.value])}
				/>
			</div>
		);
	}
	const text = Array.isArray(value) ? value.join(", ") : value === undefined || value === null ? "" : String(value);
	return (
		<Input
			aria-label="筛选值"
			value={text}
			placeholder={operator === "LIKE" ? "包含的文本…" : "值…"}
			className="h-8 min-w-0 text-xs"
			onChange={(event) => onChange(event.target.value)}
		/>
	);
}

function ConditionLeafEditor({
	node,
	onChange,
	fieldListId,
	fieldPlaceholder,
	onRemove,
}: {
	node: ConditionLeaf;
	onChange: (node: ConditionNode) => void;
	fieldListId?: string;
	fieldPlaceholder: string;
	onRemove?: () => void;
}) {
	function changeOperator(next: string) {
		if (!isConditionOperator(next)) return;
		onChange({
			...node,
			operator: next,
			value: normalizeConditionValue(next, node.value),
		});
	}

	return (
		<div className="grid gap-1.5 rounded-md border border-border bg-card p-2 sm:grid-cols-[minmax(0,1.15fr)_8.5rem_minmax(0,1.25fr)_auto] sm:items-center">
			<Input
				aria-label="筛选字段"
				value={node.field}
				list={fieldListId}
				placeholder={fieldPlaceholder}
				className="h-8 min-w-0 font-mono text-xs"
				onChange={(event) => onChange({ ...node, field: event.target.value })}
			/>
			<Select value={node.operator} onValueChange={(next) => changeOperator(String(next ?? ""))}>
				<SelectTrigger aria-label="筛选操作符" className="h-8 w-full min-w-0 text-xs">
					<SelectValue>{node.operator}</SelectValue>
				</SelectTrigger>
				<SelectContent alignItemWithTrigger={false} align="start">
					{CONDITION_OPERATOR_OPTIONS.map((operator) => (
						<SelectItem key={operator} value={operator}>
							{operator}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
			<ConditionValueInput
				operator={node.operator}
				value={node.value}
				onChange={(next) => onChange({ ...node, value: next })}
			/>
			{onRemove ? (
				<ActionButton tone="danger" onClick={onRemove}>
					删除
				</ActionButton>
			) : null}
		</div>
	);
}

function ConditionGroupEditor({
	node,
	onChange,
	fieldListId,
	fieldPlaceholder,
	depth,
	onRemove,
}: {
	node: ConditionGroup;
	onChange: (node: ConditionNode) => void;
	fieldListId?: string;
	fieldPlaceholder: string;
	depth: number;
	onRemove?: () => void;
}) {
	const items = node.items ?? [];
	const itemKeys = useStableKeys(items.length, `bi-condition-item-${depth}`);

	function replaceItems(nextItems: ConditionNode[]) {
		onChange({ ...node, items: nextItems });
	}

	return (
		<div className={cn("rounded-md border border-border p-2.5", depth > 0 ? "bg-card" : "bg-muted/25")}>
			<div className="flex flex-wrap items-center gap-2">
				<Select value={node.logic} onValueChange={(next) => onChange({ ...node, logic: next === "OR" ? "OR" : "AND" })}>
					<SelectTrigger aria-label="条件组逻辑" className="h-7 w-24 text-xs">
						<SelectValue>{node.logic}</SelectValue>
					</SelectTrigger>
					<SelectContent alignItemWithTrigger={false} align="start">
						{LOGIC_OPTIONS.map((logic) => (
							<SelectItem key={logic} value={logic}>
								{logic === "AND" ? "AND（全部满足）" : "OR（任一满足）"}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
				<span className="text-xs text-muted-foreground tabular-nums">{items.length} 项</span>
				<div className="ml-auto flex flex-wrap items-center gap-2">
					<ActionButton onClick={() => replaceItems([...items, emptyConditionLeaf()])}>添加条件</ActionButton>
					<ActionButton onClick={() => replaceItems([...items, emptyConditionGroup()])}>添加子组</ActionButton>
					{onRemove ? (
						<ActionButton tone="danger" onClick={onRemove}>
							删除组
						</ActionButton>
					) : null}
				</div>
			</div>

			{items.length === 0 ? (
				<p className="mt-2 rounded-md border border-dashed border-border px-3 py-2 text-xs text-muted-foreground">
					还没有条件。空条件组不参与筛选；点「添加条件」开始配置，或保存为空。
				</p>
			) : (
				<div className="mt-2 space-y-1.5">
					{items.map((item, index) => (
						<div key={itemKeys[index]} className="flex items-start gap-1.5">
							<span className="mt-2 w-4 shrink-0 text-right text-[11px] tabular-nums text-muted-foreground">
								{index + 1}
							</span>
							<div className="min-w-0 flex-1">
								<ConditionEditor
									node={item}
									onChange={(next) =>
										replaceItems(items.map((entry, entryIndex) => (entryIndex === index ? next : entry)))
									}
									fieldListId={fieldListId}
									fieldPlaceholder={fieldPlaceholder}
									depth={depth + 1}
									onRemove={() => replaceItems(items.filter((_, entryIndex) => entryIndex !== index))}
								/>
							</div>
						</div>
					))}
				</div>
			)}
		</div>
	);
}

/**
 * 条件树编辑器 —— 支持 AND/OR 组嵌套、添加/删除条件与子组;叶子按操作符切换值输入形态
 * (单值 / 逗号分隔多值 / BETWEEN 两值 / 无值)。指标编辑器可直接复用。
 */
export function ConditionEditor({
	node,
	onChange,
	fieldListId,
	fieldPlaceholder = "字段，如 main.amount 或 u.region",
	depth = 0,
	onRemove,
}: {
	node: ConditionNode;
	onChange: (node: ConditionNode) => void;
	/** 字段输入框绑定的 datalist id(可选) */
	fieldListId?: string;
	fieldPlaceholder?: string;
	depth?: number;
	/** 子节点删除回调(根节点不传) */
	onRemove?: () => void;
}) {
	if (isConditionGroup(node)) {
		return (
			<ConditionGroupEditor
				node={node}
				onChange={onChange}
				fieldListId={fieldListId}
				fieldPlaceholder={fieldPlaceholder}
				depth={depth}
				onRemove={onRemove}
			/>
		);
	}
	return (
		<ConditionLeafEditor
			node={node}
			onChange={onChange}
			fieldListId={fieldListId}
			fieldPlaceholder={fieldPlaceholder}
			onRemove={onRemove}
		/>
	);
}

/** 提交前校验条件树,返回中文错误信息(供筛选条件 / 指标编辑器复用)。 */
export function validateConditionTree(node: ConditionNode): string | null {
	if (isConditionGroup(node)) {
		for (const item of node.items ?? []) {
			const message = validateConditionTree(item);
			if (message) return message;
		}
		return null;
	}
	const field = node.field.trim();
	if (!field) return "有筛选条件未填写字段";
	const operator = node.operator;
	if (operator === "IS NULL" || operator === "IS NOT NULL") return null;
	if (operator === "IN" || operator === "NOT IN") {
		if (!Array.isArray(node.value) || node.value.filter((item) => String(item).trim()).length === 0) {
			return `字段「${field}」的 ${operator} 条件至少需要一个值`;
		}
		return null;
	}
	if (operator === "BETWEEN") {
		const start = Array.isArray(node.value) ? String(node.value[0] ?? "").trim() : "";
		const end = Array.isArray(node.value) ? String(node.value[1] ?? "").trim() : "";
		if (!start || !end) return `字段「${field}」的 BETWEEN 条件需要起始值与结束值`;
		return null;
	}
	if (node.value === undefined || node.value === null || String(node.value).trim() === "") {
		return `字段「${field}」的 ${operator} 条件缺少值`;
	}
	return null;
}

/** 去掉空条件组 / 空值,生成提交给后端的干净条件树;空树返回 undefined。 */
export function compactConditionNode(node: ConditionNode): ConditionNode | undefined {
	if (isConditionGroup(node)) {
		const items = (node.items ?? [])
			.map(compactConditionNode)
			.filter((item): item is ConditionNode => item !== undefined);
		if (items.length === 0) return undefined;
		return { logic: node.logic === "OR" ? "OR" : "AND", items };
	}
	const field = node.field.trim();
	const operator = node.operator;
	if (operator === "IS NULL" || operator === "IS NOT NULL") return { field, operator };
	if (operator === "IN" || operator === "NOT IN") {
		const values = (Array.isArray(node.value) ? node.value : []).map((item) => String(item).trim()).filter(Boolean);
		return { field, operator, value: values };
	}
	if (operator === "BETWEEN") {
		const pair = Array.isArray(node.value) ? node.value : [];
		return {
			field,
			operator,
			value: [String(pair[0] ?? "").trim(), String(pair[1] ?? "").trim()],
		};
	}
	const raw = node.value;
	const value = typeof raw === "string" ? raw.trim() : (raw ?? "");
	return { field, operator, value };
}
