import { RotateCcw } from "lucide-react";
import type { ReactNode } from "react";
import { useRef, useState } from "react";

import { ActionIconButton } from "#/components/ui/action-button";
import { Card } from "#/components/ui/card";
import { Tag } from "#/components/ui/tag";
import { cn } from "#/lib/utils";

export type TipLine = { color?: string; label: string; value: string };

export type TipData = {
	x: number;
	y: number;
	title: string;
	lines: TipLine[];
	below: boolean;
};

export type ChartTipController = ReturnType<typeof useChartTip>;

export function useChartTip() {
	const [tip, setTip] = useState<TipData | null>(null);
	const ref = useRef<HTMLDivElement | null>(null);

	function show(event: { clientX: number; clientY: number }, title: string, lines: TipLine[]) {
		const rect = ref.current?.getBoundingClientRect();
		if (!rect) return;
		const x = event.clientX - rect.left;
		const y = event.clientY - rect.top;
		setTip({
			x: Math.min(Math.max(x, 82), Math.max(82, rect.width - 82)),
			y,
			title,
			lines,
			below: y < 76,
		});
	}

	return { tip, ref, show, hide: () => setTip(null) };
}

export function ChartTip({ tip }: { tip: TipData | null }) {
	if (!tip) return null;
	return (
		<div
			className="pointer-events-none absolute z-20 min-w-36 max-w-64 rounded-md border border-border bg-popover px-2.5 py-2 text-xs text-popover-foreground shadow-raise-2"
			style={{
				left: tip.x,
				top: tip.y,
				transform: tip.below ? "translate(-50%, 12px)" : "translate(-50%, calc(-100% - 10px))",
			}}
		>
			<div className="mb-1 font-medium text-foreground">{tip.title}</div>
			<div className="space-y-1">
				{tip.lines.map((line) => (
					<div key={line.label} className="flex items-center justify-between gap-4">
						<span className="flex items-center gap-1.5 whitespace-nowrap text-muted-foreground">
							{line.color ? (
								<span className="size-1.5 shrink-0 rounded-full" style={{ backgroundColor: line.color }} />
							) : null}
							{line.label}
						</span>
						<span className="font-medium text-foreground tabular-nums">{line.value}</span>
					</div>
				))}
			</div>
		</div>
	);
}

export function ChartCard({
	title,
	subtitle,
	code,
	source,
	onReplay,
	className,
	children,
}: {
	title: string;
	subtitle: string;
	code: string;
	source: string;
	onReplay: () => void;
	className?: string;
	children: ReactNode;
}) {
	return (
		<Card className={cn("flex min-w-0 flex-col gap-3 rounded-card border-border bg-card p-4", className)}>
			<div className="flex items-start justify-between gap-3">
				<div className="min-w-0 space-y-1">
					<h2 className="font-heading text-[15px] leading-snug font-semibold tracking-[-0.01em] text-foreground text-balance">
						{title}
					</h2>
					<p className="text-xs leading-relaxed text-muted-foreground text-pretty">{subtitle}</p>
				</div>
				<div className="flex shrink-0 items-center gap-1.5">
					<Tag variant="outline" className="px-2 text-xs font-medium tracking-wider text-muted-foreground">
						{code}
					</Tag>
					<ActionIconButton label="重播动画" onClick={onReplay}>
						<RotateCcw className="size-3.5" />
					</ActionIconButton>
				</div>
			</div>
			<div className="lf-chart min-h-0 flex-1">{children}</div>
			<div className="border-t border-border pt-2 text-xs font-medium tracking-[0.08em] text-muted-foreground">
				{source}
			</div>
		</Card>
	);
}

export function ChartHint({
	hint,
	selected,
	onClear,
}: {
	hint: string;
	selected?: string | null;
	onClear?: () => void;
}) {
	return (
		<div className="mt-2 flex min-h-5 flex-wrap items-center justify-between gap-x-3 gap-y-1 text-xs text-muted-foreground">
			<span>{selected ? `已锁定：${selected}` : hint}</span>
			{selected && onClear ? (
				<button type="button" className="text-primary hover:underline" onClick={onClear}>
					取消锁定
				</button>
			) : null}
		</div>
	);
}

export function LegendToggle({
	label,
	color,
	active,
	count,
	onClick,
}: {
	label: string;
	color: string;
	active: boolean;
	count?: string;
	onClick: () => void;
}) {
	return (
		<button
			type="button"
			aria-pressed={active}
			onClick={onClick}
			className={cn(
				"inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-xs transition-colors",
				active
					? "border-border bg-secondary/70 text-foreground"
					: "border-transparent text-muted-foreground hover:bg-secondary/60 hover:text-foreground",
			)}
		>
			<span className="size-2 rounded-full" style={{ backgroundColor: color, opacity: active ? 1 : 0.35 }} />
			{label}
			{count ? <span className="text-muted-foreground tabular-nums">{count}</span> : null}
		</button>
	);
}
