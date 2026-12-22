import { Clock, Palette, PieChart } from "lucide-react";

import { Checkbox } from "#/components/ui/checkbox";
import type { MetricRow, TimeRange } from "#/lib/api/bi";
import { CustomTimeRangeSwitch } from "../../sheets/custom-time-range";
import { type PieData, type ReportComponent, VARIANT_OPTIONS } from "../model";
import { LegendBottomField, MetricSelectField, PropsSection, SwitchRow } from "./shared";

export function PieConfig({
	component,
	onUpdateData,
	metrics,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
}) {
	const data = component.data as PieData;
	const appearance = (data.appearance ?? {}) as Record<string, unknown>;
	const variants = data.variants ?? [];
	const setAppearanceField = (key: string, value: unknown) =>
		onUpdateData((draft) => {
			const next = { ...((draft.appearance as Record<string, unknown> | undefined) ?? {}) };
			if (value === undefined) delete next[key];
			else next[key] = value;
			draft.appearance = next;
		});
	return (
		<>
			<PropsSection icon={PieChart} title="数据配置">
				<MetricSelectField
					metrics={metrics}
					value={data.metricId}
					onChange={(metricId) =>
						onUpdateData((draft) => {
							draft.metricId = metricId;
							draft.variants = metricId ? ["current"] : [];
						})
					}
				/>
				<p className="rounded-md border border-dashed border-border px-2 py-1.5 text-[11px] leading-relaxed text-muted-foreground">
					X 轴 / 扇区: 自动绑定指标的分组字段
				</p>
				<div className="space-y-1.5">
					<span className="block text-xs text-muted-foreground">Y 轴: 值变体（可多选，预览取首个）</span>
					<div className="flex flex-wrap gap-x-3 gap-y-1.5">
						{VARIANT_OPTIONS.map((option) => {
							const checked = variants.includes(option.value);
							const toggle = () =>
								onUpdateData((draft) => {
									const current = Array.isArray(draft.variants) ? (draft.variants as string[]) : [];
									draft.variants = checked
										? current.filter((item) => item !== option.value)
										: VARIANT_OPTIONS.map((item) => item.value).filter(
												(key) => key === option.value || current.includes(key),
											);
								});
							return (
								<div key={option.value} className="flex items-center gap-1.5">
									<Checkbox aria-label={`选择${option.label}`} checked={checked} onCheckedChange={toggle} />
									<button
										type="button"
										tabIndex={-1}
										onClick={toggle}
										className="text-xs text-foreground transition-colors duration-150 ease-brand hover:text-primary"
									>
										{option.label}
									</button>
								</div>
							);
						})}
					</div>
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
			<PropsSection icon={Palette} title="外观">
				<SwitchRow
					label="玫瑰图"
					checked={Boolean(appearance.roseType)}
					onCheckedChange={(next) => setAppearanceField("roseType", next || undefined)}
				/>
				<SwitchRow
					label="显示百分比"
					checked={Boolean(appearance.percent)}
					onCheckedChange={(next) => setAppearanceField("percent", next || undefined)}
				/>
				<LegendBottomField
					value={typeof appearance.legendBottom === "number" ? appearance.legendBottom : undefined}
					onChange={(next) => setAppearanceField("legendBottom", next)}
				/>
			</PropsSection>
			{!data.metricId ? (
				<p className="rounded-md border border-dashed border-border px-2 py-2 text-center text-[11px] text-muted-foreground">
					绑定指标后显示更多配置
				</p>
			) : null}
		</>
	);
}
