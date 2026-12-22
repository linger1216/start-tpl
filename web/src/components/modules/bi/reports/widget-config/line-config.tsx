import { Clock, LineChart, Palette } from "lucide-react";

import { Checkbox } from "#/components/ui/checkbox";
import type { MetricRow, TimeRange } from "#/lib/api/bi";
import { CustomTimeRangeSwitch } from "../../sheets/custom-time-range";
import { type LineData, type ReportComponent, VARIANT_OPTIONS } from "../model";
import { LegendBottomField, MetricSelectField, PropsSection, SwitchRow } from "./shared";

export function XAxisFields({
	appearance,
	onChange,
}: {
	appearance: Record<string, unknown>;
	onChange: (key: string, value: unknown) => void;
}) {
	const showAll = Boolean(appearance.showAllXLabel);
	return (
		<div className="space-y-2">
			<SwitchRow
				label="显示全部 X 轴标签"
				checked={showAll}
				onCheckedChange={(next) => onChange("showAllXLabel", next || undefined)}
			/>
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs text-foreground">X 轴标签旋转</span>
				<input
					type="number"
					aria-label="X 轴标签旋转角度"
					min={-90}
					max={90}
					value={typeof appearance.xRotate === "number" ? appearance.xRotate : 0}
					onChange={(event) => {
						const raw = event.target.value.trim();
						if (raw === "") {
							onChange("xRotate", undefined);
							return;
						}
						const value = Math.max(-90, Math.min(90, Math.round(Number(raw) || 0)));
						onChange("xRotate", value === 0 ? undefined : value);
					}}
					className="h-7 w-16 rounded-md border border-input bg-card px-2 text-xs tabular-nums"
				/>
			</div>
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs text-foreground">标签间隔</span>
				<input
					type="number"
					aria-label="X 轴标签间隔"
					min={0}
					max={50}
					disabled={showAll}
					placeholder="自动"
					value={typeof appearance.xInterval === "number" ? appearance.xInterval : ""}
					onChange={(event) => {
						const raw = event.target.value.trim();
						if (raw === "") {
							onChange("xInterval", undefined);
							return;
						}
						onChange("xInterval", Math.max(0, Math.min(50, Math.round(Number(raw) || 0))));
					}}
					className="h-7 w-16 rounded-md border border-input bg-card px-2 text-xs tabular-nums disabled:opacity-50"
				/>
			</div>
		</div>
	);
}

export function LineConfig({
	component,
	onUpdateData,
	metrics,
}: {
	component: ReportComponent;
	onUpdateData: (recipe: (draft: Record<string, unknown>) => void) => void;
	metrics: MetricRow[];
}) {
	const data = component.data as LineData;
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
			<PropsSection icon={LineChart} title="数据配置">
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
					X 轴: 自动绑定指标的分组字段
				</p>
				<div className="space-y-1.5">
					<span className="block text-xs text-muted-foreground">Y 轴: 值变体（可多选）</span>
					<div className="flex flex-wrap gap-x-3 gap-y-1.5">
						{VARIANT_OPTIONS.map((option) => {
							const checked = variants.includes(option.value);
							const toggle = () =>
								onUpdateData((draft) => {
									const current = Array.isArray(draft.variants) ? (draft.variants as string[]) : [];
									const next = checked
										? current.filter((item) => item !== option.value)
										: VARIANT_OPTIONS.map((item) => item.value).filter(
												(key) => key === option.value || current.includes(key),
											);
									draft.variants = next;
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
					label="面积填充"
					checked={Boolean(appearance.showArea)}
					onCheckedChange={(next) => setAppearanceField("showArea", next || undefined)}
				/>
				<SwitchRow
					label="平滑曲线"
					checked={Boolean(appearance.smooth)}
					onCheckedChange={(next) => setAppearanceField("smooth", next || undefined)}
				/>
				<XAxisFields appearance={appearance} onChange={setAppearanceField} />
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
