import { ChevronDown, ChevronUp, X } from "lucide-react";
import { Children, type ReactNode, useState } from "react";
import { ActionButton, ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { DetailRow } from "#/components/ui/detail-row";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import type { DataPipeline, FieldValue, OperatorDef, SourceField, ValueType } from "#/lib/api/data-system";
import { newId } from "#/lib/ids";
import { cn } from "#/lib/utils";
import { RowIndex } from "./detail-kit";

export const valueTypes: Record<ValueType, string> = {
	text: "文本",
	date: "日期时间",
	number: "数字",
	boolean: "布尔",
	array: "数组",
};

export type RuleRow<T> = { id: string; data: T };

/** 参数字面量里看不见的值要写明:空格默认值直接显示成空白会被当成没填。 */
export function paramDisplay(value: string | undefined) {
	switch (value) {
		case undefined:
		case "":
			return "空";
		case " ":
			return "空格";
		case "\t":
			return "制表符";
	}
	return value;
}

export function ruleRow<T>(data: T): RuleRow<T> {
	return { id: newId(), data };
}

export function fieldValueText(value: FieldValue | undefined) {
	if (value === undefined) return "未填写";
	if (value === null) return "已清空";
	if (value === "") return "空文本";
	if (typeof value === "boolean") return value ? "是" : "否";
	if (Array.isArray(value)) return value.length ? JSON.stringify(value) : "空数组";
	if (typeof value === "object") return JSON.stringify(value);
	return String(value);
}

export function requiredText(value: string, label: string) {
	const trimmed = value.trim();
	if (!trimmed) throw new Error(`请填写${label}`);
	return trimmed;
}

/**
 * 校验一组值互不重复;重复时点名**哪些值、在第几个字段**,
 * 免得用户对着几十行有效列自己找。
 */
export function uniqueText(values: string[], label: string) {
	const counts = new Map<string, number[]>();
	values.forEach((value, index) => {
		const slots = counts.get(value);
		if (slots) slots.push(index + 1);
		else counts.set(value, [index + 1]);
	});
	const clashes = [...counts].filter(([, slots]) => slots.length > 1);
	if (clashes.length === 0) return;
	const detail = clashes.map(([value, slots]) => `「${value}」在第 ${slots.join("、")} 个字段重复`).join("；");
	throw new Error(`${label}不能重复：${detail}`);
}

export function DataEditorDialog({
	title,
	description,
	pending,
	error,
	onCancel,
	onSubmit,
	children,
	aside,
	className,
	bodyClassName,
}: {
	title: string;
	description?: string;
	pending: boolean;
	error: string | null;
	onCancel: () => void;
	onSubmit: () => void;
	children: ReactNode;
	/** 叠在弹窗之上的次级弹窗(例如「从 Excel 识别」);走兄弟节点,不套在表单里。 */
	aside?: ReactNode;
	/** 弹窗宽度;列多的表单(如治理步骤)可以要更宽的弹窗 */
	className?: string;
	/** 内容区附加类(如更紧凑的纵向间距);默认 space-y-3 */
	bodyClassName?: string;
}) {
	const [validationError, setValidationError] = useState<string | null>(null);
	return (
		<>
			<Dialog open onOpenChange={(open) => !open && !pending && onCancel()}>
				<DialogContent className={cn(`${DIALOG_FIT} sm:max-w-3xl`, className)}>
					<DialogHeader className="shrink-0">
						<DialogTitle>{title}</DialogTitle>
						{description ? <DialogDescription>{description}</DialogDescription> : null}
					</DialogHeader>
					<form
						className="contents"
						onSubmit={(event) => {
							event.preventDefault();
							if (pending) return;
							setValidationError(null);
							try {
								onSubmit();
							} catch (caught) {
								setValidationError(caught instanceof Error ? caught.message : "请检查表单");
							}
						}}
					>
						<DialogBody className={cn("space-y-3 pr-1", bodyClassName)}>
							{children}
							{validationError || error ? (
								<p role="alert" className="text-sm text-destructive">
									{validationError || error}
								</p>
							) : null}
						</DialogBody>
						<DialogFooter>
							<Button type="button" variant="ghost" disabled={pending} onClick={onCancel}>
								取消
							</Button>
							<Button type="submit" disabled={pending}>
								{pending ? "保存中…" : "保存"}
							</Button>
						</DialogFooter>
					</form>
				</DialogContent>
			</Dialog>
			{aside}
		</>
	);
}

/**
 * 配置件的公共头一行:**名称 + 启用 + 共享** 挤在一行里。
 *
 * 这三件事总是一起填,拆成三行只把弹窗拉长、不增加信息量;
 * 同行后弹窗能少占一屏,下面的规则区(步骤 / 有效列)才是真正需要纵向空间的地方。
 */
export function ConfigBasics({
	name,
	onName,
	status,
	onStatus,
	shared,
	onShared,
}: {
	name: string;
	onName: (value: string) => void;
	status: 0 | 1;
	onStatus: (value: 0 | 1) => void;
	shared?: 0 | 1;
	onShared?: (value: 0 | 1) => void;
}) {
	return (
		<DetailRow
			label="名称"
			htmlFor="data-config-name"
			hint={onShared ? "共享后，已有权限的用户可复用此配置。" : undefined}
		>
			<div className="flex flex-wrap items-center gap-4">
				<Input
					id="data-config-name"
					className="min-w-0 flex-1"
					value={name}
					maxLength={128}
					onChange={(event) => onName(event.target.value)}
				/>
				<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
					<Switch aria-label="启用" checked={status === 1} onCheckedChange={(on) => onStatus(on ? 1 : 0)} />
					启用
				</span>
				{onShared ? (
					<span className="flex items-center gap-1.5 text-xs text-muted-foreground">
						<Switch aria-label="共享" checked={shared === 1} onCheckedChange={(on) => onShared(on ? 1 : 0)} />
						共享
					</span>
				) : null}
			</div>
		</DetailRow>
	);
}

export function RuleSelect<T extends string>({
	id,
	label,
	value,
	onChange,
	options,
	emptyLabel = "请选择",
	disabled,
}: {
	id?: string;
	label: string;
	value: T | "";
	onChange: (value: T | "") => void;
	options: ReadonlyArray<{ value: T; label: string }>;
	emptyLabel?: string;
	disabled?: boolean;
}) {
	const missing = value && !options.some((option) => option.value === value);
	const hasEmptyOption = options.some((option) => String(option.value) === "");
	return (
		<Select<T | "">
			value={value}
			onValueChange={(next) => {
				if (next === "") onChange("");
				else if (next !== null) {
					const known = options.find((option) => option.value === next);
					if (known) onChange(known.value);
				}
			}}
		>
			<SelectTrigger id={id} aria-label={label} className="w-full min-w-0" disabled={disabled}>
				<SelectValue>{options.find((option) => option.value === value)?.label ?? (value || emptyLabel)}</SelectValue>
			</SelectTrigger>
			<SelectContent alignItemWithTrigger={false} align="start">
				{hasEmptyOption ? null : <SelectItem value="">{emptyLabel}</SelectItem>}
				{missing && <SelectItem value={value}>{value}</SelectItem>}
				{options.map((option) => (
					<SelectItem key={option.value} value={option.value}>
						{option.label}
					</SelectItem>
				))}
			</SelectContent>
		</Select>
	);
}

export const valueTypeOptions = Object.entries(valueTypes).map(([value, label]) => ({
	value: value as ValueType,
	label,
}));

/**
 * 治理产出的业务键 → 显示名。
 *
 * 产出沿用它**输入**的名字(源字段的 Excel 表头);多输出槽算子按「输入名·槽标签」命名,
 * 如联系人拆分得到「…·姓名」「…·手机号」。显示名只给人看,程序里用的始终是业务键。
 */
export function outputLabels(
	pipeline: DataPipeline | undefined,
	sourceFields: SourceField[],
	operatorMap: Map<string, OperatorDef>,
) {
	const labels = new Map<string, string>();
	// 用户写的显示名优先:显式命名过的输出,不再按「输入名·槽标签」自动拼。
	const explicit = new Map<string, string>();
	for (const field of pipeline?.fields ?? []) {
		if (field.label) explicit.set(field.key, field.label);
	}
	for (const field of sourceFields) labels.set(field.key, field.label);
	for (const step of pipeline?.steps ?? []) {
		const operator = operatorMap.get(step.op);
		if (!operator) {
			for (const key of Object.values(step.out ?? {})) labels.set(key, labels.get(key) ?? key);
			continue;
		}
		const inputLabel = operator.inputs
			.map((slot) => labels.get(step.in?.[slot.key]) ?? step.in?.[slot.key])
			.filter(Boolean)
			.join("·");
		const single = operator.outputs.length === 1;
		for (const slot of operator.outputs) {
			const key = step.out?.[slot.key];
			if (!key) continue;
			labels.set(key, explicit.get(key) ?? (single ? inputLabel || key : `${inputLabel}·${slot.label}`));
		}
	}
	return labels;
}

/** 上移 / 下移一行 —— 返回新数组(不改动原数组)。 */
export function moveRule<T>(rows: RuleRow<T>[], index: number, direction: -1 | 1) {
	const destination = index + direction;
	const next = [...rows];
	[next[index], next[destination]] = [next[destination], next[index]];
	return next;
}

/**
 * 紧凑规则表 —— 与「有效列」同形:**一行一条规则**,列对齐。
 *
 * 卡片式(`RuleRows`)每条规则占 3~5 行;字段一多(20 个档案字段、8 个治理步骤)差别就是
 * 「一屏」与「三屏」。这里每条规则只占一行,列宽由调用方的 `template` 定。
 *
 * `template` 的**末列留给操作列**(移除 / 上移下移),由本组件渲染 —— 调用方只需给宽度。
 */
export function RuleGrid<T>({
	label,
	itemLabel,
	template,
	header,
	rows,
	create,
	onChange,
	render,
	rowActions,
	renderDetail,
	ordered = false,
	canRemove,
	boxed = true,
	showIndex = false,
	align = "center",
	extra,
	hint,
}: {
	label: string;
	itemLabel: string;
	/** `grid-cols-[...]`;末列是操作列 */
	template: string;
	header: ReactNode[];
	rows: RuleRow<T>[];
	create: () => T;
	onChange: (rows: RuleRow<T>[]) => void;
	/** 返回该行的单元格(不含序号列与操作列) */
	render: (value: T, set: (next: T) => void, id: string, index: number) => ReactNode[];
	/** 操作列里、上移下移/移除之前的行内小动作(如「展开」) */
	rowActions?: (value: T, set: (next: T) => void, id: string, index: number) => ReactNode;
	/** 行下方的详情区(如预览面板);返回 `null` 时不占位 */
	renderDetail?: (value: T, set: (next: T) => void, id: string, index: number) => ReactNode;
	ordered?: boolean;
	canRemove?: (value: T) => boolean;
	/** 套不套边框;嵌在别的框里时传 false,免得框套框 */
	boxed?: boolean;
	/** 左侧加一列序号;`template` 的首列留给它 */
	showIndex?: boolean;
	/** 行内有上下两行控件时用 start,让其他列与第一行对齐 */
	align?: "center" | "start";
	/** 标题行右侧的额外按钮(如「从 Excel 识别」) */
	extra?: ReactNode;
	/** 标题下方的一句说明 */
	hint?: string;
}) {
	return (
		<section className="space-y-2">
			<div className="flex items-center justify-between gap-2">
				<h3 className="text-sm font-medium">{label}</h3>
				<div className="flex items-center gap-3">
					{extra}
					<ActionButton onClick={() => onChange([...rows, ruleRow(create())])}>{`新增${itemLabel}`}</ActionButton>
				</div>
			</div>
			{hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
			<div className={cn("grid gap-y-1", boxed && "rounded-md border border-border p-2")}>
				<div
					className={`grid ${template} items-center gap-2 px-1 text-xs font-medium tracking-[0.05em] text-muted-foreground`}
				>
					{showIndex ? <span /> : null}
					{Children.map(header, (cell) => (
						<span key={String(cell)} className="min-w-0 truncate">
							{cell}
						</span>
					))}
				</div>
				{rows.map((row, index) => {
					const set = (data: T) => onChange(rows.map((item) => (item.id === row.id ? { ...item, data } : item)));
					const detail = renderDetail?.(row.data, set, row.id, index);
					return (
						<div key={row.id} className="border-t border-border/60 pt-1">
							<div className={`grid ${template} ${align === "start" ? "items-start" : "items-center"} gap-2 px-1`}>
								{showIndex ? <RowIndex index={index} /> : null}
								{render(row.data, set, row.id, index)}
								<span className="flex items-center justify-end gap-1">
									{rowActions?.(row.data, set, row.id, index)}
									{ordered ? (
										<>
											<ActionIconButton
												label={`上移${itemLabel} ${index + 1}`}
												disabled={index === 0}
												onClick={() => onChange(moveRule(rows, index, -1))}
											>
												<ChevronUp className="size-3.5" />
											</ActionIconButton>
											<ActionIconButton
												label={`下移${itemLabel} ${index + 1}`}
												disabled={index === rows.length - 1}
												onClick={() => onChange(moveRule(rows, index, 1))}
											>
												<ChevronDown className="size-3.5" />
											</ActionIconButton>
										</>
									) : null}
									{!canRemove || canRemove(row.data) ? (
										<ActionIconButton
											label={`移除${itemLabel} ${index + 1}`}
											tone="danger"
											onClick={() => onChange(rows.filter((item) => item.id !== row.id))}
										>
											<X className="size-3.5" />
										</ActionIconButton>
									) : null}
								</span>
							</div>
							{detail ? <div className="px-1 pt-1.5">{detail}</div> : null}
						</div>
					);
				})}
			</div>
		</section>
	);
}
