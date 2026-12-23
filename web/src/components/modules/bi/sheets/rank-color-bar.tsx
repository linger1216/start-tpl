import { ArrowLeftRight, ArrowUpDown } from "lucide-react";
import { InputNumber } from "#/components/ui/input-number";
import { Switch } from "#/components/ui/switch";
import { type ColumnRankColor, type ColumnRankConfig, DEFAULT_RANK_ASC, DEFAULT_RANK_DESC } from "../shared/model";

function RankRow({
	label,
	value,
	onChange,
}: {
	label: string;
	value: ColumnRankColor;
	onChange: (patch: Partial<ColumnRankColor>) => void;
}) {
	return (
		<div className="flex items-center gap-1.5 rounded-md border border-border bg-background p-2">
			<span className="inline-flex shrink-0 items-center gap-1 rounded-md bg-hue-blue-soft px-1.5 py-0.5 text-[11px] font-medium text-hue-blue-fg">
				<ArrowUpDown className="size-3" aria-hidden="true" />
				{label}
			</span>
			<span className="shrink-0 text-[11px] text-muted-foreground">前</span>
			<InputNumber
				value={value.topN}
				min={1}
				max={99}
				onChange={(topN) => onChange({ topN })}
				className="h-6 w-11 px-1"
			/>
			<span className="shrink-0 text-[11px] text-muted-foreground">名</span>
			<button
				type="button"
				title="交换底色与文字色"
				aria-label={`${label}交换底色与文字色`}
				onClick={() => onChange({ bgColor: value.textColor, textColor: value.bgColor })}
				className="inline-flex size-6 shrink-0 items-center justify-center rounded-md border border-border text-muted-foreground transition-colors hover:border-primary/45 hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
			>
				<ArrowLeftRight className="size-3" aria-hidden="true" />
			</button>
			<div className="ml-auto flex shrink-0 items-center gap-1">
				<input
					type="color"
					aria-label={`${label}底色`}
					title="底色"
					value={value.bgColor ?? "#22c55e"}
					onChange={(event) => onChange({ bgColor: event.target.value })}
					className="size-6 cursor-pointer rounded border border-border bg-background p-0.5"
				/>
				<input
					type="color"
					aria-label={`${label}文字色`}
					title="文字色"
					value={value.textColor ?? "#ffffff"}
					onChange={(event) => onChange({ textColor: event.target.value })}
					className="size-6 cursor-pointer rounded border border-border bg-background p-0.5"
				/>
			</div>
		</div>
	);
}

export function RankColorBar({
	value,
	onChange,
	label = "TopN 配色",
}: {
	value?: ColumnRankConfig;
	onChange: (value: ColumnRankConfig | undefined) => void;
	label?: string;
}) {
	const enabled = Boolean(value);
	const asc = value?.asc ?? DEFAULT_RANK_ASC;
	const desc = value?.desc ?? DEFAULT_RANK_DESC;

	const toggle = (on: boolean) => {
		onChange(on ? { desc: { ...DEFAULT_RANK_DESC }, asc: { ...DEFAULT_RANK_ASC } } : undefined);
	};

	const flip = () => {
		if (!value) return;
		const currentAsc = value.asc ?? DEFAULT_RANK_ASC;
		const currentDesc = value.desc ?? DEFAULT_RANK_DESC;
		onChange({
			asc: {
				topN: currentAsc.topN,
				bgColor: currentDesc.bgColor,
				textColor: currentDesc.textColor,
			},
			desc: {
				topN: currentDesc.topN,
				bgColor: currentAsc.bgColor,
				textColor: currentAsc.textColor,
			},
		});
	};

	const patch = (direction: "asc" | "desc", key: Partial<ColumnRankColor>) => {
		const base = direction === "asc" ? asc : desc;
		onChange({ ...value, [direction]: { ...base, ...key } });
	};

	return (
		<div className="space-y-2">
			<div className="flex items-center justify-between rounded-md border border-border bg-background p-2">
				<span className="text-xs text-muted-foreground">{label}</span>
				<div className="flex items-center gap-2">
					{enabled ? (
						<button
							type="button"
							title="翻转升降序配色"
							aria-label="翻转升降序配色"
							onClick={flip}
							className="inline-flex size-6 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
						>
							<ArrowLeftRight className="size-3.5" aria-hidden="true" />
						</button>
					) : null}
					<Switch aria-label={label} checked={enabled} onCheckedChange={toggle} />
				</div>
			</div>
			{enabled ? (
				<>
					<RankRow label="升序" value={asc} onChange={(key) => patch("asc", key)} />
					<RankRow label="降序" value={desc} onChange={(key) => patch("desc", key)} />
				</>
			) : null}
		</div>
	);
}
