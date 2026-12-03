import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { DetailMeta } from "#/components/modules/shared/detail-dialog";
import { ActionButton } from "#/components/ui/action-button";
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
import { Textarea } from "#/components/ui/textarea";
import { useTRPC } from "#/lib/api/trpc-compat";
import type { ParaOptionShape, ParaOptionsShape } from "#/lib/api/types";
import {
	formatParaJson,
	PARA_TYPE,
	PARA_TYPE_META,
	PARA_TYPES,
	PARA_VALUE_MAX,
	type ParaType,
	validateParaValue,
} from "#/lib/para-spec";
import type { ParameterRow } from "./table";

export type ParameterFormPayload = {
	key: string;
	value: string;
	type?: ParaType;
	group?: string;
	remark?: string;
	/** 1 启用 / 0 停用(表里的 `status`,列表有这一列) */
	status?: number;
	/** 1 允许在界面修改 / 0 锁定(表里的 `editable`) */
	editable?: number;
	/** 枚举选项:不填 = 自由输入 */
	options?: ParaOptionsShape | null;
};

const OPTION_SOURCES = [
	{ value: "", label: "不限制(自由输入)" },
	{ value: "custom", label: "自定义下拉" },
	{ value: "dict", label: "引用字典" },
] as const;

function parseCustomOptions(text: string): ParaOptionShape[] {
	const items: ParaOptionShape[] = [];
	for (const line of text.split(/\r?\n/)) {
		const raw = line.trim();
		if (!raw) continue;
		const at = raw.indexOf("=");
		const label = (at >= 0 ? raw.slice(0, at) : raw).trim();
		const value = (at >= 0 ? raw.slice(at + 1) : raw).trim();
		if (label && value) items.push({ label, value });
	}
	return items;
}

/**
 * 参数表单 —— 同时服务「修改」(key 锁定,只改值)与「新增」(key / 类型 / 分组 / 说明都能填)。
 * 类型在保存前就校验(路由里再校验一次,双保险);
 * 类型码与 `sys_para.para_type` 一致(1 int / 2 bool / 3 string / 4 json),JSON 类用多行文本框。
 */
export function SettingsParametersForm({
	row,
	creating,
	open,
	pending,
	onOpenChange,
	onSubmit,
}: {
	row: ParameterRow | null;
	creating: boolean;
	open: boolean;
	pending: boolean;
	onOpenChange: (next: boolean) => void;
	onSubmit: (payload: ParameterFormPayload) => void;
}) {
	const [key, setKey] = useState("");
	const [value, setValue] = useState("");
	const [type, setType] = useState<ParaType>(PARA_TYPE.STRING);
	const [group, setGroup] = useState("");
	const [remark, setRemark] = useState("");
	const [status, setStatus] = useState(true);
	const [editable, setEditable] = useState(true);
	const [optionSource, setOptionSource] = useState<ParaOptionsShape["source"]>("");
	const [customOptions, setCustomOptions] = useState("");
	const [dictCode, setDictCode] = useState("");
	const valueDrafts = useRef<Partial<Record<ParaType, string>>>({});

	const trpc = useTRPC();
	const dictOptionsQuery = useQuery({
		...trpc.dict.options.queryOptions(),
		enabled: open && optionSource === "dict",
	});
	const dictByCodeQuery = useQuery({
		...trpc.dict.byCode.queryOptions({ code: dictCode }),
		enabled: open && optionSource === "dict" && dictCode !== "",
	});
	const customOptionItems = parseCustomOptions(customOptions);
	const effectiveType = creating ? type : (row?.type ?? PARA_TYPE.STRING);
	const optionItems: ParaOptionShape[] =
		effectiveType !== PARA_TYPE.ENUM
			? []
			: optionSource === "custom"
				? customOptionItems
				: optionSource === "dict"
					? (dictByCodeQuery.data?.items ?? [])
					: [];

	/**
	 * 类型下拉的 `{ value, label }` 列表 —— **同一份**同时喂给 `<Select items>` 和 `<SelectItem>`。
	 *
	 * ⚠️ `items` 不能省:Base UI **不会**从 `<SelectItem>` 子元素收集 label(Radix / shadcn 才会),
	 * 没有 `items` 时触发器兜底画**原始 value**(实测这里画的是 `"3"` 而不是"文本")。
	 */
	const typeItems = PARA_TYPES.map((code) => ({ value: String(code), label: PARA_TYPE_META[code].label }));

	useEffect(() => {
		if (!open) return;
		valueDrafts.current = {};
		if (creating) {
			setKey("");
			setValue("");
			setType(PARA_TYPE.STRING);
			setGroup("");
			setRemark("");
			setStatus(true);
			setEditable(true);
			setOptionSource("");
			setCustomOptions("");
			setDictCode("");
		} else if (row) {
			setKey(row.key);
			setValue(row.value);
			setType(row.type);
			setGroup(row.group);
			setRemark(row.remark);
			setStatus(row.status === 1);
			setEditable(row.editable);
			const options = row.options;
			setOptionSource(options?.source ?? "");
			setCustomOptions((options?.values ?? []).map((item) => `${item.label}=${item.value}`).join("\n"));
			setDictCode(options?.code ?? "");
		}
	}, [open, creating, row]);

	const effectiveRowId = row?.id ?? null;
	const optionsProblem =
		effectiveType !== PARA_TYPE.ENUM
			? null
			: optionSource === ""
				? "请选择枚举来源"
				: optionSource === "custom"
					? customOptionItems.length === 0
						? "至少配置一个自定义选项"
						: null
					: dictCode === ""
						? "请选择引用的字典"
						: optionItems.length === 0
							? "字典没有可用选项"
							: null;
	const problem = validateParaValue(effectiveType, value) ?? optionsProblem;
	const valueDescription = problem ? "cfg-value-error" : "cfg-value-hint";
	const formattedJson = effectiveType === PARA_TYPE.JSON && !problem ? formatParaJson(value) : null;
	const formatTooLong = formattedJson !== null && formattedJson.length > PARA_VALUE_MAX;

	function handleSubmit() {
		if (problem) return;
		const options: ParaOptionsShape | null =
			effectiveType !== PARA_TYPE.ENUM
				? null
				: optionSource === "custom"
					? { source: "custom", values: customOptionItems }
					: optionSource === "dict"
						? { source: "dict", code: dictCode }
						: null;
		onSubmit(
			creating
				? {
						key: key.trim(),
						value: value.trim(),
						type,
						group: group.trim() || undefined,
						remark: remark.trim() || undefined,
						status: status ? 1 : 0,
						editable: editable ? 1 : 0,
						options,
					}
				: {
						key: row?.key ?? key.trim(),
						value: value.trim(),
						group: group.trim(),
						remark: remark.trim(),
						status: status ? 1 : 0,
						editable: editable ? 1 : 0,
						options,
					},
		);
	}

	return (
		<Dialog open={open} onOpenChange={(next) => (pending ? undefined : onOpenChange(next))}>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-2xl`}>
				<DialogHeader>
					<DialogTitle>{creating ? "新增参数" : "修改参数"}</DialogTitle>
					<DialogDescription translate="no" className="min-w-0 font-mono text-xs">
						{creating ? "新建一个系统参数" : (row?.key ?? "")}
					</DialogDescription>
				</DialogHeader>

				<DialogBody>
					{!creating ? (
						// 只展示表里真有的东西:说明(remark)+ 类型码(para_type)。
						// 「默认值」是代码内置值、不是表里的列,已从这里去掉(见 data-base-schema.ts)。
						<p className="rounded-lg bg-secondary min-w-0 whitespace-pre-wrap break-words px-3 py-2 text-xs text-muted-foreground">
							{row?.remark}
							<span className="ml-1">(类型 {PARA_TYPE_META[effectiveType].label})</span>
						</p>
					) : null}

					{creating ? (
						<div className="flex min-w-0 flex-col gap-3">
							<DetailRow label="参数名" htmlFor="cfg-key">
								<Input
									id="cfg-key"
									value={key}
									translate="no"
									spellCheck={false}
									placeholder="如 app.title"
									className="font-mono text-xs"
									onChange={(event) => setKey(event.target.value)}
								/>
							</DetailRow>
							<DetailRow label="类型" htmlFor="cfg-type">
								<Select
									items={typeItems}
									value={String(type)}
									onValueChange={(next) => {
										const nextType = Number(next) as ParaType;
										valueDrafts.current[type] = value;
										setType(nextType);
										if (nextType !== PARA_TYPE.ENUM) {
											setOptionSource("");
											setCustomOptions("");
											setDictCode("");
										} else if (optionSource === "") {
											setOptionSource("custom");
										}
										setValue(
											valueDrafts.current[nextType] ??
												(validateParaValue(nextType, value) === null
													? value
													: nextType === PARA_TYPE.BOOL
														? "false"
														: nextType === PARA_TYPE.INT
															? "0"
															: nextType === PARA_TYPE.JSON
																? "{}"
																: ""),
										);
									}}
								>
									<SelectTrigger id="cfg-type" size="form" className="w-full">
										<SelectValue />
									</SelectTrigger>
									<SelectContent>
										{typeItems.map((item) => (
											<SelectItem key={item.value} value={item.value}>
												{item.label}
											</SelectItem>
										))}
									</SelectContent>
								</Select>
							</DetailRow>
						</div>
					) : null}

					{effectiveType === PARA_TYPE.ENUM ? (
						<DetailRow label="枚举选项" htmlFor="cfg-option-source">
							<Select
								items={OPTION_SOURCES}
								value={optionSource}
								onValueChange={(next) => setOptionSource((next ?? "") as ParaOptionsShape["source"])}
							>
								<SelectTrigger id="cfg-option-source" size="form" className="w-full">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{OPTION_SOURCES.map((item) => (
										<SelectItem key={item.value || "none"} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
					) : null}
					{effectiveType === PARA_TYPE.ENUM && optionSource === "custom" ? (
						<DetailRow label="自定义选项" hint="每行一个,格式:显示名=取值。">
							<Textarea
								value={customOptions}
								rows={4}
								translate="no"
								spellCheck={false}
								placeholder={"是=true\n否=false"}
								className="font-mono text-xs"
								onChange={(event) => setCustomOptions(event.target.value)}
							/>
						</DetailRow>
					) : null}
					{effectiveType === PARA_TYPE.ENUM && optionSource === "dict" ? (
						<DetailRow label="引用字典" htmlFor="cfg-option-dict">
							<Select
								items={(dictOptionsQuery.data ?? []).map((item) => ({
									value: item.code,
									label: `${item.name}(${item.code})`,
								}))}
								value={dictCode}
								onValueChange={(next) => setDictCode(next ?? "")}
							>
								<SelectTrigger id="cfg-option-dict" size="form" className="w-full">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{(dictOptionsQuery.data ?? []).map((item) => (
										<SelectItem key={item.code} value={item.code}>
											{item.name}({item.code})
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</DetailRow>
					) : null}

					<DetailRow label="参数值" htmlFor={effectiveType === PARA_TYPE.BOOL ? undefined : "cfg-value"}>
						{effectiveType === PARA_TYPE.ENUM && optionItems.length > 0 ? (
							<Select items={optionItems} value={value} onValueChange={(next) => setValue(next ?? "")}>
								<SelectTrigger id="cfg-value" size="form" className="w-full">
									<SelectValue />
								</SelectTrigger>
								<SelectContent>
									{optionItems.map((item) => (
										<SelectItem key={item.value} value={item.value}>
											{item.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						) : effectiveType === PARA_TYPE.ENUM ? (
							<Input
								id="cfg-value"
								value={value}
								disabled
								placeholder="请先配置枚举选项"
								className="font-mono text-xs"
							/>
						) : effectiveType === PARA_TYPE.BOOL ? (
							// 布尔参数:开关,不是打字 —— 要改的只有 true / false 两个可能
							<Switch
								label={value === "true" ? "参数值：开启" : "参数值：关闭"}
								checked={value === "true"}
								onCheckedChange={(checked) => setValue(checked ? "true" : "false")}
							/>
						) : effectiveType === PARA_TYPE.INT ? (
							// 整数参数:数字输入 —— 键盘上/下步进 + 浏览器只收数字
							<Input
								id="cfg-value"
								type="number"
								inputMode="numeric"
								min={0}
								step={1}
								aria-invalid={Boolean(problem)}
								aria-describedby={valueDescription}
								value={value}
								translate="no"
								spellCheck={false}
								className={`font-mono text-xs ${problem ? "border-destructive/60" : ""}`}
								onChange={(event) => setValue(event.target.value)}
							/>
						) : effectiveType === PARA_TYPE.JSON ? (
							<div className="min-w-0 space-y-2">
								<Textarea
									id="cfg-value"
									value={value}
									translate="no"
									spellCheck={false}
									rows={5}
									aria-invalid={Boolean(problem)}
									aria-describedby={valueDescription}
									placeholder={'{"a":1} 或 ["a","b"]'}
									className="max-h-64 min-w-0 overflow-auto break-all font-mono text-xs"
									onChange={(event) => setValue(event.target.value)}
								/>
								<div className="flex items-center justify-between gap-3">
									<ActionButton
										disabled={Boolean(problem) || pending || formatTooLong}
										onClick={() => formattedJson !== null && setValue(formattedJson)}
									>
										格式化 JSON
									</ActionButton>
									<span className="text-xs tabular-nums text-muted-foreground">
										{value.length} / {PARA_VALUE_MAX}
									</span>
								</div>
								{formatTooLong ? (
									<p className="text-xs text-muted-foreground">格式化后超过长度上限，保留原文即可保存。</p>
								) : null}
							</div>
						) : (
							<Input
								id="cfg-value"
								value={value}
								aria-invalid={Boolean(problem)}
								aria-describedby={valueDescription}
								translate="no"
								spellCheck={false}
								className={`font-mono text-xs ${problem ? "border-destructive/60" : ""}`}
								onChange={(event) => setValue(event.target.value)}
							/>
						)}
						{problem ? (
							<p id="cfg-value-error" role="alert" className="text-xs text-destructive">
								{problem}
							</p>
						) : (
							<p id="cfg-value-hint" className="text-xs leading-5 text-muted-foreground">
								{PARA_TYPE_META[effectiveType].hint}
							</p>
						)}
					</DetailRow>

					<DetailRow label="分组" htmlFor="cfg-group">
						<Input
							id="cfg-group"
							value={group}
							placeholder="如 业务配置(可空)"
							className="text-xs"
							onChange={(event) => setGroup(event.target.value)}
						/>
					</DetailRow>
					<DetailRow label="说明" htmlFor="cfg-remark">
						<Input
							id="cfg-remark"
							value={remark}
							placeholder="给人看的参数说明"
							className="text-xs"
							onChange={(event) => setRemark(event.target.value)}
						/>
					</DetailRow>

					{/* 状态 / 可编辑是这个表的真实列(列表里都有),所以表单里也要能改 */}
					<div className="flex flex-col gap-1">
						<DetailRow label="启用" hint="仅记录管理状态,不影响参数读取和生效。">
							<Switch aria-label="启用" checked={status} onCheckedChange={setStatus} />
						</DetailRow>
						<DetailRow label="允许修改" hint={editable ? undefined : "关闭后，该参数不能通过界面修改或删除。"}>
							<Switch aria-label="允许修改" checked={editable} onCheckedChange={setEditable} />
						</DetailRow>
					</div>
				</DialogBody>

				<DialogFooter>
					<DetailMeta
						meta={{ id: effectiveRowId, createdAt: row?.createdAt ?? null, updatedAt: row?.updatedAt ?? null }}
					/>
					<Button variant="ghost" disabled={pending} onClick={() => onOpenChange(false)}>
						取消
					</Button>
					<Button
						disabled={pending || Boolean(problem) || (creating && key.trim().length === 0)}
						onClick={handleSubmit}
					>
						{pending ? "保存中…" : creating ? "创建" : "保存"}
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
