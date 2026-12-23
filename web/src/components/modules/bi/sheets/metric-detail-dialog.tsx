import { useQuery } from "@tanstack/react-query";
import { Button } from "#/components/ui/button";
import {
	DIALOG_FIT,
	Dialog,
	DialogBody,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { biApi, type TimeRange } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { MetricPreviewTable } from "../metrics/preview";
import { SHEET_VARIANT_META } from "../shared/model";
import type { SheetMetricVariant } from "./model";
import { displaySheetRowKey } from "./sheet-view";

export function MetricDetailDialog({
	open,
	onOpenChange,
	metricId,
	metricName,
	groupValue,
	variant,
	timeRange,
}: {
	open: boolean;
	onOpenChange: (open: boolean) => void;
	metricId: string;
	metricName?: string;
	groupValue: string;
	variant: SheetMetricVariant;
	timeRange?: TimeRange;
}) {
	const query = useQuery({
		...biApi.metrics.query.queryOptions({
			id: metricId,
			query: {
				...(timeRange ? { timeRange } : {}),
				...(groupValue ? { groupValue } : {}),
			},
		}),
		enabled: open && Boolean(metricId),
	});
	const error = query.isError ? toApiError(query.error).message : null;
	const variantLabel = SHEET_VARIANT_META[variant]?.label ?? variant;

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!next) onOpenChange(false);
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle>{metricName ? `分组明细 · ${metricName}` : "分组明细"}</DialogTitle>
					<DialogDescription>
						分组「{displaySheetRowKey(groupValue)}」· 当前列变体 {variantLabel}
						{timeRange ? ` · ${timeRange.startTime} 至 ${timeRange.endTime}` : ""}
					</DialogDescription>
				</DialogHeader>
				<DialogBody className="pr-1">
					<MetricPreviewTable result={query.data ?? null} busy={query.isPending} error={error} />
				</DialogBody>
				<DialogFooter>
					<Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
						关闭
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}
