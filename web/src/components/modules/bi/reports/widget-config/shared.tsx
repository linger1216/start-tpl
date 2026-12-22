import { ChevronRight } from "lucide-react";
import { useState } from "react";

import { Button } from "#/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "#/components/ui/collapsible";
import { InputNumber } from "#/components/ui/input-number";
import { SearchSelect } from "#/components/ui/search-select";
import { Switch } from "#/components/ui/switch";
import type { MetricRow } from "#/lib/api/bi";
import { cn } from "#/lib/utils";

export function PropsSection({
	icon: Icon,
	title,
	children,
	defaultOpen = true,
}: {
	icon: React.ComponentType<{ className?: string }>;
	title: string;
	children: React.ReactNode;
	defaultOpen?: boolean;
}) {
	const [open, setOpen] = useState(defaultOpen);
	return (
		<Collapsible open={open} onOpenChange={setOpen} className="rounded-lg border border-border bg-card">
			<CollapsibleTrigger className="flex w-full items-center gap-1.5 rounded-lg px-3 py-2 text-left text-xs font-medium text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary">
				<ChevronRight
					className={cn("size-3.5 transition-transform duration-200 ease-brand", open && "rotate-90")}
					aria-hidden="true"
				/>
				<Icon className="size-3.5" aria-hidden="true" />
				{title}
			</CollapsibleTrigger>
			<CollapsibleContent>
				<div className="space-y-2.5 border-t border-border p-3">{children}</div>
			</CollapsibleContent>
		</Collapsible>
	);
}

export function MetricSelectField({
	label = "绑定指标",
	metrics,
	value,
	onChange,
	placeholder = "选择指标",
	disabled,
}: {
	label?: string;
	metrics: MetricRow[];
	value: string | undefined;
	onChange: (metricId: string) => void;
	placeholder?: string;
	disabled?: boolean;
}) {
	const options = metrics.map((metric) => ({ value: metric.id, label: metric.name }));
	const selected = value ? metrics.find((metric) => metric.id === value) : undefined;
	return (
		<div className="space-y-1">
			<span className="block text-xs text-muted-foreground">{label}</span>
			<div className="flex items-center gap-1.5">
				<div className="min-w-0 flex-1">
					<SearchSelect
						label={label}
						value={value || undefined}
						onValueChange={(next) => onChange(next)}
						options={options}
						placeholder={value && !selected ? "指标已失效" : placeholder}
						emptyText={metrics.length === 0 ? "还没有可用指标" : "无匹配指标"}
						disabled={disabled}
					/>
				</div>
				{value ? (
					<Button type="button" size="xs" variant="ghost" aria-label="清除绑定指标" onClick={() => onChange("")}>
						清除
					</Button>
				) : null}
			</div>
		</div>
	);
}

export function SwitchRow({
	label,
	checked,
	onCheckedChange,
	disabled,
}: {
	label: string;
	checked: boolean;
	onCheckedChange: (value: boolean) => void;
	disabled?: boolean;
}) {
	return (
		<div className="flex items-center justify-between gap-2">
			<span className="text-xs text-foreground">{label}</span>
			<Switch aria-label={label} checked={checked} disabled={disabled} onCheckedChange={onCheckedChange} />
		</div>
	);
}

export function LegendBottomField({
	value,
	onChange,
}: {
	value: number | undefined;
	onChange: (value: number | undefined) => void;
}) {
	return (
		<div className="flex items-center justify-between gap-2">
			<span className="text-xs text-foreground">图例距底</span>
			<div className="flex items-center gap-1">
				<InputNumber
					value={value ?? 0}
					min={0}
					max={160}
					onChange={(next) => onChange(next === 0 ? undefined : next)}
					className="w-16"
				/>
				<span className="text-xs text-muted-foreground">px</span>
			</div>
		</div>
	);
}
