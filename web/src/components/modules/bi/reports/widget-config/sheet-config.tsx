import {
	ArrowDown,
	ArrowUp,
	ArrowUpDown,
	Clock,
	Database,
	ExternalLink,
	Eye,
	EyeOff,
	Gauge,
	Palette,
	Table2,
	X,
} from "lucide-react";
import { buttonVariants } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { InputNumber } from "#/components/ui/input-number";
import { SearchSelect } from "#/components/ui/search-select";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import type { MetricRow, SheetRow, TimeRange } from "#/lib/api/bi";
import { cn } from "#/lib/utils";
import {
	type BorderStyle,
	createDefaultTableAppearance,
	DRILLABLE_FIELDS,
	REPORT_APPEARANCE_READ_OPTIONS,
	readBiColumnAppearance,
	readBiSheetAppearance,
	type SheetAppearanceConfig,
	type TextAppearance,
} from "../../shared/model";
import { ColumnWidthBar } from "../../sheets/column-width-bar";
import { CustomTimeRangeSwitch } from "../../sheets/custom-time-range";
import { SHEET_BORDER_STYLE_OPTIONS } from "../../sheets/model";
import { RankColorBar } from "../../sheets/rank-color-bar";
import { TextAppearanceBar } from "../../sheets/text-appearance-bar";
import {
	createDefaultFields,
	type PreviewFieldConfig,
	type ReportComponent,
	type SheetData,
	type SheetMetricData,
	type SheetSheetData,
} from "../model";
import { MetricSelectField, PropsSection, SwitchRow } from "./shared";

const SORT_CYCLE: Array<"none" | "asc" | "desc"> = ["none", "asc", "desc"];

function ToggleIconButton({
	label,
	active,
	onClick,
	children,
}: {
	label: string;
	active?: boolean;
	onClick: () => void;
	children: React.ReactNode;
}) {
	return (
		<button
			type="button"
			title={label}
			aria-label={label}
			aria-pressed={active}
			onClick={onClick}
			className={cn(
				"inline-flex size-7 shrink-0 items-center justify-center rounded-md border transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
				active
					? "border-primary/40 bg-primary/10 text-primary"
					: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
			)}
		>
			{children}
		</button>
	);
}

function FieldRow({
	field,
	onPatch,
}: {
	field: PreviewFieldConfig;
	onPatch: (recipe: (draft: PreviewFieldConfig) => void) => void;
}) {
	const appearance = readBiColumnAppearance(field.appearance, REPORT_APPEARANCE_READ_OPTIONS);
	const visible = field.visible !== false;
	const sort = field.sort ?? "none";
	const drillableField = DRILLABLE_FIELDS.includes(field.field);
	const SortIcon = sort === "asc" ? ArrowUp : sort === "desc" ? ArrowDown : ArrowUpDown;
	const patchAppearance = (recipe: (draft: NonNullable<PreviewFieldConfig["appearance"]>) => void) =>
		onPatch((draft) => {
			const next = { ...readBiColumnAppearance(draft.appearance, REPORT_APPEARANCE_READ_OPTIONS) };
			recipe(next);
			draft.appearance = next;
		});

	return (
		<div className="space-y-2 rounded-md border border-border bg-background p-2.5">
			<div className="flex items-center gap-1.5">
				<span className="inline-flex h-6 shrink-0 items-center rounded-md bg-secondary px-2 font-mono text-[11px] text-muted-foreground">
					{field.field}
				</span>
				<Input
					value={field.label ?? ""}
					placeholder="列别名"
					aria-label={`${field.field} 列别名`}
					onChange={(event) =>
						onPatch((draft) => {
							draft.label = event.target.value;
						})
					}
					className="h-7 min-w-0 flex-1 text-xs"
				/>
				<ToggleIconButton
					label={visible ? "隐藏列" : "显示列"}
					active={visible}
					onClick={() =>
						onPatch((draft) => {
							draft.visible = !visible;
						})
					}
				>
					{visible ? (
						<Eye className="size-3.5" aria-hidden="true" />
					) : (
						<EyeOff className="size-3.5" aria-hidden="true" />
					)}
				</ToggleIconButton>
				<ToggleIconButton
					label="排序 (无 → 升序 → 降序)"
					active={sort !== "none"}
					onClick={() =>
						onPatch((draft) => {
							draft.sort = SORT_CYCLE[(SORT_CYCLE.indexOf(sort) + 1) % SORT_CYCLE.length];
						})
					}
				>
					<SortIcon className="size-3.5" aria-hidden="true" />
				</ToggleIconButton>
			</div>

			{drillableField ? (
				<SwitchRow
					label="支持点击下钻分组明细"
					checked={field.drillable !== false}
					onCheckedChange={(next) =>
						onPatch((draft) => {
							draft.drillable = next;
						})
					}
				/>
			) : null}

			<div className="h-px bg-border" />
			<ColumnWidthBar
				width={appearance.width}
				onChange={(width) =>
					patchAppearance((draft) => {
						draft.width = width;
					})
				}
			/>
			<div className="h-px bg-border" />
			<RankColorBar
				value={appearance.rankColor}
				onChange={(rankColor) =>
					patchAppearance((draft) => {
						draft.rankColor = rankColor;
					})
				}
			/>
		</div>
	);
}

function AppearanceSectionCard({ label, children }: { label: string; children: React.ReactNode }) {
	return (
		<div className="space-y-2 rounded-md border border-border bg-background p-2.5">
			<span className="block text-xs font-medium text-muted-foreground">{label}</span>
			{children}
		</div>
	);
}

function SheetModeToggle({
	mode,
	onChange,
}: {
	mode: "metric" | "sheet";
	onChange: (mode: "metric" | "sheet") => void;
}) {
	const options = [
		{ value: "metric" as const, label: "绑定指标", Icon: Gauge },
		{ value: "sheet" as const, label: "引用报表", Icon: Table2 },
	];
	return (
		<div className="grid grid-cols-2 gap-1 rounded-md border border-border bg-background p-0.5">
			{options.map((option) => {
				const active = mode === option.value;
				return (
					<button
						key={option.value}
						type="button"
						aria-pressed={active}
						onClick={() => onChange(option.value)}
						className={cn(
							"inline-flex items-center justify-center gap-1 rounded-sm px-2 py-1 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
							active
								? "bg-primary text-primary-foreground font-semibold"
								: "text-muted-foreground hover:bg-muted hover:text-foreground",
						)}
					>
						<option.Icon className="size-3.5" aria-hidden="true" />
						{option.label}
					</button>
				);
			})}
		</div>
	);
}

export function SheetConfig({
	component,
	onUpdateData,
	metrics,
	sheets,
	sheetsLoading,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
	sheets: SheetRow[];
	sheetsLoading?: boolean;
}) {
	const rawData = component.data as SheetData;
	const mode: "metric" | "sheet" = rawData.mode === "sheet" ? "sheet" : "metric";
	const metricData = rawData as SheetMetricData;
	const sheetData = rawData as SheetSheetData;
	const fields =
		Array.isArray(metricData.fields) && metricData.fields.length > 0 ? metricData.fields : createDefaultFields();
	const appearance = readBiSheetAppearance(
		metricData.appearance,
		createDefaultTableAppearance(),
		REPORT_APPEARANCE_READ_OPTIONS,
	);

	const patchMetricData = (recipe: (draft: SheetMetricData) => void) =>
		onUpdateData((draft) => {
			if (!draft.fields) draft.fields = createDefaultFields();
			if (!draft.appearance) draft.appearance = createDefaultTableAppearance();
			recipe(draft as unknown as SheetMetricData);
		});

	const patchField = (fieldKey: string, recipe: (draft: PreviewFieldConfig) => void) =>
		patchMetricData((draft) => {
			const list = Array.isArray(draft.fields) && draft.fields.length > 0 ? draft.fields : createDefaultFields();
			draft.fields = list.map((field) => {
				if (field.field !== fieldKey) return field;
				const next: PreviewFieldConfig = {
					...field,
					appearance: readBiColumnAppearance(field.appearance, REPORT_APPEARANCE_READ_OPTIONS),
				};
				recipe(next);
				return next;
			});
		});

	const patchAppearance = (recipe: (draft: SheetAppearanceConfig) => void) =>
		patchMetricData((draft) => {
			const next = readBiSheetAppearance(
				draft.appearance,
				createDefaultTableAppearance(),
				REPORT_APPEARANCE_READ_OPTIONS,
			);
			recipe(next);
			draft.appearance = next;
		});

	const changeMode = (nextMode: "metric" | "sheet") => {
		if (nextMode === mode) return;
		onUpdateData((draft) => {
			if (nextMode === "sheet") {
				draft.mode = "sheet";
				draft.sheetId = typeof draft.sheetId === "string" ? draft.sheetId : "";
				delete draft.metricId;
				return;
			}
			draft.mode = "metric";
			draft.metricId = typeof draft.metricId === "string" ? draft.metricId : "";
			if (!Array.isArray(draft.fields) || (draft.fields as unknown[]).length === 0)
				draft.fields = createDefaultFields();
			if (!draft.appearance) draft.appearance = createDefaultTableAppearance();
			delete draft.sheetId;
		});
	};

	const sheetOptions = sheets.map((sheet) => ({ value: sheet.id, label: sheet.name }));

	return (
		<>
			<PropsSection icon={Database} title="数据源">
				<SheetModeToggle mode={mode} onChange={changeMode} />
				{mode === "metric" ? (
					<MetricSelectField
						metrics={metrics}
						value={metricData.metricId}
						onChange={(metricId) => {
							const metric = metrics.find((item) => item.id === metricId);
							patchMetricData((draft) => {
								draft.metricId = metricId;
								const currentFields =
									Array.isArray(draft.fields) && draft.fields.length > 0 ? draft.fields : createDefaultFields();
								draft.fields = metric
									? currentFields.map((field) =>
											field.field === "current" && !field.label ? { ...field, label: metric.name } : field,
										)
									: currentFields;
							});
						}}
					/>
				) : (
					<div className="space-y-2">
						<span className="block text-xs text-muted-foreground">选择已有报表</span>
						<div className="flex items-center gap-1.5">
							<div className="min-w-0 flex-1">
								<SearchSelect
									label="选择报表"
									value={sheetData.sheetId || undefined}
									onValueChange={(next) =>
										onUpdateData((draft) => {
											draft.sheetId = next;
										})
									}
									options={sheetOptions}
									loading={sheetsLoading}
									placeholder={sheetData.sheetId ? "报表已失效" : "未选择"}
									emptyText={sheets.length === 0 ? "还没有可用报表" : "无匹配报表"}
								/>
							</div>
							{sheetData.sheetId ? (
								<button
									type="button"
									aria-label="清除引用报表"
									title="清除引用报表"
									onClick={() =>
										onUpdateData((draft) => {
											draft.sheetId = "";
										})
									}
									className="inline-flex size-7 shrink-0 items-center justify-center rounded-md border border-border bg-background text-muted-foreground transition-colors duration-150 ease-brand hover:border-primary/45 hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
								>
									<X className="size-3.5" aria-hidden="true" />
								</button>
							) : null}
						</div>
						{sheetData.sheetId ? (
							<a
								href={`/bi/sheets/${encodeURIComponent(sheetData.sheetId)}?mode=edit`}
								target="_blank"
								rel="noreferrer"
								className={cn(buttonVariants({ variant: "outline", size: "sm" }), "h-7 w-full gap-1 text-xs")}
							>
								<ExternalLink className="size-3" aria-hidden="true" />
								在报表中编辑
							</a>
						) : null}
						<p className="rounded-md border border-dashed border-border px-2 py-2 text-center text-[11px] leading-relaxed text-muted-foreground">
							引用已有报表后，报告内只读显示其效果；需要修改请跳转报表编辑。
						</p>
					</div>
				)}
			</PropsSection>

			{mode === "metric" ? (
				<>
					<PropsSection icon={Clock} title="时间">
						<p className="text-[11px] leading-relaxed text-muted-foreground">
							自定义查询时间窗口，不设则跟随全局时间搜索
						</p>
						<CustomTimeRangeSwitch
							value={metricData.fixedTimeRange}
							onChange={(range: TimeRange | undefined) =>
								patchMetricData((draft) => {
									draft.fixedTimeRange = range;
								})
							}
						/>
					</PropsSection>

					<PropsSection icon={Table2} title="字段">
						<div className="space-y-2">
							{fields.map((field) => (
								<FieldRow key={field.field} field={field} onPatch={(recipe) => patchField(field.field, recipe)} />
							))}
						</div>
					</PropsSection>

					<PropsSection icon={Palette} title="表级外观">
						<AppearanceSectionCard label="边框">
							<div className="flex items-center gap-2">
								<Select
									value={appearance.border.style ?? "none"}
									onValueChange={(next) =>
										patchAppearance((draft) => {
											draft.border.style = String(next ?? "none") as BorderStyle;
										})
									}
								>
									<SelectTrigger aria-label="边框样式" className="h-8 min-w-0 flex-1 text-xs">
										<SelectValue>
											{SHEET_BORDER_STYLE_OPTIONS.find((option) => option.value === (appearance.border.style ?? "none"))
												?.label ?? "无边框"}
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
										patchAppearance((draft) => {
											draft.border.color = event.target.value;
										})
									}
									className="size-7 shrink-0 cursor-pointer rounded-md border border-border bg-background p-0.5"
								/>
								<InputNumber
									value={appearance.border.size ?? 1}
									min={1}
									max={4}
									onChange={(size) =>
										patchAppearance((draft) => {
											draft.border.size = size;
										})
									}
									className="w-14"
								/>
							</div>
						</AppearanceSectionCard>

						<AppearanceSectionCard label="表头">
							<TextAppearanceBar
								value={appearance.header}
								onChange={(recipe) =>
									patchAppearance((draft) => {
										recipe(draft.header as TextAppearance);
									})
								}
							/>
						</AppearanceSectionCard>

						<AppearanceSectionCard label="数据">
							<TextAppearanceBar
								value={appearance.data}
								onChange={(recipe) =>
									patchAppearance((draft) => {
										recipe(draft.data as TextAppearance);
									})
								}
							/>
							<div className="h-px bg-border" />
							<SwitchRow
								label="斑马纹"
								checked={Boolean(appearance.data.zebra)}
								onCheckedChange={(next) =>
									patchAppearance((draft) => {
										draft.data.zebra = next;
									})
								}
							/>
						</AppearanceSectionCard>

						<AppearanceSectionCard label="合计">
							<TextAppearanceBar
								value={appearance.total}
								onChange={(recipe) =>
									patchAppearance((draft) => {
										recipe(draft.total as TextAppearance);
									})
								}
							/>
						</AppearanceSectionCard>
					</PropsSection>
				</>
			) : null}
		</>
	);
}
