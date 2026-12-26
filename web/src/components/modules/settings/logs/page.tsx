import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { CircleCheck, CircleX, ScrollText } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { SettingsLogsDetail } from "#/components/modules/settings/logs/detail";
import { LOG_EXCEL_COLUMNS, logExcelRows } from "#/components/modules/settings/logs/excel";
import { type LogRow, logColumns } from "#/components/modules/settings/logs/table";
import { ColumnToggle } from "#/components/modules/shared/column-toggle";
import { ExcelExportButton } from "#/components/modules/shared/excel-actions";
import { LedgerCard } from "#/components/modules/shared/ledger-card";
import { LedgerToolbar } from "#/components/modules/shared/ledger-toolbar";
import { StatCards, type StatItem } from "#/components/modules/shared/stat-cards";
import { Input } from "#/components/ui/input";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonCards } from "#/components/ui/skeleton";
import { useLedgerTable } from "#/hooks/use-ledger-table";
import { usePageSize } from "#/hooks/use-para-prefs";
import { useTRPC } from "#/lib/api/trpc-compat";

const STATUS_OPTIONS = [
	{ value: "all", label: "全部结果", icon: <ScrollText /> },
	{ value: "1", label: "成功", icon: <CircleCheck /> },
	{ value: "0", label: "失败", icon: <CircleX /> },
] as const;

/** 审计日志（只读台账）—— 服务端筛选 + 分页。 */
export function SettingsLogsPage() {
	const trpc = useTRPC();
	const defaultPageSize = usePageSize();
	const [keyword, setKeyword] = useState("");
	const [status, setStatus] = useState<(typeof STATUS_OPTIONS)[number]["value"]>("all");
	const [startTime, setStartTime] = useState("");
	const [endTime, setEndTime] = useState("");
	const [pagination, setPagination] = useState({ pageIndex: 0, pageSize: defaultPageSize });
	const [viewing, setViewing] = useState<LogRow | null>(null);

	const listQuery = useQuery({
		...trpc.log.list.queryOptions({
			keyword: keyword.trim() || undefined,
			status: status === "all" ? undefined : Number(status),
			startTime: startTime || undefined,
			endTime: endTime ? `${endTime} 23:59:59` : undefined,
			page: pagination.pageIndex + 1,
			pageSize: pagination.pageSize,
		}),
		placeholderData: keepPreviousData,
	});
	useEffect(() => {
		if (!listQuery.data || listQuery.isPlaceholderData) return;
		setPagination((current) => {
			const lastPage = Math.max(0, Math.ceil(listQuery.data.total / current.pageSize) - 1);
			return current.pageIndex > lastPage ? { ...current, pageIndex: lastPage } : current;
		});
	}, [listQuery.data, listQuery.isPlaceholderData]);

	const rows = useMemo<LogRow[]>(() => listQuery.data?.rows ?? [], [listQuery.data]);
	const filtered = rows;
	const columns = useMemo(() => logColumns({ onView: setViewing }), []);
	const excelRows = useMemo(() => logExcelRows(filtered), [filtered]);
	const { table, persistColumns, persistColumnSizing } = useLedgerTable({
		columns,
		data: filtered,
		getRowId: (row) => row.id,
		prefKey: "settings.logs",
		manualPagination: true,
		rowCount: listQuery.data?.total ?? 0,
		state: { pagination },
		onPaginationChange: setPagination,
	});

	const stats: StatItem[] = useMemo(
		() => [
			{
				key: "loaded",
				label: "匹配记录",
				value: listQuery.data?.total ?? 0,
				description: "按当前筛选条件统计",
				Icon: ScrollText,
				tone: "bg-hue-blue-soft text-hue-blue-fg",
				unit: "条",
			},
			{
				key: "ok",
				label: "本页成功",
				value: rows.filter((row) => row.status === 1).length,
				description: "调用正常返回",
				Icon: CircleCheck,
				tone: "bg-hue-teal-soft text-hue-teal-fg",
				unit: "条",
			},
			{
				key: "failed",
				label: "本页失败",
				value: rows.filter((row) => row.status === 0).length,
				description: "含权限拒绝与业务报错",
				Icon: CircleX,
				tone: "bg-secondary text-foreground",
				unit: "条",
			},
		],
		[rows, listQuery.data?.total],
	);

	const resetPage = () => table.setPageIndex(0);

	return (
		<PageFrame>
			<PageHeader
				title="审计日志"
				description="审计日志只读台账：支持关键字、结果、时间范围的服务端筛选与分页，详情可查看修改前/后 diff。"
				actions={
					<div className="flex flex-wrap items-center gap-2">
						<RefreshButton busy={listQuery.isFetching} onClick={() => void listQuery.refetch()} />
					</div>
				}
			/>

			{listQuery.isPending ? <SkeletonCards count={4} /> : <StatCards items={stats} />}

			<LedgerToolbar
				search={keyword}
				onSearchChange={(value) => {
					setKeyword(value);
					resetPage();
				}}
				searchPlaceholder="搜索动作 / 路径 / 目标 / 操作人 / 追踪号…"
				actions={
					<>
						<Select
							items={STATUS_OPTIONS}
							value={status}
							onValueChange={(value) => {
								setStatus(value as typeof status);
								resetPage();
							}}
						>
							<SelectTrigger size="sm" className="w-28" aria-label="按结果筛选">
								<SelectValue />
							</SelectTrigger>
							<SelectContent>
								{STATUS_OPTIONS.map((item) => (
									<SelectItem key={item.value} value={item.value}>
										{item.label}
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<Input
							type="date"
							aria-label="开始日期"
							value={startTime}
							onChange={(event) => {
								setStartTime(event.target.value);
								resetPage();
							}}
							className="h-8 w-32 text-xs"
						/>
						<Input
							type="date"
							aria-label="结束日期"
							value={endTime}
							onChange={(event) => {
								setEndTime(event.target.value);
								resetPage();
							}}
							className="h-8 w-32 text-xs"
						/>
						<ColumnToggle table={table} onPersist={persistColumns} />
						<ExcelExportButton columns={LOG_EXCEL_COLUMNS} rows={excelRows} fileName="审计日志" />
					</>
				}
			/>

			<LedgerCard
				title="操作记录"
				Icon={ScrollText}
				count={listQuery.data?.total ?? filtered.length}
				total={listQuery.data?.total ?? 0}
				busy={listQuery.isFetching}
				showSkeleton={listQuery.isPending}
				emptyText={listQuery.isError ? "读取失败,请重试" : "没有符合条件的审计记录"}
				table={table}
				onColumnSizingChange={persistColumnSizing}
			/>

			<SettingsLogsDetail
				row={viewing}
				open={viewing !== null}
				onOpenChange={(next) => {
					if (!next) setViewing(null);
				}}
			/>
		</PageFrame>
	);
}
