import { cn } from "#/lib/utils";
import { SHEET_VARIANT_OPTIONS } from "../shared/model";
import type { SheetMetricVariant } from "./model";

export function ColumnVariantChips({
	value,
	onChange,
}: {
	value: SheetMetricVariant;
	onChange: (variant: SheetMetricVariant) => void;
}) {
	return (
		<div className="flex flex-wrap gap-1.5">
			{SHEET_VARIANT_OPTIONS.map((option) => {
				const active = option.value === value;
				return (
					<button
						key={option.value}
						type="button"
						title={option.description}
						aria-pressed={active}
						onClick={() => onChange(option.value)}
						className={cn(
							"rounded-md border px-2 py-1 text-xs transition-colors duration-150 ease-brand outline-none focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
							active
								? "border-primary bg-primary/10 font-semibold text-primary"
								: "border-border bg-background text-muted-foreground hover:border-primary/45 hover:text-foreground",
						)}
					>
						{option.label}
					</button>
				);
			})}
		</div>
	);
}
