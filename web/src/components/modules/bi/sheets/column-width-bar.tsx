import { InputNumber } from "#/components/ui/input-number";
import { Slider } from "#/components/ui/slider";
import { Switch } from "#/components/ui/switch";
import { MAX_COLUMN_WIDTH, MIN_COLUMN_WIDTH } from "../shared/model";
import { DEFAULT_COLUMN_WIDTH } from "./model";

export function ColumnWidthBar({
	width,
	onChange,
	defaultWidth = DEFAULT_COLUMN_WIDTH,
	label = "列宽",
}: {
	width?: number;
	onChange: (width: number | undefined) => void;
	defaultWidth?: number;
	label?: string;
}) {
	const autoWidth = width == null;
	const current = width ?? defaultWidth;
	return (
		<div className="flex flex-wrap items-center gap-x-1.5 gap-y-1.5 rounded-md border border-border bg-background p-2">
			<span className="w-7 shrink-0 text-xs text-muted-foreground">{label}</span>
			<Slider
				aria-label="列宽"
				min={80}
				max={MAX_COLUMN_WIDTH}
				step={10}
				value={current}
				disabled={autoWidth}
				onValueChange={(next: number | readonly number[]) => {
					const value = typeof next === "number" ? next : Number(next[0]);
					if (Number.isFinite(value)) onChange(Math.max(MIN_COLUMN_WIDTH, Math.min(MAX_COLUMN_WIDTH, value)));
				}}
				className="min-w-[96px] flex-1"
			/>
			<div className="ml-auto flex shrink-0 items-center gap-1.5">
				<InputNumber
					value={current}
					min={MIN_COLUMN_WIDTH}
					max={MAX_COLUMN_WIDTH}
					disabled={autoWidth}
					onChange={onChange}
					className="w-14"
				/>
				<span className="shrink-0 text-xs text-muted-foreground tabular-nums">px</span>
				<Switch
					aria-label="自动列宽"
					title="开启后按内容自动调整列宽"
					label="自动"
					className="gap-1"
					checked={autoWidth}
					onCheckedChange={(auto) => onChange(auto ? undefined : defaultWidth)}
				/>
			</div>
		</div>
	);
}
