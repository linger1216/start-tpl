import { useQuery } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useState } from "react";

import { Button } from "#/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "#/components/ui/popover";
import { biApi } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";

const FIELD_SAMPLE_LIMIT = 20;

/**
 * 字段样例值浮层:按当前数据源 / 表 / 字段调 `/bi/data-sources/{id}/field-values`,
 * 展示前若干个高频值及出现次数,帮用户确认分组字段里都有哪些原始取值。
 */
export function FieldSamplePopover({
	dataSourceId,
	tableName,
	field,
	disabled = false,
}: {
	dataSourceId: string;
	tableName: string;
	field: string;
	disabled?: boolean;
}) {
	const [open, setOpen] = useState(false);
	const fieldName = field.trim();
	const enabled = Boolean(dataSourceId && tableName && fieldName && !disabled);
	const query = useQuery({
		...biApi.dataSources.fieldValues.queryOptions({
			id: dataSourceId,
			tableName,
			field: fieldName,
			limit: FIELD_SAMPLE_LIMIT,
		}),
		enabled: enabled && open,
	});
	const values = query.data?.values ?? [];

	return (
		<Popover
			open={open}
			onOpenChange={(next) => {
				if (next && !enabled) return;
				setOpen(next);
			}}
		>
			<PopoverTrigger
				disabled={!enabled}
				render={
					<Button
						type="button"
						variant="ghost"
						size="xs"
						className="shrink-0 px-2 text-xs"
						aria-label={fieldName ? `查看字段 ${fieldName} 的样例值` : "查看字段样例值"}
						title={enabled ? "查看该字段的样例值" : "先选择数据源、主表与分组字段"}
					/>
				}
			>
				样例
			</PopoverTrigger>
			<PopoverContent align="end" className="w-72 p-0">
				<div className="border-b border-border px-3 py-2">
					<p className="text-xs font-medium text-foreground">字段样例值</p>
					<p className="truncate font-mono text-xs text-muted-foreground" title={fieldName || undefined}>
						{fieldName || "未选择字段"}
					</p>
				</div>
				{!enabled ? (
					<p className="px-3 py-4 text-xs leading-relaxed text-muted-foreground">先选择数据源、主表与分组字段。</p>
				) : query.isPending ? (
					<div className="flex items-center justify-center gap-2 py-5 text-xs text-muted-foreground">
						<Loader2 aria-hidden="true" className="size-3.5 animate-spin" />
						读取样例值…
					</div>
				) : query.isError ? (
					<p role="alert" className="px-3 py-3 text-xs leading-relaxed text-danger-fg">
						{toApiError(query.error).message}
					</p>
				) : values.length === 0 ? (
					<p className="px-3 py-4 text-xs leading-relaxed text-muted-foreground">该字段没有可用的非空值。</p>
				) : (
					<>
						<div className="max-h-60 space-y-1 overflow-y-auto p-2">
							{values.map((item) => (
								<div
									key={item.value}
									className="flex items-center justify-between gap-2 rounded-md bg-muted/50 px-2 py-1 text-xs"
								>
									<span className="min-w-0 truncate font-mono text-foreground" title={item.value}>
										{item.value}
									</span>
									<span className="shrink-0 tabular-nums text-muted-foreground">{item.count}</span>
								</div>
							))}
						</div>
						{query.data?.truncated ? (
							<p className="border-t border-border px-3 py-1.5 text-xs text-muted-foreground">
								仅展示前 {values.length} 个高频值。
							</p>
						) : null}
					</>
				)}
			</PopoverContent>
		</Popover>
	);
}
