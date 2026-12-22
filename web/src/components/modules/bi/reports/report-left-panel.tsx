import type { LucideIcon } from "lucide-react";
import { BarChart3, CreditCard, Heading, LineChart, PieChart, Table2, Type } from "lucide-react";

import { cn } from "#/lib/utils";
import { type ComponentType, WIDGET_DESCRIPTIONS, WIDGET_LABELS } from "./model";

const WIDGET_TYPES: Array<{ type: ComponentType; Icon: LucideIcon }> = [
	{ type: "title", Icon: Heading },
	{ type: "text", Icon: Type },
	{ type: "line", Icon: LineChart },
	{ type: "bar", Icon: BarChart3 },
	{ type: "pie", Icon: PieChart },
	{ type: "digit", Icon: CreditCard },
	{ type: "sheet", Icon: Table2 },
];

export const REPORT_COMPONENT_DRAG_MIME = "application/x-report-component";

export function ReportLeftPanel({
	onAdd,
	disabled = false,
}: {
	onAdd: (type: ComponentType) => void;
	disabled?: boolean;
}) {
	return (
		<div className="flex h-full min-h-0 flex-col">
			<div className="border-b border-border p-4">
				<h3 className="font-heading text-sm font-semibold text-foreground">组件库</h3>
				<p className="mt-1 text-xs leading-relaxed text-muted-foreground">点击添加到画布，或拖拽到画布指定位置</p>
			</div>
			<div className="min-h-0 flex-1 overflow-y-auto p-3">
				<div className="space-y-2">
					{WIDGET_TYPES.map(({ type, Icon }) => (
						<button
							key={type}
							type="button"
							disabled={disabled}
							draggable={!disabled}
							aria-label={`添加${WIDGET_LABELS[type]}`}
							onClick={() => onAdd(type)}
							onDragStart={(event) => {
								if (disabled) return;
								event.dataTransfer.setData(REPORT_COMPONENT_DRAG_MIME, type);
								event.dataTransfer.effectAllowed = "copy";
							}}
							className={cn(
								"flex w-full items-center gap-3 rounded-md border border-border bg-card p-3 text-left transition-[border-color,box-shadow] duration-150 ease-brand focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
								disabled
									? "cursor-not-allowed opacity-50"
									: "cursor-grab hover:border-primary/45 hover:shadow-raise-1 active:cursor-grabbing",
							)}
						>
							<span className="grid size-8 shrink-0 place-items-center rounded-md bg-hue-blue-soft text-hue-blue-fg">
								<Icon className="size-4" aria-hidden="true" />
							</span>
							<span className="min-w-0">
								<span className="block text-sm font-medium text-foreground">{WIDGET_LABELS[type]}</span>
								<span className="mt-0.5 block text-xs leading-snug text-muted-foreground">
									{WIDGET_DESCRIPTIONS[type]}
								</span>
							</span>
						</button>
					))}
				</div>
				<p className="mt-3 rounded-md border border-dashed border-border px-2 py-2 text-center text-[11px] leading-relaxed text-muted-foreground">
					点击或拖拽添加 · 画布内可移动缩放
				</p>
			</div>
		</div>
	);
}
