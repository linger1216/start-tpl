import { useMutation } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { TableLoadingShell } from "#/components/modules/shared/table-kit";
import { Alert } from "#/components/ui/alert";
import { Button } from "#/components/ui/button";
import { DatePicker } from "#/components/ui/date-picker";
import { DetailRow } from "#/components/ui/detail-row";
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
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "#/components/ui/table";
import { biApi, type MetricRow, type PreviewResult, type PreviewRow, type TimeRange } from "#/lib/api/bi";
import { toApiError } from "#/lib/api/error";
import { formatLocalDate } from "#/lib/time";

const metricNumberFormatter = new Intl.NumberFormat("zh-CN", { maximumFractionDigits: 2 });

/** 指标查询结果里的数值格:空值显示 `—`,其余保留最多两位小数并带千分位。 */
export function formatMetricNumber(value: number | null | undefined): string {
	if (value === null || value === undefined || Number.isNaN(value)) return "—";
	return metricNumberFormatter.format(value);
}

/** 比率格(同比 / 环比 / 占比):后端返回 0.111 这类小数,展示成百分比;同比 / 环比带符号。 */
export function formatMetricRatio(value: number | null | undefined, options?: { signed?: boolean }): string {
	if (value === null || value === undefined || Number.isNaN(value)) return "—";
	const percent = value * 100;
	const text = `${Math.abs(percent).toFixed(1)}%`;
	if (percent === 0) return text;
	const sign = percent > 0 ? (options?.signed ? "+" : "") : "-";
	return `${sign}${text}`;
}

/** 未配置默认时间范围时的兜底查询区间:本月 1 号到今天(本地日期)。 */
export function defaultMetricTimeRange(): TimeRange {
	const today = new Date();
	const monthStart = new Date(today.getFullYear(), today.getMonth(), 1);
	return { startTime: formatLocalDate(monthStart), endTime: formatLocalDate(today) };
}

function PreviewTotalRow({ row }: { row: PreviewRow }) {
	return (
		<TableRow className="bg-secondary/50 font-medium hover:bg-secondary/50">
			<TableCell className="max-w-64 truncate" title={row.group || "合计"}>
				{row.group || "合计"}
			</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricNumber(row.current)}</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricNumber(row.ly)}</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricNumber(row.lp)}</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricRatio(row.yoy, { signed: true })}</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricRatio(row.mom, { signed: true })}</TableCell>
			<TableCell className="text-right tabular-nums">{formatMetricRatio(row.share)}</TableCell>
		</TableRow>
	);
}

/**
 * 指标查询结果表 —— 列表「预览」与编辑器「实时预览」共用同一张表:
 * 分组 + 本期 / 去年同期 / 上期 + 同比 / 环比 / 占比,合计行按后端合计策略展示。
 */
export function MetricPreviewTable({
	result,
	busy = false,
	error,
	emptyHint = "所选时间范围内没有查询到数据。",
}: {
	result: PreviewResult | null;
	busy?: boolean;
	error?: string | null;
	/** 还没触发过查询时的引导文案(编辑器首次打开 / 列表预览尚未返回) */
	emptyHint?: string;
}) {
	if (error) {
		return (
			<Alert variant="danger" title="预览失败">
				{error}
				<span className="mt-1 block text-xs text-muted-foreground">
					请检查数据源连通性、主表与字段名、时间范围后重试。
				</span>
			</Alert>
		);
	}

	return (
		<div className="space-y-2">
			{result ? (
				<div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
					<span className="tabular-nums">
						时间范围 {result.meta.startTime} 至 {result.meta.endTime}
					</span>
					<span className="tabular-nums">{result.rows.length} 个分组</span>
				</div>
			) : null}
			<TableLoadingShell busy={busy} showSkeleton={!result} minHeight={180} label="查询中…">
				<Table>
					<TableHeader>
						<TableRow>
							<TableHead scope="col">分组</TableHead>
							<TableHead scope="col" className="text-right">
								本期
							</TableHead>
							<TableHead scope="col" className="text-right">
								去年同期
							</TableHead>
							<TableHead scope="col" className="text-right">
								上期
							</TableHead>
							<TableHead scope="col" className="text-right">
								同比
							</TableHead>
							<TableHead scope="col" className="text-right">
								环比
							</TableHead>
							<TableHead scope="col" className="text-right">
								占比
							</TableHead>
						</TableRow>
					</TableHeader>
					<TableBody>
						{!result || result.rows.length === 0 ? (
							<TableRow>
								<TableCell colSpan={7} className="h-20 text-center text-muted-foreground">
									{result ? emptyHint : "点「预览」后在此查看查询结果。"}
								</TableCell>
							</TableRow>
						) : (
							<>
								{result.rows.map((row) => (
									<TableRow key={row.group}>
										<TableCell className="max-w-64 truncate" title={row.group || "（空分组）"}>
											{row.group || "（空分组）"}
										</TableCell>
										<TableCell className="text-right tabular-nums">{formatMetricNumber(row.current)}</TableCell>
										<TableCell className="text-right tabular-nums">{formatMetricNumber(row.ly)}</TableCell>
										<TableCell className="text-right tabular-nums">{formatMetricNumber(row.lp)}</TableCell>
										<TableCell className="text-right tabular-nums">
											{formatMetricRatio(row.yoy, { signed: true })}
										</TableCell>
										<TableCell className="text-right tabular-nums">
											{formatMetricRatio(row.mom, { signed: true })}
										</TableCell>
										<TableCell className="text-right tabular-nums">{formatMetricRatio(row.share)}</TableCell>
									</TableRow>
								))}
								<PreviewTotalRow row={result.total} />
							</>
						)}
					</TableBody>
				</Table>
			</TableLoadingShell>
		</div>
	);
}

function MetricPreviewDialogBody({
	metric,
	open,
	onOpenChange,
}: {
	metric: MetricRow;
	open: boolean;
	onOpenChange: (next: boolean) => void;
}) {
	const initialRangeRef = useRef<TimeRange>(metric.config.defaultTimeRange ?? defaultMetricTimeRange());
	const [startTime, setStartTime] = useState(initialRangeRef.current.startTime);
	const [endTime, setEndTime] = useState(initialRangeRef.current.endTime);
	const [rangeError, setRangeError] = useState<string | null>(null);
	const requestedMetricRef = useRef<string | null>(null);
	const queryMutation = useMutation(biApi.metrics.query.mutationOptions());

	// biome-ignore lint/correctness/useExhaustiveDependencies: 打开某条指标的预览时按默认时间范围查询一次
	useEffect(() => {
		if (requestedMetricRef.current === metric.id) return;
		requestedMetricRef.current = metric.id;
		queryMutation.mutate({ id: metric.id, query: { timeRange: initialRangeRef.current } });
	}, [metric.id]);

	function runMetricQuery() {
		if (queryMutation.isPending) return;
		const start = startTime.trim();
		const end = endTime.trim();
		if (!start || !end) {
			setRangeError("请选择开始与结束日期");
			return;
		}
		if (start > end) {
			setRangeError("开始日期不能晚于结束日期");
			return;
		}
		setRangeError(null);
		queryMutation.mutate({ id: metric.id, query: { timeRange: { startTime: start, endTime: end } } });
	}

	const queryError = queryMutation.isError ? toApiError(queryMutation.error).message : null;

	return (
		<Dialog
			open={open}
			onOpenChange={(next) => {
				if (!next) onOpenChange(false);
			}}
		>
			<DialogContent className={`${DIALOG_FIT} sm:max-w-3xl`}>
				<DialogHeader className="shrink-0">
					<DialogTitle className="text-balance">预览指标 · {metric.name}</DialogTitle>
					<DialogDescription>
						{metric.description || "按已保存的指标配置查询所选时间范围的数据，不改动指标本身。"}
					</DialogDescription>
				</DialogHeader>

				<DialogBody className="flex flex-col gap-3 pr-1">
					<DetailRow label="时间范围" align="start" hint="按本地日期查询;去年同期与上一周期由后端按区间自动平移。">
						<div className="flex flex-wrap items-center gap-2">
							<DatePicker
								aria-label="预览开始日期"
								value={startTime}
								onChange={(next) => {
									setStartTime(next);
									setRangeError(null);
								}}
								placeholder="开始日期"
								className="w-40"
							/>
							<span aria-hidden="true" className="text-xs text-muted-foreground">
								至
							</span>
							<DatePicker
								aria-label="预览结束日期"
								value={endTime}
								onChange={(next) => {
									setEndTime(next);
									setRangeError(null);
								}}
								placeholder="结束日期"
								className="w-40"
							/>
							<Button type="button" size="sm" loading={queryMutation.isPending} onClick={runMetricQuery}>
								查询
							</Button>
						</div>
						{rangeError ? (
							<p role="alert" className="mt-1 text-xs text-danger-fg">
								{rangeError}
							</p>
						) : null}
					</DetailRow>

					<MetricPreviewTable result={queryMutation.data ?? null} busy={queryMutation.isPending} error={queryError} />
				</DialogBody>

				<DialogFooter>
					<Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
						关闭
					</Button>
				</DialogFooter>
			</DialogContent>
		</Dialog>
	);
}

/** 列表页「预览」弹窗:按指标已保存配置查询,并允许改时间范围重新查询。 */
export function BiMetricPreviewDialog({
	metric,
	open,
	onOpenChange,
}: {
	metric: MetricRow | null;
	open: boolean;
	onOpenChange: (next: boolean) => void;
}) {
	if (!metric) return null;
	return <MetricPreviewDialogBody key={metric.id} metric={metric} open={open} onOpenChange={onOpenChange} />;
}
