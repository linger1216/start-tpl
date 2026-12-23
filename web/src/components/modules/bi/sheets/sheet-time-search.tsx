import { useEffect, useMemo, useState } from "react";
import { Button } from "#/components/ui/button";
import { DateRangePicker } from "#/components/ui/date-range-picker";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import type { TimeRange } from "#/lib/api/bi";
import { formatLocalDate } from "#/lib/time";
import { defaultBiTimeRange as defaultSheetTimeRange } from "../shared/model";

type PresetKey = "custom" | "7d" | "30d" | "month" | "quarter";

const PRESET_OPTIONS: Array<{ value: PresetKey; label: string }> = [
	{ value: "7d", label: "最近 7 天" },
	{ value: "30d", label: "最近 30 天" },
	{ value: "month", label: "本月" },
	{ value: "quarter", label: "本季度" },
	{ value: "custom", label: "自定义" },
];

function resolvePresetRange(key: Exclude<PresetKey, "custom">): TimeRange {
	const today = new Date();
	const end = formatLocalDate(today);
	const start = new Date(today);
	if (key === "7d") start.setDate(start.getDate() - 6);
	else if (key === "30d") start.setDate(start.getDate() - 29);
	else if (key === "month") start.setDate(1);
	else start.setMonth(Math.floor(start.getMonth() / 3) * 3, 1);
	return { startTime: formatLocalDate(start), endTime: end };
}

function matchPreset(range: TimeRange): PresetKey {
	for (const option of PRESET_OPTIONS) {
		if (option.value === "custom") continue;
		const preset = resolvePresetRange(option.value);
		if (preset.startTime === range.startTime && preset.endTime === range.endTime) return option.value;
	}
	return "custom";
}

export function SheetTimeSearch({
	value,
	onSearch,
	className,
}: {
	value?: TimeRange;
	onSearch: (value: TimeRange) => void;
	className?: string;
}) {
	const [draft, setDraft] = useState<TimeRange>(() => value ?? defaultSheetTimeRange());

	useEffect(() => {
		if (value) setDraft(value);
	}, [value]);

	const preset = useMemo(() => matchPreset(draft), [draft]);
	const invalid = !draft.startTime || !draft.endTime || draft.startTime > draft.endTime;

	function applyPreset(next: string) {
		if (next === "custom") return;
		setDraft(resolvePresetRange(next as Exclude<PresetKey, "custom">));
	}

	return (
		<form
			className={className ?? "flex min-w-0 flex-wrap items-center gap-2"}
			onSubmit={(event) => {
				event.preventDefault();
				if (invalid) return;
				onSearch({ startTime: draft.startTime, endTime: draft.endTime });
			}}
		>
			<DateRangePicker
				value={{ from: draft.startTime, to: draft.endTime }}
				onChange={(next) =>
					setDraft({
						startTime: next.from ?? "",
						endTime: next.to ?? "",
					})
				}
				placeholder="选择时间范围"
				className="h-8 w-52 text-xs"
			/>
			<Select value={preset} onValueChange={(next) => applyPreset(String(next ?? "custom"))}>
				<SelectTrigger aria-label="时间范围预设" className="h-8 w-24 min-w-0 text-xs min-[1400px]:w-28">
					<SelectValue>{PRESET_OPTIONS.find((option) => option.value === preset)?.label ?? "自定义"}</SelectValue>
				</SelectTrigger>
				<SelectContent alignItemWithTrigger={false} align="start">
					{PRESET_OPTIONS.map((option) => (
						<SelectItem key={option.value} value={option.value}>
							{option.label}
						</SelectItem>
					))}
				</SelectContent>
			</Select>
			<Button type="submit" size="sm" className="h-8" disabled={invalid}>
				应用
			</Button>
			{invalid ? (
				<span role="alert" className="text-xs text-danger-fg">
					开始日期不能晚于结束日期
				</span>
			) : null}
		</form>
	);
}
