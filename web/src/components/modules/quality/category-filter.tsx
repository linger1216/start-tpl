import { CheckCircle2 } from "lucide-react";

import type { QualityCategoryItem } from "#/lib/api/quality";
import { cn } from "#/lib/utils";

export function QualityCategoryFilter({
	categories,
	value,
	onChange,
}: {
	categories: QualityCategoryItem[];
	value: string | null;
	onChange: (next: string | null) => void;
}) {
	return (
		<>
			<p className="text-xs text-muted-foreground">点击类别筛选，再次点击取消</p>
			<div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
				{categories.map((category) => {
					const selected = value === category.category;
					return (
						<button
							key={category.category}
							type="button"
							aria-pressed={selected}
							aria-label={`筛选类别：${category.name}`}
							onClick={() => onChange(selected ? null : category.category)}
							className={cn(
								"rounded-md border px-3 py-2 text-left text-xs leading-5 transition-[border-color,background-color,box-shadow] duration-[160ms] ease-brand hover:border-border-strong hover:shadow-raise-1",
								selected ? "border-primary bg-primary/5 shadow-raise-1" : "border-border bg-card",
							)}
						>
							<div className="flex items-center justify-between gap-2">
								<span className="flex items-center gap-1.5 text-sm font-medium">
									{selected ? <CheckCircle2 className="size-3.5 text-primary" aria-hidden /> : null}
									{category.name}
								</span>
								<span className="text-muted-foreground">
									测试 {category.inventoryTotal ?? 0} · 检查 {category.total}
								</span>
							</div>
							<p className="mt-1 line-clamp-2 text-muted-foreground">标准：{category.standard}</p>
						</button>
					);
				})}
			</div>
		</>
	);
}
