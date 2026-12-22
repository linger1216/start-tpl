import { DateRangePicker } from "#/components/ui/date-range-picker";
import type { TimeRange } from "#/lib/api/bi";
import { formatLocalDate } from "#/lib/time";
import { cn } from "#/lib/utils";

export function CustomTimeRangeSwitch({
	value,
	onChange,
	followLabel = "跟随用户时间",
	customLabel = "固定时间",
}: {
	value: TimeRange | undefined;
	onChange: (range: TimeRange | undefined) => void;
	followLabel?: string;
	customLabel?: string;
}) {
	const enabled = Boolean(value);
	return (
		<div className="space-y-2">
			<div className="flex gap-1">
				<button
					type="button"
					aria-pressed={!enabled}
					onClick={() => onChange(undefined)}
					className={cn(
						"flex-1 rounded-md border px-2 py-1 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
						!enabled
							? "border-primary bg-primary/10 font-semibold text-primary"
							: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
					)}
				>
					{followLabel}
				</button>
				<button
					type="button"
					aria-pressed={enabled}
					onClick={() => {
						if (enabled) return;
						const today = formatLocalDate(new Date());
						onChange({ startTime: today, endTime: today });
					}}
					className={cn(
						"flex-1 rounded-md border px-2 py-1 text-xs transition-colors duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
						enabled
							? "border-primary bg-primary/10 font-semibold text-primary"
							: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
					)}
				>
					{customLabel}
				</button>
			</div>
			{value ? (
				<DateRangePicker
					value={{ from: value.startTime, to: value.endTime }}
					onChange={(next) => {
						if (!next.from || !next.to) {
							onChange(undefined);
							return;
						}
						onChange({ startTime: next.from, endTime: next.to });
					}}
					placeholder="选择固定时间范围"
					className="h-8 text-xs"
				/>
			) : null}
		</div>
	);
}
