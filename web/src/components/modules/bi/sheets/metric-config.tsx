import { useMemo, useState } from "react";

import { ActionButton } from "#/components/ui/action-button";
import { Input } from "#/components/ui/input";
import { SearchSelect, type SearchSelectOption } from "#/components/ui/search-select";
import type { DataSourceRow, MetricRow, SheetColumnConfig } from "#/lib/api/bi";
import { ColumnVariantChips } from "./column-variant-chips";
import { CustomTimeRangeSwitch } from "./custom-time-range";
import { readColumnFormat, readMetricData } from "./model";

export function MetricConfig({
	column,
	metrics,
	dataSources,
	onChange,
	onBeforeMetricChange,
}: {
	column: SheetColumnConfig;
	metrics: MetricRow[];
	dataSources: DataSourceRow[];
	onChange: (recipe: (draft: SheetColumnConfig) => void) => void;
	onBeforeMetricChange?: (metric: MetricRow) => Promise<boolean>;
}) {
	const metricData = column.mode === "metric" ? readMetricData(column.data) : { id: "", variant: "current" as const };
	const metricId = metricData.id;
	const format = readColumnFormat(column.format) ?? {};
	const [switching, setSwitching] = useState(false);

	const dataSourceNames = useMemo(() => new Map(dataSources.map((source) => [source.id, source.name])), [dataSources]);

	const metricOptions = useMemo<SearchSelectOption[]>(() => {
		const options = metrics.map((metric) => {
			const sourceName = dataSourceNames.get(metric.config.dataSourceId) ?? "未知数据源";
			const tableName = metric.config.mainTableName || "未填主表";
			return {
				value: metric.id,
				label: `${metric.name} · ${sourceName} / ${tableName}`,
			};
		});
		if (metricId && !options.some((option) => option.value === metricId)) {
			options.unshift({ value: metricId, label: `未知指标（${metricId.slice(0, 8)}…）` });
		}
		return options;
	}, [metrics, dataSourceNames, metricId]);

	const selectedMetric = metrics.find((metric) => metric.id === metricId);
	const groups = selectedMetric?.config.groups ?? [];

	async function changeMetric(nextId: string) {
		if (!nextId) {
			onChange((draft) => {
				if (draft.mode === "metric") draft.data = { id: "", variant: metricData.variant };
			});
			return;
		}
		if (nextId === metricId) return;
		const metric = metrics.find((item) => item.id === nextId);
		if (!metric) return;
		if (onBeforeMetricChange) {
			setSwitching(true);
			try {
				const ok = await onBeforeMetricChange(metric);
				if (!ok) return;
			} finally {
				setSwitching(false);
			}
		}
		onChange((draft) => {
			if (draft.mode !== "metric") return;
			draft.data = { id: nextId, variant: metricData.variant };
			if (!draft.label.trim() || draft.label === "新列") draft.label = metric.name;
		});
	}

	function patchFormat(patch: { prefix?: string; suffix?: string }) {
		onChange((draft) => {
			const current = readColumnFormat(draft.format) ?? {};
			const next = { ...current, ...patch };
			draft.format = next.prefix || next.suffix ? next : undefined;
		});
	}

	return (
		<div className="space-y-3">
			<div className="space-y-1.5">
				<div className="flex items-center justify-between">
					<span className="text-xs text-muted-foreground">绑定指标</span>
					{metricId ? (
						<ActionButton
							onClick={() => {
								void changeMetric("");
							}}
						>
							清除
						</ActionButton>
					) : null}
				</div>
				<SearchSelect
					label="绑定指标"
					value={metricId || undefined}
					onValueChange={(next) => {
						void changeMetric(next);
					}}
					options={metricOptions}
					placeholder={switching ? "检查兼容性…" : "选择指标"}
					emptyText={metrics.length === 0 ? "还没有可用指标" : "无匹配指标"}
					loading={switching}
					disabled={switching}
				/>
				{selectedMetric ? (
					<>
						<p className="truncate text-xs text-muted-foreground">
							{dataSourceNames.get(selectedMetric.config.dataSourceId) ?? "未知数据源"} ·{" "}
							<span className="font-mono">{selectedMetric.config.mainTableName || "未填主表"}</span>
						</p>
						{groups.length > 0 ? (
							<div className="flex flex-wrap gap-1 pt-0.5">
								{groups.map((group) => (
									<span
										key={`${group.field}-${group.groupMappingId}`}
										className="rounded-md bg-hue-blue-soft px-1.5 py-0.5 font-mono text-[11px] text-hue-blue-fg"
									>
										{group.field}
										{group.groupMappingId ? "（映射）" : ""}
									</span>
								))}
							</div>
						) : null}
					</>
				) : (
					<p className="text-xs text-muted-foreground">未绑定指标时预览会跳过该列。</p>
				)}
			</div>

			<div className="space-y-1.5">
				<span className="block text-xs text-muted-foreground">变体</span>
				<ColumnVariantChips
					value={metricData.variant}
					onChange={(variant) =>
						onChange((draft) => {
							if (draft.mode === "metric") draft.data = { id: metricId, variant };
						})
					}
				/>
			</div>

			<div className="space-y-1.5">
				<span className="block text-xs text-muted-foreground">格式</span>
				<div className="grid grid-cols-2 gap-2">
					<div className="space-y-1">
						<span className="block text-[11px] text-muted-foreground">前缀</span>
						<Input
							value={format.prefix ?? ""}
							placeholder="如 ¥"
							maxLength={8}
							onChange={(event) => patchFormat({ prefix: event.target.value })}
							onClick={(event) => event.stopPropagation()}
							className="h-8 text-xs"
						/>
					</div>
					<div className="space-y-1">
						<span className="block text-[11px] text-muted-foreground">后缀</span>
						<Input
							value={format.suffix ?? ""}
							placeholder="如 %、元"
							maxLength={8}
							onChange={(event) => patchFormat({ suffix: event.target.value })}
							onClick={(event) => event.stopPropagation()}
							className="h-8 text-xs"
						/>
					</div>
				</div>
			</div>

			<div className="space-y-1.5">
				<span className="block text-xs text-muted-foreground">列级时间范围</span>
				<CustomTimeRangeSwitch
					value={column.searchTime}
					onChange={(range) =>
						onChange((draft) => {
							draft.searchTime = range;
						})
					}
					followLabel="使用全局时间"
					customLabel="固定日期"
				/>
			</div>
		</div>
	);
}
