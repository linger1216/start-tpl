import { ChevronRight, Copy, LayoutPanelTop, Palette, Plus, Settings2, Sigma, Table2 } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { toast } from "sonner";
import { ActionButton } from "#/components/ui/action-button";
import { Button } from "#/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "#/components/ui/collapsible";
import { Input } from "#/components/ui/input";
import { InputNumber } from "#/components/ui/input-number";
import { JsonBlock } from "#/components/ui/json-block";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { Switch } from "#/components/ui/switch";
import { Tabs, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Textarea } from "#/components/ui/textarea";
import type { DataSourceRow, GroupMappingRow, MetricRow, SheetColumnConfig } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import {
	type BorderStyle,
	createDefaultSheetAppearance,
	readBiColumnAppearance,
	readBiSheetAppearance,
	SHEET_APPEARANCE_READ_OPTIONS,
	SHEET_VARIANT_OPTIONS,
	type SheetAppearanceConfig,
} from "../shared/model";
import { ColumnWidthBar } from "./column-width-bar";
import { FormulaConfig } from "./formula-config";
import { MetricConfig } from "./metric-config";
import {
	createColumnModeData,
	type EditableSheet,
	findColumn,
	isGroupColumn,
	readTotalConfig,
	readUserData,
	SHEET_BORDER_STYLE_OPTIONS,
	SHEET_COLUMN_MODE_OPTIONS,
	SHEET_SORT_OPTIONS,
	SHEET_TOTAL_STRATEGY_OPTIONS,
	type SheetColumnMode,
	type SheetSortValue,
} from "./model";
import { RankColorBar } from "./rank-color-bar";
import { TextAppearanceBar } from "./text-appearance-bar";
import { UserDataConfig } from "./user-data-config";

type TabValue = "column" | "sheet" | "json";

function PropsSection({
	icon: Icon,
	title,
	children,
	defaultOpen = true,
}: {
	icon: React.ComponentType<{ className?: string }>;
	title: string;
	children: React.ReactNode;
	defaultOpen?: boolean;
}) {
	const [open, setOpen] = useState(defaultOpen);
	return (
		<Collapsible open={open} onOpenChange={setOpen} className="rounded-lg border border-border bg-card">
			<CollapsibleTrigger className="flex w-full items-center gap-1.5 rounded-lg px-3 py-2 text-left text-xs font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary">
				<ChevronRight
					className={cn("size-3.5 transition-transform duration-200 ease-brand", open && "rotate-90")}
					aria-hidden="true"
				/>
				<Icon className="size-3.5" />
				{title}
			</CollapsibleTrigger>
			<CollapsibleContent>
				<div className="space-y-3 border-t border-border p-3">{children}</div>
			</CollapsibleContent>
		</Collapsible>
	);
}

function AppearanceSubSection({
	icon: Icon,
	label,
	children,
}: {
	icon: React.ComponentType<{ className?: string }>;
	label: string;
	children: React.ReactNode;
}) {
	return (
		<div className="space-y-2 rounded-md border border-border bg-background p-2">
			<div className="flex items-center gap-1.5">
				<span className="grid size-5 place-items-center rounded-md bg-secondary text-muted-foreground">
					<Icon className="size-3" aria-hidden="true" />
				</span>
				<span className="text-xs font-medium text-muted-foreground">{label}</span>
			</div>
			{children}
		</div>
	);
}

export function RightPropsPanel({
	sheet,
	metrics,
	dataSources,
	groupMappings,
	selectedColumn,
	patchSheet,
	onAddSibling,
	onAddChild,
	onRequestRemove,
	onMoveColumn,
	onBeforeMetricChange,
}: {
	sheet: Readonly<EditableSheet>;
	metrics: MetricRow[];
	dataSources: DataSourceRow[];
	groupMappings: GroupMappingRow[];
	selectedColumn: SheetColumnConfig | null;
	patchSheet: (recipe: (draft: EditableSheet) => void) => void;
	onAddSibling: (columnId: string) => void;
	onAddChild: (columnId: string) => void;
	onRequestRemove: (columnId: string) => void;
	onMoveColumn: (columnId: string, direction: -1 | 1) => void;
	onBeforeMetricChange?: (metric: MetricRow) => Promise<boolean>;
}) {
	const selectedId = selectedColumn?.id ?? null;
	const [tab, setTab] = useState<TabValue>(() => (selectedColumn ? "column" : "sheet"));

	useEffect(() => {
		if (selectedId) setTab("column");
		else setTab((previous) => (previous === "column" ? "sheet" : previous));
	}, [selectedId]);

	const patchColumn = useCallback(
		(recipe: (draft: SheetColumnConfig) => void) => {
			if (!selectedId) return;
			patchSheet((draft) => {
				const column = findColumn(selectedId, draft.config.columns);
				if (column) recipe(column);
			});
		},
		[selectedId, patchSheet],
	);

	const patchAppearance = useCallback(
		<K extends "border" | "header" | "data" | "total">(
			section: K,
			recipe: (draft: SheetAppearanceSection<K>) => void,
		) => {
			patchSheet((draft) => {
				recipe(draft.config.appearance[section] as SheetAppearanceSection<K>);
			});
		},
		[patchSheet],
	);

	const appearance = readBiSheetAppearance(
		sheet.config.appearance,
		createDefaultSheetAppearance(),
		SHEET_APPEARANCE_READ_OPTIONS,
	);
	const totalConfig = readTotalConfig(sheet.config.total);
	const isContainer = selectedColumn ? isGroupColumn(selectedColumn) : false;
	const isGroupLeaf = selectedColumn ? !isContainer && selectedColumn.mode === "group" : false;
	const columnAppearance = selectedColumn ? readBiColumnAppearance(selectedColumn.appearance) : {};

	function changeColumnMode(mode: Exclude<SheetColumnMode, "group">) {
		patchColumn((draft) => {
			if (draft.mode === mode) return;
			const nextData = createColumnModeData(draft, mode);
			draft.mode = mode;
			draft.data = nextData;
		});
	}

	function copySheetJson() {
		const text = JSON.stringify(sheet, null, 2);
		void navigator.clipboard
			.writeText(text)
			.then(() => toast.success("已复制 JSON"))
			.catch(() => toast.error("复制失败，请手动选择文本复制"));
	}

	return (
		<div className="flex h-full min-h-0 flex-col">
			<Tabs
				value={tab}
				onValueChange={(next) => setTab(next as TabValue)}
				variant="segmented"
				className="flex min-h-0 min-w-0 flex-1 flex-col gap-0"
			>
				<div className="shrink-0 border-b border-border p-2">
					<TabsList className="flex w-full">
						<TabsTrigger value="column" className="flex-1 justify-center px-1 text-xs">
							列配置
						</TabsTrigger>
						<TabsTrigger value="sheet" className="flex-1 justify-center px-1 text-xs">
							报表配置
						</TabsTrigger>
						<TabsTrigger value="json" className="flex-1 justify-center px-1 text-xs">
							JSON
						</TabsTrigger>
					</TabsList>
				</div>

				<div className="min-h-0 min-w-0 flex-1 overflow-y-auto p-3">
					{tab === "json" ? (
						<div className="space-y-3">
							<div className="flex items-center justify-between gap-2">
								<p className="text-xs text-muted-foreground">当前可编辑的报表状态</p>
								<Button type="button" size="xs" variant="outline" onClick={copySheetJson}>
									<Copy className="size-3" aria-hidden="true" />
									复制
								</Button>
							</div>
							<JsonBlock value={sheet} className="max-h-[60vh] bg-secondary/40" />
						</div>
					) : tab === "column" ? (
						<div className="space-y-3">
							<PropsSection icon={Settings2} title="列属性">
								{selectedColumn ? (
									<div className="space-y-3">
										<div className="block space-y-1">
											<span className="block text-xs text-muted-foreground">列名称</span>
											<Input
												value={selectedColumn.label}
												maxLength={200}
												onClick={(event) => event.stopPropagation()}
												onChange={(event) =>
													patchColumn((draft) => {
														draft.label = event.target.value;
													})
												}
												className="h-8 text-xs"
											/>
										</div>

										{isContainer ? (
											<p className="rounded-md border border-dashed border-border px-2 py-2 text-xs text-muted-foreground">
												表头分组容器（含 {(selectedColumn.children ?? []).length}{" "}
												个直属子列），可继续添加子列或删除整组。
											</p>
										) : isGroupLeaf ? (
											<p className="rounded-md border border-dashed border-border px-2 py-2 text-xs text-muted-foreground">
												分组维度列用于显示指标分组的行键（组名），不支持切换类型。
											</p>
										) : (
											<div className="block space-y-1">
												<span className="block text-xs text-muted-foreground">列类型</span>
												<Select
													value={selectedColumn.mode ?? "metric"}
													onValueChange={(next) => changeColumnMode(next as Exclude<SheetColumnMode, "group">)}
												>
													<SelectTrigger aria-label="列类型" className="h-8 w-full min-w-0 text-xs">
														<SelectValue>
															{SHEET_COLUMN_MODE_OPTIONS.find((option) => option.value === selectedColumn.mode)
																?.label ?? "指标列"}
														</SelectValue>
													</SelectTrigger>
													<SelectContent alignItemWithTrigger={false} align="start">
														{SHEET_COLUMN_MODE_OPTIONS.map((option) => (
															<SelectItem key={option.value} value={option.value}>
																{option.label}
															</SelectItem>
														))}
													</SelectContent>
												</Select>
											</div>
										)}

										{!isContainer && !isGroupLeaf && selectedColumn.mode === "metric" ? (
											<MetricConfig
												key={selectedColumn.id}
												column={selectedColumn}
												metrics={metrics}
												dataSources={dataSources}
												onChange={patchColumn}
												onBeforeMetricChange={onBeforeMetricChange}
											/>
										) : null}
										{!isContainer && selectedColumn.mode === "user" ? (
											<UserDataConfig
												key={selectedColumn.id}
												column={selectedColumn}
												groupMappings={groupMappings}
												onChange={(recipe) =>
													patchColumn((draft) => {
														if (draft.mode === "user") {
															const nextData = { ...readUserData(draft.data) };
															recipe(nextData);
															draft.data = nextData;
														}
													})
												}
											/>
										) : null}
										{!isContainer && selectedColumn.mode === "formula" ? (
											<FormulaConfig
												key={selectedColumn.id}
												column={selectedColumn}
												columns={sheet.config.columns}
												onChange={patchColumn}
											/>
										) : null}

										<div className="flex flex-wrap items-center gap-2 border-t border-border pt-2">
											<Button type="button" size="xs" variant="outline" onClick={() => onAddChild(selectedColumn.id)}>
												<Plus className="size-3" aria-hidden="true" />
												添加子列
											</Button>
											<Button type="button" size="xs" variant="outline" onClick={() => onAddSibling(selectedColumn.id)}>
												<Plus className="size-3" aria-hidden="true" />
												添加同级
											</Button>
											<ActionButton onClick={() => onMoveColumn(selectedColumn.id, -1)}>前移</ActionButton>
											<ActionButton onClick={() => onMoveColumn(selectedColumn.id, 1)}>后移</ActionButton>
											<ActionButton tone="danger" onClick={() => onRequestRemove(selectedColumn.id)}>
												{isContainer ? "删除整组" : "删除列"}
											</ActionButton>
										</div>
									</div>
								) : (
									<p className="py-4 text-center text-xs text-muted-foreground">
										点击画布中的列查看属性；未选中列时默认显示报表配置。
									</p>
								)}
							</PropsSection>

							<PropsSection icon={Palette} title="列外观">
								{selectedColumn ? (
									<div className="space-y-3">
										<ColumnWidthBar
											width={columnAppearance.width}
											onChange={(width) =>
												patchColumn((draft) => {
													const next = { ...(draft.appearance ?? {}) };
													if (width === undefined) delete next.width;
													else next.width = width;
													draft.appearance = next;
												})
											}
										/>
										{!isContainer && !isGroupLeaf ? (
											<div className="block space-y-1">
												<span className="block text-xs text-muted-foreground">排序</span>
												<Select
													value={
														selectedColumn.sort === "asc" || selectedColumn.sort === "desc"
															? selectedColumn.sort
															: "__none__"
													}
													onValueChange={(next) =>
														patchColumn((draft) => {
															const value = String(next ?? "__none__");
															draft.sort = value === "__none__" ? undefined : (value as SheetSortValue);
														})
													}
												>
													<SelectTrigger aria-label="列排序" className="h-8 w-full min-w-0 text-xs">
														<SelectValue>
															{SHEET_SORT_OPTIONS.find((option) => option.value === (selectedColumn.sort ?? ""))
																?.label ?? "不排序"}
														</SelectValue>
													</SelectTrigger>
													<SelectContent alignItemWithTrigger={false} align="start">
														{SHEET_SORT_OPTIONS.map((option) => (
															<SelectItem key={option.value || "none"} value={option.value || "__none__"}>
																{option.label}
															</SelectItem>
														))}
													</SelectContent>
												</Select>
											</div>
										) : null}
										{!isContainer && !isGroupLeaf ? (
											<RankColorBar
												value={columnAppearance.rankColor}
												onChange={(rankColor) =>
													patchColumn((draft) => {
														const next = { ...(draft.appearance ?? {}) };
														if (rankColor === undefined) delete next.rankColor;
														else next.rankColor = rankColor;
														draft.appearance = next;
													})
												}
											/>
										) : null}
									</div>
								) : (
									<p className="py-4 text-center text-xs text-muted-foreground">点击画布中的列查看外观</p>
								)}
							</PropsSection>
						</div>
					) : (
						<div className="space-y-3">
							<PropsSection icon={Table2} title="基本信息">
								<div className="space-y-2.5">
									<div className="block space-y-1">
										<span className="block text-xs text-muted-foreground">报表名称</span>
										<Input
											value={sheet.name}
											maxLength={128}
											placeholder="如 华东区域销售报表"
											onClick={(event) => event.stopPropagation()}
											onChange={(event) =>
												patchSheet((draft) => {
													draft.name = event.target.value;
												})
											}
											className="h-8 text-xs"
										/>
									</div>
									<div className="block space-y-1">
										<span className="block text-xs text-muted-foreground">描述</span>
										<Textarea
											value={sheet.description}
											maxLength={2000}
											rows={2}
											placeholder="可选，简要说明报表用途"
											onClick={(event) => event.stopPropagation()}
											onChange={(event) =>
												patchSheet((draft) => {
													draft.description = event.target.value;
												})
											}
											className="min-h-16 text-xs"
										/>
									</div>
									<div className="flex items-center justify-between gap-2">
										<span className="text-xs text-muted-foreground">共享给其他用户</span>
										<Switch
											aria-label="共享报表"
											checked={sheet.share}
											label={sheet.share ? "已共享" : "私有"}
											onCheckedChange={(next) =>
												patchSheet((draft) => {
													draft.share = next;
												})
											}
										/>
									</div>
									<div className="flex items-center justify-between gap-2">
										<span className="text-xs text-muted-foreground">启用状态</span>
										<Switch
											aria-label="启用报表"
											checked={sheet.status}
											label={sheet.status ? "启用" : "停用"}
											onCheckedChange={(next) =>
												patchSheet((draft) => {
													draft.status = next;
												})
											}
										/>
									</div>
								</div>
							</PropsSection>

							<PropsSection icon={Sigma} title="合计行">
								<div className="space-y-2.5">
									<div className="flex items-center justify-between gap-2">
										<span className="text-xs text-muted-foreground">显示合计行</span>
										<Switch
											aria-label="显示合计行"
											checked={Boolean(sheet.config.total.enabled)}
											label={sheet.config.total.enabled ? "显示" : "不显示"}
											onCheckedChange={(next) =>
												patchSheet((draft) => {
													draft.config.total.enabled = next;
												})
											}
										/>
									</div>
									{sheet.config.total.enabled ? (
										<div className="grid grid-cols-2 gap-2">
											{SHEET_VARIANT_OPTIONS.map((option) => (
												<div key={option.value} className="block space-y-1">
													<span className="block text-[11px] text-muted-foreground">{option.label}</span>
													<Select
														value={totalConfig.strategies?.[option.value] ?? "NONE"}
														onValueChange={(next) =>
															patchSheet((draft) => {
																draft.config.total.strategies = {
																	...(draft.config.total.strategies ?? {}),
																	[option.value]: String(next ?? "NONE"),
																};
															})
														}
													>
														<SelectTrigger
															aria-label={`${option.label}合计策略`}
															className="h-8 w-full min-w-0 text-xs"
														>
															<SelectValue>
																{SHEET_TOTAL_STRATEGY_OPTIONS.find(
																	(item) => item.value === (totalConfig.strategies?.[option.value] ?? "NONE"),
																)?.label ?? "不合计"}
															</SelectValue>
														</SelectTrigger>
														<SelectContent alignItemWithTrigger={false} align="start">
															{SHEET_TOTAL_STRATEGY_OPTIONS.map((strategy) => (
																<SelectItem key={strategy.value} value={strategy.value}>
																	{strategy.label}
																</SelectItem>
															))}
														</SelectContent>
													</Select>
												</div>
											))}
										</div>
									) : null}
								</div>
							</PropsSection>

							<PropsSection icon={Palette} title="表级外观">
								<div className="space-y-2.5">
									<AppearanceSubSection icon={LayoutPanelTop} label="边框">
										<div className="flex items-center gap-2">
											<Select
												value={appearance.border.style ?? "none"}
												onValueChange={(next) =>
													patchAppearance("border", (draft) => {
														draft.style = String(next ?? "none") as BorderStyle;
													})
												}
											>
												<SelectTrigger aria-label="边框样式" className="h-8 min-w-0 flex-1 text-xs">
													<SelectValue>
														{SHEET_BORDER_STYLE_OPTIONS.find(
															(option) => option.value === (appearance.border.style ?? "none"),
														)?.label ?? "无边框"}
													</SelectValue>
												</SelectTrigger>
												<SelectContent alignItemWithTrigger={false} align="start">
													{SHEET_BORDER_STYLE_OPTIONS.map((option) => (
														<SelectItem key={option.value} value={option.value}>
															{option.label}
														</SelectItem>
													))}
												</SelectContent>
											</Select>
											<input
												type="color"
												aria-label="边框颜色"
												title="边框颜色"
												value={appearance.border.color ?? "#e4e7ec"}
												onChange={(event) =>
													patchAppearance("border", (draft) => {
														draft.color = event.target.value;
													})
												}
												className="size-7 shrink-0 cursor-pointer rounded-md border border-border bg-background p-0.5"
											/>
											<InputNumber
												value={appearance.border.size ?? 1}
												min={1}
												max={4}
												onChange={(size) =>
													patchAppearance("border", (draft) => {
														draft.size = size;
													})
												}
												className="w-14"
											/>
										</div>
									</AppearanceSubSection>

									<AppearanceSubSection icon={LayoutPanelTop} label="表头">
										<TextAppearanceBar
											value={appearance.header}
											onChange={(recipe) => patchAppearance("header", recipe)}
										/>
									</AppearanceSubSection>

									<AppearanceSubSection icon={Table2} label="数据">
										<TextAppearanceBar
											value={appearance.data}
											onChange={(recipe) => patchAppearance("data", recipe)}
											extra={
												<Switch
													aria-label="斑马纹"
													checked={Boolean(appearance.data.zebra)}
													label="斑马纹"
													onCheckedChange={(next) =>
														patchAppearance("data", (draft) => {
															draft.zebra = next;
														})
													}
												/>
											}
										/>
									</AppearanceSubSection>

									<AppearanceSubSection icon={Sigma} label="合计">
										<TextAppearanceBar
											value={appearance.total}
											onChange={(recipe) => patchAppearance("total", recipe)}
										/>
									</AppearanceSubSection>
								</div>
							</PropsSection>
						</div>
					)}
				</div>
			</Tabs>
		</div>
	);
}

type SheetAppearanceSection<K extends "border" | "header" | "data" | "total"> = K extends "border"
	? SheetAppearanceConfig["border"]
	: K extends "data"
		? SheetAppearanceConfig["data"]
		: SheetAppearanceConfig["header"];
