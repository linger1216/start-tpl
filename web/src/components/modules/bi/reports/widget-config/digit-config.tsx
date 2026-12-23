import { Binary, Clock, Palette } from "lucide-react";
import { Input } from "#/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import type { MetricRow, TimeRange } from "#/lib/api/bi";
import { isVariantKey, type TextAppearance, VARIANT_META, VARIANT_OPTIONS } from "../../shared/model";
import { CustomTimeRangeSwitch } from "../../sheets/custom-time-range";
import { TextAppearanceBar } from "../../sheets/text-appearance-bar";
import type { DigitData, DigitSlot, ReportComponent } from "../model";
import { MetricSelectField, PropsSection } from "./shared";

function SlotEditor({
	slotKey,
	slot,
	onUpdateData,
}: {
	slotKey: "digit1" | "digit2";
	slot: DigitSlot | undefined;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
}) {
	const variant = slot?.variant ?? (slotKey === "digit1" ? "current" : "ly");
	const prefix = slot?.prefix ?? "";
	const suffix = slot?.suffix ?? "";
	const label = slot?.label ?? "";
	const appearance = slot?.appearance ?? {};

	const patchSlot = (recipe: (draft: Record<string, unknown>) => void) =>
		onUpdateData((draft) => {
			const current = (draft[slotKey] as Record<string, unknown> | undefined) ?? {
				variant,
				appearance: {},
			};
			draft[slotKey] = current;
			recipe(current);
		});

	return (
		<div className="space-y-2 rounded-md border border-border bg-background p-2.5">
			<div className="text-xs font-medium text-foreground">{slotKey === "digit1" ? "主数字" : "副数字"}</div>
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs text-muted-foreground">变体</span>
				<Select
					value={variant}
					onValueChange={(next) =>
						patchSlot((draft) => {
							const value = String(next ?? "current");
							draft.variant = isVariantKey(value) ? value : "current";
						})
					}
				>
					<SelectTrigger aria-label="数字变体" className="h-7 w-32 text-xs">
						<SelectValue>{VARIANT_META[variant]?.label ?? variant}</SelectValue>
					</SelectTrigger>
					<SelectContent alignItemWithTrigger={false} align="start">
						{VARIANT_OPTIONS.map((option) => (
							<SelectItem key={option.value} value={option.value}>
								{option.label}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
			</div>
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs text-muted-foreground">标签</span>
				<Input
					value={label}
					placeholder={VARIANT_META[variant]?.label ?? ""}
					onChange={(event) =>
						patchSlot((draft) => {
							draft.label = event.target.value;
						})
					}
					className="h-7 w-32 text-xs"
				/>
			</div>
			<div className="grid grid-cols-2 gap-2">
				<div className="space-y-1">
					<span className="block text-xs text-muted-foreground">前缀</span>
					<Input
						aria-label="前缀"
						value={prefix}
						placeholder="如 ¥"
						onChange={(event) =>
							patchSlot((draft) => {
								draft.prefix = event.target.value;
							})
						}
						className="h-7 text-xs"
					/>
				</div>
				<div className="space-y-1">
					<span className="block text-xs text-muted-foreground">后缀</span>
					<Input
						aria-label="后缀"
						value={suffix}
						placeholder="如 %"
						onChange={(event) =>
							patchSlot((draft) => {
								draft.suffix = event.target.value;
							})
						}
						className="h-7 text-xs"
					/>
				</div>
			</div>
			<TextAppearanceBar
				value={appearance}
				onChange={(recipe) =>
					patchSlot((draft) => {
						if (!draft.appearance) draft.appearance = {};
						recipe(draft.appearance as TextAppearance);
					})
				}
			/>
		</div>
	);
}

export function DigitConfig({
	component,
	onUpdateData,
	metrics,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
}) {
	const data = component.data as DigitData;
	return (
		<>
			<PropsSection icon={Binary} title="数据配置">
				<MetricSelectField
					metrics={metrics}
					value={data.metricId}
					onChange={(metricId) =>
						onUpdateData((draft) => {
							draft.metricId = metricId;
						})
					}
				/>
				<div className="space-y-1">
					<span className="block text-xs text-muted-foreground">描述</span>
					<Input
						value={data.description ?? ""}
						placeholder="指标卡下方说明 (可选)"
						onChange={(event) =>
							onUpdateData((draft) => {
								draft.description = event.target.value;
							})
						}
						className="h-7 text-xs"
					/>
				</div>
			</PropsSection>
			<PropsSection icon={Clock} title="时间">
				<p className="text-[11px] leading-relaxed text-muted-foreground">自定义查询时间窗口，不设则跟随全局时间搜索</p>
				<CustomTimeRangeSwitch
					value={data.fixedTimeRange}
					onChange={(range: TimeRange | undefined) =>
						onUpdateData((draft) => {
							draft.fixedTimeRange = range;
						})
					}
				/>
			</PropsSection>
			<PropsSection icon={Palette} title="数字槽位">
				<SlotEditor slotKey="digit1" slot={data.digit1} onUpdateData={onUpdateData} />
				<SlotEditor slotKey="digit2" slot={data.digit2} onUpdateData={onUpdateData} />
			</PropsSection>
			{!data.metricId ? (
				<p className="rounded-md border border-dashed border-border px-2 py-2 text-center text-[11px] text-muted-foreground">
					绑定指标后显示更多配置
				</p>
			) : null}
		</>
	);
}
