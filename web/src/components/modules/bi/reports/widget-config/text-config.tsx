import {
	AlignLeft,
	ArrowLeft,
	ArrowLeftRight,
	ArrowRight,
	ChevronDown,
	ChevronUp,
	Clock,
	Copy,
	Layers,
	Minus,
	Plus,
	Sigma,
	Trash2,
	Type,
} from "lucide-react";
import { useState } from "react";

import { ActionIconButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { Input } from "#/components/ui/input";
import { InputNumber } from "#/components/ui/input-number";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Textarea } from "#/components/ui/textarea";
import type { MetricRow } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import { CustomTimeRangeSwitch } from "../../sheets/custom-time-range";
import { SHEET_FONT_OPTIONS } from "../../sheets/model";
import { TextAppearanceBar } from "../../sheets/text-appearance-bar";
import {
	COLUMN_OPTIONS,
	type ColumnKey,
	FILTER_OPS,
	type FilterOp,
	type PickYItem,
	type ReportComponent,
	TEXT_ALIGN_OPTIONS,
	type TemplateExpr,
	type TemplateFilter,
	type TextAppearance,
	type TextData,
	type TextSegment,
} from "../model";
import { summarizeTemplateExpr } from "../text-template";
import { MetricSelectField, PropsSection } from "./shared";

const FONT_SIZES = [12, 14, 16, 18, 20, 24, 32];
const DEFAULT_FONT_VALUE = "__default__";

function Field({ label, children }: { label: string; children: React.ReactNode }) {
	return (
		<div className="block space-y-1">
			<span className="block text-[11px] text-muted-foreground">{label}</span>
			{children}
		</div>
	);
}

function hasAppearance(segment: TextSegment): segment is Exclude<TextSegment, { mode: "br" } | { mode: "divider" }> {
	return segment.mode !== "br" && segment.mode !== "divider";
}

function ExprForm({
	expr,
	metrics,
	onChange,
}: {
	expr: TemplateExpr;
	metrics: MetricRow[];
	onChange: (recipe: (draft: TemplateExpr) => void) => void;
}) {
	const pickY = expr.pickY && expr.pickY.length > 0 ? expr.pickY : [{ key: "current" as ColumnKey }];
	const filters = expr.filter ?? [];
	const setPickYItem = (index: number, recipe: (draft: PickYItem) => void) =>
		onChange((draft) => {
			recipe(draft.pickY[index]);
		});
	const addPickY = () =>
		onChange((draft) => {
			draft.pickY.push({ key: "group" });
		});
	const removePickY = (index: number) =>
		onChange((draft) => {
			draft.pickY.splice(index, 1);
		});
	const setFilter = (index: number, recipe: (draft: TemplateFilter) => void) =>
		onChange((draft) => {
			if (draft.filter) recipe(draft.filter[index]);
		});
	const addFilter = () =>
		onChange((draft) => {
			if (!draft.filter) draft.filter = [];
			draft.filter.push({ key: "group", op: "=", value: "" });
		});
	const removeFilter = (index: number) =>
		onChange((draft) => {
			draft.filter?.splice(index, 1);
		});

	return (
		<div className="space-y-2.5">
			<div className="grid grid-cols-2 gap-2">
				<div className="min-w-0">
					<MetricSelectField
						label="指标"
						metrics={metrics}
						value={expr.metricId}
						placeholder="选择指标"
						onChange={(metricId) =>
							onChange((draft) => {
								draft.metricId = metricId;
							})
						}
					/>
				</div>
				<Field label="取行">
					<Select
						value={expr.pickX ?? "rows"}
						onValueChange={(next) =>
							onChange((draft) => {
								draft.pickX = String(next) === "total" ? "total" : "rows";
							})
						}
					>
						<SelectTrigger aria-label="取行方式" className="h-7 w-full text-xs">
							<SelectValue>{expr.pickX === "total" ? "合计行" : "明细行"}</SelectValue>
						</SelectTrigger>
						<SelectContent alignItemWithTrigger={false} align="start">
							<SelectItem value="rows">明细行</SelectItem>
							<SelectItem value="total">合计行</SelectItem>
						</SelectContent>
					</Select>
				</Field>
			</div>

			{!expr.metricId ? (
				<p className="rounded-md border border-dashed border-warn/40 bg-warn-soft px-2 py-1.5 text-[11px] leading-relaxed text-warn-fg">
					尚未选择指标，变量段将在预览中显示 “-”。
				</p>
			) : null}

			<CustomTimeRangeSwitch
				value={expr.fixedTimeRange}
				onChange={(range) =>
					onChange((draft) => {
						draft.fixedTimeRange = range;
					})
				}
			/>

			<div className="space-y-1.5">
				<div className="flex items-center justify-between">
					<span className="text-[11px] text-muted-foreground">取列</span>
					<Button type="button" size="xs" variant="ghost" onClick={addPickY}>
						<Plus className="size-3" aria-hidden="true" />
						添加列
					</Button>
				</div>
				{pickY.map((item, index) => (
					// biome-ignore lint/suspicious/noArrayIndexKey: 取列项无稳定 id, 顺序即配置顺序
					<div key={index} className="space-y-1.5 rounded-md border border-border bg-background p-2">
						<div className="flex items-center gap-1.5">
							<Select
								value={item.key}
								onValueChange={(next) =>
									setPickYItem(index, (draft) => {
										draft.key = String(next) as ColumnKey;
									})
								}
							>
								<SelectTrigger aria-label="取列字段" className="h-7 min-w-0 flex-1 text-xs">
									<SelectValue>
										{COLUMN_OPTIONS.find((option) => option.value === item.key)?.label ?? item.key}
									</SelectValue>
								</SelectTrigger>
								<SelectContent alignItemWithTrigger={false} align="start">
									{COLUMN_OPTIONS.map((option) => (
										<SelectItem key={option.value} value={option.value}>
											{option.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
							<ActionIconButton
								label="删除列"
								tone="danger"
								disabled={pickY.length <= 1}
								onClick={() => removePickY(index)}
							>
								<Trash2 className="size-3" aria-hidden="true" />
							</ActionIconButton>
						</div>
						<div className="grid grid-cols-2 gap-1.5">
							<Input
								value={item.prefix ?? ""}
								placeholder="前缀"
								aria-label="列前缀"
								onChange={(event) =>
									setPickYItem(index, (draft) => {
										draft.prefix = event.target.value || undefined;
									})
								}
								className="h-7 text-xs"
							/>
							<Input
								value={item.suffix ?? ""}
								placeholder="后缀"
								aria-label="列后缀"
								onChange={(event) =>
									setPickYItem(index, (draft) => {
										draft.suffix = event.target.value || undefined;
									})
								}
								className="h-7 text-xs"
							/>
						</div>
					</div>
				))}
			</div>

			{expr.pickX !== "total" ? (
				<>
					<div className="grid grid-cols-3 gap-1.5">
						<Field label="排序依据">
							<Select
								value={expr.sort?.by ?? "none"}
								onValueChange={(next) =>
									onChange((draft) => {
										const value = String(next ?? "none");
										if (value === "none") {
											draft.sort = undefined;
											return;
										}
										draft.sort = { by: value as ColumnKey, dir: draft.sort?.dir ?? "desc" };
									})
								}
							>
								<SelectTrigger aria-label="排序依据" className="h-7 w-full text-xs">
									<SelectValue>
										{expr.sort
											? (COLUMN_OPTIONS.find((option) => option.value === expr.sort?.by)?.label ?? "分组")
											: "不排序"}
									</SelectValue>
								</SelectTrigger>
								<SelectContent alignItemWithTrigger={false} align="start">
									<SelectItem value="none">不排序</SelectItem>
									{COLUMN_OPTIONS.map((option) => (
										<SelectItem key={option.value} value={option.value}>
											{option.label}
										</SelectItem>
									))}
								</SelectContent>
							</Select>
						</Field>
						<Field label="方向">
							<Select
								value={expr.sort?.dir ?? "desc"}
								onValueChange={(next) =>
									onChange((draft) => {
										draft.sort = {
											by: draft.sort?.by ?? "current",
											dir: String(next) === "asc" ? "asc" : "desc",
										};
									})
								}
							>
								<SelectTrigger aria-label="排序方向" className="h-7 w-full text-xs">
									<SelectValue>{expr.sort?.dir === "asc" ? "升序" : "降序"}</SelectValue>
								</SelectTrigger>
								<SelectContent alignItemWithTrigger={false} align="start">
									<SelectItem value="desc">降序</SelectItem>
									<SelectItem value="asc">升序</SelectItem>
								</SelectContent>
							</Select>
						</Field>
						<Field label="取前 N">
							<Input
								type="number"
								min={1}
								value={expr.topN ?? 1}
								aria-label="取前 N 行"
								onChange={(event) => {
									const next = Number(event.target.value) || undefined;
									onChange((draft) => {
										draft.topN = next;
										const rowCount = next ?? 1;
										if (rowCount > 1 && !draft.separator) draft.separator = "、";
										if (rowCount <= 1 && draft.separator === "、") draft.separator = undefined;
									});
								}}
								className="h-7 text-xs"
							/>
						</Field>
					</div>

					<div className="space-y-1.5">
						<div className="flex items-center justify-between">
							<span className="text-[11px] text-muted-foreground">过滤</span>
							<Button type="button" size="xs" variant="ghost" onClick={addFilter}>
								<Plus className="size-3" aria-hidden="true" />
								添加条件
							</Button>
						</div>
						{filters.length === 0 ? (
							<p className="rounded-md border border-dashed border-border px-2 py-1.5 text-[11px] text-muted-foreground">
								未设置过滤条件时取全部明细行
							</p>
						) : (
							filters.map((item, index) => (
								<div
									// biome-ignore lint/suspicious/noArrayIndexKey: 过滤条件无稳定 id, 顺序即配置顺序
									key={index}
									className="space-y-1.5 rounded-md border border-border bg-background p-2"
								>
									<div className="flex items-center gap-1.5">
										<Select
											value={item.key}
											onValueChange={(next) =>
												setFilter(index, (draft) => {
													draft.key = String(next) as ColumnKey;
												})
											}
										>
											<SelectTrigger aria-label="过滤字段" className="h-7 min-w-0 flex-1 text-xs">
												<SelectValue>
													{COLUMN_OPTIONS.find((option) => option.value === item.key)?.label ?? item.key}
												</SelectValue>
											</SelectTrigger>
											<SelectContent alignItemWithTrigger={false} align="start">
												{COLUMN_OPTIONS.map((option) => (
													<SelectItem key={option.value} value={option.value}>
														{option.label}
													</SelectItem>
												))}
											</SelectContent>
										</Select>
										<Select
											value={item.op ?? "="}
											onValueChange={(next) =>
												setFilter(index, (draft) => {
													draft.op = String(next) as FilterOp;
												})
											}
										>
											<SelectTrigger aria-label="过滤操作符" className="h-7 w-16 text-xs">
												<SelectValue>{item.op ?? "="}</SelectValue>
											</SelectTrigger>
											<SelectContent alignItemWithTrigger={false} align="start">
												{FILTER_OPS.map((op) => (
													<SelectItem key={op} value={op}>
														{op}
													</SelectItem>
												))}
											</SelectContent>
										</Select>
										<ActionIconButton label="删除条件" tone="danger" onClick={() => removeFilter(index)}>
											<Trash2 className="size-3" aria-hidden="true" />
										</ActionIconButton>
									</div>
									<Input
										value={String(item.value ?? "")}
										placeholder="过滤值"
										aria-label="过滤值"
										onChange={(event) =>
											setFilter(index, (draft) => {
												draft.value = event.target.value;
											})
										}
										className="h-7 text-xs"
									/>
								</div>
							))
						)}
					</div>
				</>
			) : null}

			<div className="grid grid-cols-3 gap-1.5">
				<Field label="拼接符">
					<Input
						value={expr.separator ?? ""}
						placeholder="、"
						onChange={(event) =>
							onChange((draft) => {
								draft.separator = event.target.value || undefined;
							})
						}
						className="h-7 text-xs"
					/>
				</Field>
				<Field label="前缀">
					<Input
						value={expr.prefix ?? ""}
						disabled={Boolean(expr.autoSign)}
						placeholder={expr.autoSign ? "自动升降" : ""}
						onChange={(event) =>
							onChange((draft) => {
								draft.prefix = event.target.value || undefined;
							})
						}
						className="h-7 text-xs"
					/>
				</Field>
				<Field label="后缀">
					<Input
						value={expr.suffix ?? ""}
						placeholder="%"
						onChange={(event) =>
							onChange((draft) => {
								draft.suffix = event.target.value || undefined;
							})
						}
						className="h-7 text-xs"
					/>
				</Field>
			</div>

			<div className="space-y-2 rounded-md border border-border bg-background p-2">
				<div className="flex items-center justify-between gap-2">
					<span className="text-xs text-foreground">自动升降词</span>
					<Checkbox
						aria-label="自动升降词"
						checked={Boolean(expr.autoSign)}
						onCheckedChange={(checked) =>
							onChange((draft) => {
								draft.autoSign = checked === true || undefined;
							})
						}
					/>
				</div>
				<div className="flex items-center justify-between gap-2">
					<span className="text-xs text-foreground">按正负自动着色</span>
					<Checkbox
						aria-label="按正负自动着色"
						checked={Boolean(expr.autoColor)}
						onCheckedChange={(checked) =>
							onChange((draft) => {
								draft.autoColor = checked === true || undefined;
							})
						}
					/>
				</div>
				{expr.autoColor ? (
					<div className="flex items-center justify-between gap-2 border-t border-border pt-2">
						<div className="flex items-center gap-1.5">
							<span className="text-[11px] text-muted-foreground">正向</span>
							<input
								type="color"
								aria-label="正向色"
								title="正向色"
								value={expr.positiveColor ?? "#22c55e"}
								onChange={(event) =>
									onChange((draft) => {
										draft.positiveColor = event.target.value;
									})
								}
								className="size-6 cursor-pointer rounded-md border border-border bg-background p-0.5"
							/>
						</div>
						<ActionIconButton
							label="交换正负色"
							onClick={() =>
								onChange((draft) => {
									draft.positiveColor = expr.negativeColor ?? "#ef4444";
									draft.negativeColor = expr.positiveColor ?? "#22c55e";
								})
							}
						>
							<ArrowLeftRight className="size-3" aria-hidden="true" />
						</ActionIconButton>
						<div className="flex items-center gap-1.5">
							<span className="text-[11px] text-muted-foreground">负向</span>
							<input
								type="color"
								aria-label="负向色"
								title="负向色"
								value={expr.negativeColor ?? "#ef4444"}
								onChange={(event) =>
									onChange((draft) => {
										draft.negativeColor = event.target.value;
									})
								}
								className="size-6 cursor-pointer rounded-md border border-border bg-background p-0.5"
							/>
						</div>
					</div>
				) : null}
			</div>
		</div>
	);
}

export function TextConfig({
	component,
	onUpdateData,
	metrics,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
}) {
	const data = component.data as TextData;
	const segments = data.segments ?? [];
	const [selected, setSelected] = useState<number | null>(() => (segments.length ? segments.length - 1 : null));
	const [insertBefore, setInsertBefore] = useState(false);
	const [defaults, setDefaults] = useState<{ font?: string; fontSize?: number }>({});

	const metricName = (id: string) => metrics.find((metric) => metric.id === id)?.name ?? "未绑定";
	const editTextData = (recipe: (draft: TextData) => void) =>
		onUpdateData((draft) => {
			const target = draft as unknown as TextData;
			if (!Array.isArray(target.segments)) target.segments = [];
			recipe(target);
		});
	const safeIndex = selected !== null && selected < segments.length ? selected : null;
	const segment = safeIndex !== null ? segments[safeIndex] : null;
	const insertAt = safeIndex !== null ? (insertBefore ? safeIndex : safeIndex + 1) : segments.length;

	const patchSegment = (index: number, recipe: (draft: TextSegment) => void) =>
		editTextData((draft) => {
			recipe(draft.segments[index]);
		});
	const patchExpr = (index: number, recipe: (draft: TemplateExpr) => void) =>
		patchSegment(index, (draft) => {
			if (draft.mode === "tpl") recipe(draft.expr);
		});
	const patchAppearance = (index: number, recipe: (draft: TextAppearance) => void) =>
		patchSegment(index, (draft) => {
			if (!hasAppearance(draft)) return;
			if (!draft.appearance) draft.appearance = {};
			recipe(draft.appearance);
		});
	const insertSegment = (at: number, newSegment: TextSegment) => {
		editTextData((draft) => {
			if (hasAppearance(newSegment)) {
				if (defaults.font || defaults.fontSize) {
					newSegment.appearance = {
						...(newSegment.appearance ?? {}),
						...(defaults.font ? { font: defaults.font } : {}),
						...(defaults.fontSize ? { fontSize: defaults.fontSize } : {}),
					};
				}
			}
			draft.segments.splice(at, 0, newSegment);
		});
		setSelected(at);
	};
	const removeSegment = (index: number) => {
		editTextData((draft) => {
			draft.segments.splice(index, 1);
		});
		setSelected(null);
	};
	const moveSegment = (index: number, direction: -1 | 1) => {
		editTextData((draft) => {
			const list = draft.segments;
			const target = index + direction;
			if (target < 0 || target >= list.length) return;
			[list[index], list[target]] = [list[target], list[index]];
		});
		setSelected(index + direction);
	};
	const duplicateSegment = (index: number) => {
		const source = segments[index];
		if (!source) return;
		const copy = structuredClone(source);
		editTextData((draft) => {
			draft.segments.splice(index + 1, 0, copy);
		});
		setSelected(index + 1);
	};
	const applyFontAll = (font: string) =>
		editTextData((draft) => {
			for (const item of draft.segments) {
				if (!hasAppearance(item)) continue;
				item.appearance = { ...(item.appearance ?? {}), font: font || undefined };
			}
		});
	const applyFontSizeAll = (fontSize: number) =>
		editTextData((draft) => {
			for (const item of draft.segments) {
				if (!hasAppearance(item)) continue;
				item.appearance = { ...(item.appearance ?? {}), fontSize };
			}
		});

	return (
		<>
			<PropsSection icon={AlignLeft} title="内容">
				<div className="grid grid-cols-2 gap-2">
					<div className="space-y-1">
						<span className="text-[11px] text-muted-foreground">对齐</span>
						<div className="flex gap-1">
							{TEXT_ALIGN_OPTIONS.map((option) => {
								const active = data.align === option.value;
								return (
									<button
										key={option.value}
										type="button"
										aria-pressed={active}
										onClick={() =>
											editTextData((draft) => {
												draft.align = active ? undefined : option.value;
											})
										}
										className={cn(
											"flex h-7 flex-1 items-center justify-center rounded-md border text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
											active
												? "border-primary bg-primary/10 font-semibold text-primary"
												: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
										)}
									>
										{option.label}
									</button>
								);
							})}
						</div>
					</div>
					<div className="space-y-1">
						<span className="text-[11px] text-muted-foreground">缩进 (em)</span>
						<InputNumber
							value={data.indent ?? 0}
							min={0}
							max={12}
							onChange={(value) =>
								editTextData((draft) => {
									draft.indent = value === 0 ? undefined : value;
								})
							}
							className="w-full"
						/>
					</div>
				</div>

				<div className="flex min-h-14 flex-wrap items-center gap-1 rounded-md border border-border bg-muted/20 p-2">
					{segments.length === 0 ? (
						<span className="text-[11px] text-muted-foreground">点击下方按钮添加文本或变量</span>
					) : null}
					{segments.map((item, index) => {
						const isSelected = selected === index;
						if (item.mode === "text") {
							return (
								<span
									// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段无稳定 id, 顺序即片段顺序
									key={index}
									className="inline-flex items-center gap-1"
								>
									<span className="text-[10px] text-muted-foreground tabular-nums">{index + 1}</span>
									<Input
										value={item.content}
										aria-label="文本片段"
										placeholder="文本"
										onFocus={() => setSelected(index)}
										onChange={(event) =>
											patchSegment(index, (draft) => {
												if (draft.mode === "text") draft.content = event.target.value;
											})
										}
										style={{ width: `${Math.max(item.content.length, 3)}ch` }}
										className={cn(
											"h-6 min-w-12 max-w-60 px-1.5 py-0 text-xs",
											isSelected ? "border-primary" : "border-border",
										)}
									/>
								</span>
							);
						}
						if (item.mode === "br" || item.mode === "divider") {
							return (
								<button
									// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段无稳定 id, 顺序即片段顺序
									key={index}
									type="button"
									aria-pressed={isSelected}
									title={item.mode === "br" ? "换行" : "分割线"}
									onClick={() => setSelected(index)}
									className={cn(
										"inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
										isSelected
											? "border-primary bg-primary/10 text-primary"
											: "border-border bg-secondary text-muted-foreground hover:text-foreground",
									)}
								>
									<span className="text-[10px] tabular-nums">{index + 1}</span>
									{item.mode === "br" ? "↵ 换行" : "─ 分割线"}
								</button>
							);
						}
						if (item.mode === "time") {
							return (
								<button
									// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段无稳定 id, 顺序即片段顺序
									key={index}
									type="button"
									aria-pressed={isSelected}
									onClick={() => setSelected(index)}
									className={cn(
										"inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
										isSelected
											? "border-primary bg-primary/10 text-primary"
											: "border-border bg-background text-foreground hover:border-primary/45",
									)}
								>
									<span className="text-[10px] tabular-nums">{index + 1}</span>
									<Clock className="size-3" aria-hidden="true" />
									{item.unit === "year" ? "年" : item.unit === "month" ? "月" : "日"}
								</button>
							);
						}
						return (
							<button
								// biome-ignore lint/suspicious/noArrayIndexKey: 文本片段无稳定 id, 顺序即片段顺序
								key={index}
								type="button"
								aria-pressed={isSelected}
								onClick={() => setSelected(index)}
								className={cn(
									"inline-flex max-w-full items-center gap-1 truncate rounded-full border px-2 py-0.5 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
									isSelected
										? "border-primary bg-primary/10 text-primary"
										: "border-hue-blue-line bg-hue-blue-soft text-hue-blue-fg",
								)}
							>
								<Sigma className="size-3 shrink-0" aria-hidden="true" />
								<span className="truncate">{summarizeTemplateExpr(item.expr, metricName)}</span>
							</button>
						);
					})}
				</div>

				<div className="space-y-2">
					<div className="flex items-center justify-between gap-2">
						<span className="text-[11px] text-muted-foreground">插入方向</span>
						<div className="inline-flex items-center rounded-md border border-border bg-muted/40 p-0.5">
							<button
								type="button"
								aria-pressed={insertBefore}
								onClick={() => setInsertBefore(true)}
								className={cn(
									"inline-flex items-center gap-1 rounded-sm px-2 py-0.5 text-xs font-medium transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
									insertBefore
										? "bg-primary text-primary-foreground"
										: "text-muted-foreground hover:bg-background hover:text-foreground",
								)}
							>
								<ArrowLeft className="size-3" aria-hidden="true" />
								向前插入
							</button>
							<button
								type="button"
								aria-pressed={!insertBefore}
								onClick={() => setInsertBefore(false)}
								className={cn(
									"inline-flex items-center gap-1 rounded-sm px-2 py-0.5 text-xs font-medium transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
									!insertBefore
										? "bg-primary text-primary-foreground"
										: "text-muted-foreground hover:bg-background hover:text-foreground",
								)}
							>
								向后插入
								<ArrowRight className="size-3" aria-hidden="true" />
							</button>
						</div>
					</div>
					<div className="flex flex-wrap items-center gap-1.5">
						<Button
							type="button"
							size="xs"
							variant="outline"
							onClick={() => insertSegment(insertAt, { mode: "text", content: "" })}
						>
							<Type className="size-3" aria-hidden="true" />
							文本
						</Button>
						<Button
							type="button"
							size="xs"
							variant="outline"
							onClick={() =>
								insertSegment(insertAt, {
									mode: "tpl",
									expr: { metricId: "", pickX: "rows", pickY: [{ key: "current" }], topN: 1 },
								})
							}
						>
							<Sigma className="size-3" aria-hidden="true" />
							变量
						</Button>
						<Button
							type="button"
							size="xs"
							variant="outline"
							onClick={() => insertSegment(insertAt, { mode: "time", unit: "year" })}
						>
							<Clock className="size-3" aria-hidden="true" />
							时间
						</Button>
						<Button type="button" size="xs" variant="outline" onClick={() => insertSegment(insertAt, { mode: "br" })}>
							<Plus className="size-3" aria-hidden="true" />
							换行
						</Button>
						<Button
							type="button"
							size="xs"
							variant="outline"
							onClick={() => insertSegment(insertAt, { mode: "divider" })}
						>
							<Minus className="size-3" aria-hidden="true" />
							分割线
						</Button>
					</div>
				</div>

				{segment && safeIndex !== null ? (
					<div className="space-y-2.5 rounded-md border border-border bg-background p-2.5">
						<div className="flex items-center justify-between gap-2">
							<span className="truncate text-[11px] text-muted-foreground">
								片段 {safeIndex + 1} ·{" "}
								{segment.mode === "text"
									? "文本段"
									: segment.mode === "br"
										? "换行段"
										: segment.mode === "divider"
											? "分割线段"
											: segment.mode === "time"
												? "时间变量"
												: `变量 · ${metricName(segment.expr.metricId)}`}
							</span>
							<div className="flex shrink-0 items-center gap-0.5">
								<ActionIconButton label="上移片段" onClick={() => moveSegment(safeIndex, -1)}>
									<ChevronUp className="size-3.5" aria-hidden="true" />
								</ActionIconButton>
								<ActionIconButton label="下移片段" onClick={() => moveSegment(safeIndex, 1)}>
									<ChevronDown className="size-3.5" aria-hidden="true" />
								</ActionIconButton>
								<ActionIconButton label="复制片段" onClick={() => duplicateSegment(safeIndex)}>
									<Copy className="size-3" aria-hidden="true" />
								</ActionIconButton>
								<ActionIconButton label="删除片段" tone="danger" onClick={() => removeSegment(safeIndex)}>
									<Trash2 className="size-3" aria-hidden="true" />
								</ActionIconButton>
							</div>
						</div>

						{segment.mode === "text" ? (
							<Textarea
								value={segment.content}
								rows={2}
								aria-label="文本内容"
								onChange={(event) =>
									patchSegment(safeIndex, (draft) => {
										if (draft.mode === "text") draft.content = event.target.value;
									})
								}
								className="min-h-14 text-xs"
							/>
						) : segment.mode === "tpl" ? (
							<ExprForm expr={segment.expr} metrics={metrics} onChange={(recipe) => patchExpr(safeIndex, recipe)} />
						) : segment.mode === "time" ? (
							<div className="flex items-center gap-1.5">
								<span className="text-[11px] text-muted-foreground">单位</span>
								{(["year", "month", "day"] as const).map((unit) => {
									const active = segment.unit === unit;
									return (
										<button
											key={unit}
											type="button"
											aria-pressed={active}
											onClick={() =>
												patchSegment(safeIndex, (draft) => {
													if (draft.mode === "time") draft.unit = unit;
												})
											}
											className={cn(
												"rounded-md border px-2 py-0.5 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
												active
													? "border-primary bg-primary/10 font-semibold text-primary"
													: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
											)}
										>
											{unit === "year" ? "年" : unit === "month" ? "月" : "日"}
										</button>
									);
								})}
							</div>
						) : (
							<p className="rounded-md border border-dashed border-border px-2 py-2 text-[11px] text-muted-foreground">
								{segment.mode === "br" ? "换行段在预览时产生一次换行。" : "分割线段在预览时绘制一条水平分隔线。"}
							</p>
						)}

						{hasAppearance(segment) ? (
							<TextAppearanceBar
								value={segment.appearance ?? {}}
								onChange={(recipe) => patchAppearance(safeIndex, recipe)}
							/>
						) : null}
					</div>
				) : (
					<div className="rounded-md border border-dashed border-border p-3 text-center text-[11px] text-muted-foreground">
						点击上方文本或变量片段进行编辑
					</div>
				)}
			</PropsSection>

			<PropsSection icon={Layers} title="批量设置" defaultOpen={false}>
				<Field label="字体（应用到全部 + 新片段默认）">
					<Select
						value={defaults.font ?? DEFAULT_FONT_VALUE}
						onValueChange={(next) => {
							const value = String(next ?? DEFAULT_FONT_VALUE);
							const font = value === DEFAULT_FONT_VALUE ? undefined : value;
							applyFontAll(font ?? "");
							setDefaults((prev) => ({ ...prev, font }));
						}}
					>
						<SelectTrigger aria-label="批量字体" className="h-8 w-full text-xs">
							<SelectValue>
								{SHEET_FONT_OPTIONS.find(
									(option) => (option.value || DEFAULT_FONT_VALUE) === (defaults.font ?? DEFAULT_FONT_VALUE),
								)?.label ?? "默认字体"}
							</SelectValue>
						</SelectTrigger>
						<SelectContent alignItemWithTrigger={false} align="start" className="max-h-64">
							<SelectItem value={DEFAULT_FONT_VALUE}>默认字体</SelectItem>
							{SHEET_FONT_OPTIONS.filter((option) => option.value).map((option) => (
								<SelectItem key={option.value} value={option.value} style={{ fontFamily: option.value }}>
									{option.label}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				</Field>
				<Field label="字号（应用到全部 + 新片段默认）">
					<Select
						value={defaults.fontSize ? String(defaults.fontSize) : DEFAULT_FONT_VALUE}
						onValueChange={(next) => {
							const value = String(next ?? DEFAULT_FONT_VALUE);
							if (value === DEFAULT_FONT_VALUE) {
								setDefaults((prev) => ({ ...prev, fontSize: undefined }));
								return;
							}
							const size = Number(value);
							applyFontSizeAll(size);
							setDefaults((prev) => ({ ...prev, fontSize: size }));
						}}
					>
						<SelectTrigger aria-label="批量字号" className="h-8 w-full text-xs">
							<SelectValue>{defaults.fontSize ? String(defaults.fontSize) : "默认字号"}</SelectValue>
						</SelectTrigger>
						<SelectContent alignItemWithTrigger={false} align="start">
							<SelectItem value={DEFAULT_FONT_VALUE}>默认字号</SelectItem>
							{FONT_SIZES.map((size) => (
								<SelectItem key={size} value={String(size)}>
									{size}
								</SelectItem>
							))}
						</SelectContent>
					</Select>
				</Field>
			</PropsSection>
		</>
	);
}
