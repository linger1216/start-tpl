import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
	ArrowRight,
	Check,
	CheckCircle2,
	CircleDashed,
	Clock3,
	Database,
	FileSpreadsheet,
	Globe,
	Loader2,
	MoreHorizontal,
	RefreshCw,
	Upload,
	XCircle,
} from "lucide-react";
import { useState, useSyncExternalStore } from "react";
import { toast } from "sonner";
import { ActionIconButton } from "#/components/ui/action-button";
import { DetailRow } from "#/components/ui/detail-row";
import { Skeleton, SkeletonList } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { type DataSource, dataApi, type SourceType, type SyncSchedule } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";
import { RawImportDialog } from "./raw-import-dialog";
import { DataResourcePage, DataStatus } from "./resource-page";
import { HEADER_LABELS, SCHEDULE_LABELS, SourceEditor } from "./source-editor";
import { SourceSyncDialog } from "./source-sync";
import { SYNC_STATUS_LABELS, SyncStatusTag, syncRunSummary, TRIGGER_LABELS } from "./sync-run-list";

const TYPE_LABELS: Record<SourceType, string> = {
	excel: "Excel 工作表",
	http: "接口",
	database: "数据库表",
};

/** 数据源健康标签:定时检查后写入,未检查显示「未检测」。 */
function SourceHealthTag({ status }: { status?: string }) {
	const label = status === "healthy" ? "健康" : status === "unhealthy" ? "不健康" : "未检测";
	const toneClass =
		status === "healthy"
			? "border-transparent bg-success-soft text-success-fg"
			: status === "unhealthy"
				? "border-transparent bg-destructive/10 text-destructive"
				: "text-muted-foreground";
	return (
		<Tag variant="outline" className={`px-1.5 text-xs ${toneClass}`}>
			{label}
		</Tag>
	);
}

/**
 * 数据源详情(只读)。
 *
 * 结构是「**怎么读 → 读哪些列**」:上面说清读法(Excel 位置 / 接口地址 / 库表连接),
 * 下面把有效列摊成一张表 —— 业务键与来源字段**并排对照**才对得上「这一列从哪来、写进哪个
 * JSON 字段」。旧版把每列拆成两行 DetailRow(键一行、表头一行),列一多就分不清谁配谁。
 */
function SourceDetails({ record }: { record: DataSource }) {
	const fields = record.config.fields;
	const type = record.sourceType;
	const headerLabel = HEADER_LABELS[type];
	const [syncOpen, setSyncOpen] = useState(false);
	const recentRuns = useQuery({ ...dataApi.syncRuns.list.queryOptions(record.id, 1, 3) });
	const recent = recentRuns.data?.rows ?? [];
	return (
		<>
			<div>
				<DetailRow label="对接方式">
					<Tag variant="outline" className="text-xs">
						{TYPE_LABELS[type] ?? type}
					</Tag>
				</DetailRow>
				<DetailRow label="共享范围">{record.share === 1 ? "已共享" : "私有"}</DetailRow>
				{type !== "excel" ? (
					<DetailRow label="健康状态">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
							<SourceHealthTag status={record.healthStatus} />
							{record.healthCheckedAt ? (
								<span className="text-muted-foreground">最近检查 {formatLocalMinute(record.healthCheckedAt)}</span>
							) : (
								<span className="text-muted-foreground">尚未检查</span>
							)}
						</span>
					</DetailRow>
				) : null}
				{type !== "excel" && record.healthError ? <DetailRow label="检查失败">{record.healthError}</DetailRow> : null}
				{type === "excel" ? (
					<DetailRow label="读取位置">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<Tag variant="outline" className="font-mono text-xs">
								{record.config.excel?.sheet}
							</Tag>
							<span className="text-xs text-muted-foreground">
								表头第 {record.config.excel?.headerRow} 行 · 数据从第 {record.config.excel?.dataStartRow} 行起
							</span>
						</span>
					</DetailRow>
				) : null}
				{type === "http" && record.config.http ? (
					<DetailRow label="接口">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<Tag variant="outline" className="text-xs">
								{record.config.http.method || "GET"}
							</Tag>
							<span className="wrap-break-word font-mono text-xs">{record.config.http.url}</span>
							{record.config.http.rowsPath ? (
								<span className="text-xs text-muted-foreground">数据路径 {record.config.http.rowsPath}</span>
							) : null}
						</span>
					</DetailRow>
				) : null}
				{type === "database" && record.config.database ? (
					<DetailRow label="数据库">
						<span className="flex flex-wrap items-center gap-x-2 gap-y-1">
							<span className="font-mono text-xs">
								{record.config.database.user}@{record.config.database.host}:{record.config.database.port}/
								{record.config.database.name}
							</span>
							<Tag variant="outline" className="font-mono text-xs">
								{record.config.database.table}
							</Tag>
						</span>
					</DetailRow>
				) : null}
				{type !== "excel" ? (
					<DetailRow label="增量同步">
						<WindowSummary record={record} />
					</DetailRow>
				) : null}
				<SourceSetupSteps source={record} />
				<DetailRow label="同步">
					<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
						<Tag variant="outline" className="text-xs">
							{SCHEDULE_LABELS[type === "excel" ? "manual" : (record.config.schedule?.mode ?? "manual")]}
						</Tag>
						<span className="text-muted-foreground">
							{type === "excel" ? (
								"由人工导入工作簿，不参与定时同步"
							) : record.status !== 1 ? (
								"已停用，不再定时同步"
							) : record.nextSyncAt ? (
								<span className="flex flex-wrap items-center gap-1">
									下次 {formatLocalMinute(record.nextSyncAt)}
									<SyncCountdown at={record.nextSyncAt} />
								</span>
							) : (
								"仅手动或推送触发"
							)}
						</span>
						{record.lastSyncStatus ? <SyncStatusTag status={record.lastSyncStatus} /> : null}
						{record.lastSyncedAt ? (
							<span className="text-muted-foreground">最近 {formatLocalMinute(record.lastSyncedAt)}</span>
						) : (
							<span className="text-muted-foreground">还没有同步过</span>
						)}
					</span>
				</DetailRow>
				{record.lastSyncError ? <DetailRow label="同步失败">{record.lastSyncError}</DetailRow> : null}
				<DetailRow label="同步记录">
					{recentRuns.isPending ? (
						<SkeletonList rows={3} avatar={false} />
					) : (
						<div className="grid gap-1">
							<div className="flex items-center justify-between gap-2">
								<span className="text-xs text-muted-foreground">最近 {recent.length} 条</span>
								<div className="flex items-center gap-2">
									{type === "excel" ? <SourceImportButton source={record} /> : null}
									<ActionIconButton label="更多同步记录" onClick={() => setSyncOpen(true)}>
										<MoreHorizontal className="size-3.5" />
									</ActionIconButton>
								</div>
							</div>
							{recent.length ? (
								<div className="flex flex-wrap items-center gap-1.5 text-xs">
									{recent.map((run) => (
										<span
											key={run.id}
											className="inline-flex max-w-full items-center gap-1.5 whitespace-nowrap rounded px-1.5 py-0.5"
											title={`${TRIGGER_LABELS[run.triggerKind] ?? run.triggerKind} · ${syncRunSummary(run)}`}
										>
											<SyncStatusTag status={run.runStatus} />
											<span className="text-muted-foreground tabular-nums">
												{run.runStatus === "running"
													? `${run.processedRows.toLocaleString()} / ${run.fetchedRows.toLocaleString()}`
													: run.runStatus === "pending"
														? "排队中"
														: run.startedAt
															? formatLocalMinute(run.startedAt)
															: "—"}
											</span>
										</span>
									))}
								</div>
							) : (
								<span className="text-xs text-muted-foreground">还没有同步记录</span>
							)}
						</div>
					)}
				</DetailRow>
			</div>
			<SourceSyncDialog
				open={syncOpen}
				sourceId={record.id}
				sourceName={record.name}
				excel={type === "excel"}
				onClose={() => setSyncOpen(false)}
			/>
			<DetailRow label={`有效列（${fields.length} ${headerLabel}）`}>
				<div className="flex flex-wrap gap-1">
					{fields.map(({ key, label }) => (
						<Tag key={key} variant="outline" className="max-w-full" title={key}>
							<span className="max-w-56 truncate">{label || key}</span>
						</Tag>
					))}
				</div>
			</DetailRow>
		</>
	);
}

/** 增量同步的一句话摘要:没配窗口就是全量重灌,接口源再补一句首次同步起点。 */
function WindowSummary({ record }: { record: DataSource }) {
	const config = record.sourceType === "http" ? record.config.http : record.config.database;
	const minutes = config?.windowMinutes ?? 0;
	const fullStart = record.sourceType === "http" ? record.config.http?.fullStart : "";
	if (!minutes) {
		return (
			<span className="text-xs text-muted-foreground">全量重灌{fullStart ? `，首次同步自 ${fullStart}` : ""}</span>
		);
	}
	return (
		<span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
			<Tag variant="outline" className="text-xs">
				最近 {minutes >= 1440 ? `${Math.round(minutes / 1440)} 天` : `${minutes} 分钟`}
			</Tag>
			<span className="text-muted-foreground">
				时间列 <span className="font-mono">{config?.windowColumn}</span> · 唯一列{" "}
				<span className="font-mono">{config?.keyColumn}</span>
			</span>
			{fullStart ? <span className="text-muted-foreground">首次同步自 {fullStart}</span> : null}
		</span>
	);
}

/** 清单里的倒计时共用一个 1 秒时钟:每行各起一个定时器没必要。 */
let clockNow = Date.now();
let clockTimer: ReturnType<typeof setInterval> | null = null;
const clockListeners = new Set<() => void>();

function subscribeClock(listener: () => void) {
	clockListeners.add(listener);
	if (!clockTimer) {
		clockTimer = setInterval(() => {
			clockNow = Date.now();
			for (const item of clockListeners) item();
		}, 1000);
	}
	return () => {
		clockListeners.delete(listener);
		if (!clockListeners.size && clockTimer) {
			clearInterval(clockTimer);
			clockTimer = null;
		}
	};
}

function useClock(): number {
	return useSyncExternalStore(
		subscribeClock,
		() => clockNow,
		() => clockNow,
	);
}

/** 距下次同步还有多久:超过 1 小时显示时分,否则分秒。 */
function formatCountdown(millis: number): string {
	const total = Math.ceil(millis / 1000);
	const pad = (value: number) => String(value).padStart(2, "0");
	const hours = Math.floor(total / 3600);
	const minutes = Math.floor((total % 3600) / 60);
	const seconds = total % 60;
	return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`;
}

function SyncCountdown({ at }: { at?: string }) {
	const now = useClock();
	if (!at) return <span className="text-xs text-muted-foreground">仅手动或推送</span>;
	const target = new Date(at).getTime();
	if (!Number.isFinite(target)) return <span className="text-xs text-muted-foreground">—</span>;
	const left = target - now;
	if (left <= 0) return <span className="text-xs text-warn-fg">即将同步</span>;
	return (
		<span className="font-mono text-xs tabular-nums" title={`下次 ${formatLocalMinute(at)}`}>
			{formatCountdown(left)}
		</span>
	);
}

/** 取数到建档的四个步骤:已完成绿色,未完成红色。 */
function SourceSetupSteps({ source }: { source: DataSource }) {
	const raw = useQuery(dataApi.rawRecords.list.queryOptions({ sourceId: source.id, page: 1, pageSize: 1 }));
	const pipelines = useQuery(dataApi.pipelines.all.queryOptions({ sourceId: source.id }));
	const mappings = useQuery(dataApi.mappings.all.queryOptions({}));
	const subjectCounts = useQuery(dataApi.subjectCounts.queryOptions());
	const rawRows = raw.data?.total ?? 0;
	const enabledPipelines = (pipelines.data ?? []).filter((row) => row.status === 1);
	const enabledIds = new Set(enabledPipelines.map((row) => row.id));
	const enabledMappings = (mappings.data ?? []).filter((row) => row.status === 1 && enabledIds.has(row.pipelineId));
	const targetTypes = new Set(enabledMappings.map((row) => row.targetSubjectType));
	const subjectCount = (subjectCounts.data ?? [])
		.filter((row) => targetTypes.has(row.type))
		.reduce((sum, row) => sum + row.total, 0);
	const steps = [
		{ key: "raw", label: "原始数据", done: rawRows > 0, hint: rawRows > 0 ? `${rawRows} 行` : "没有数据" },
		{
			key: "pipeline",
			label: "数据治理",
			done: enabledPipelines.length > 0,
			hint: enabledPipelines.length > 0 ? `${enabledPipelines.length} 个启用` : "未启用",
		},
		{
			key: "mapping",
			label: "数据映射",
			done: enabledMappings.length > 0,
			hint: enabledMappings.length > 0 ? `${enabledMappings.length} 个启用` : "未启用",
		},
		{
			key: "subject",
			label: "主体档案",
			done: subjectCount > 0,
			hint: subjectCount > 0 ? `${subjectCount} 条档案` : "还没有档案",
		},
	];
	const currentIndex = steps.findIndex((step) => !step.done);
	if (raw.isPending || pipelines.isPending || mappings.isPending || subjectCounts.isPending) {
		return (
			<DetailRow label="流程">
				<Skeleton className="h-9 w-full max-w-xl rounded-[10px]" />
			</DetailRow>
		);
	}
	return (
		<DetailRow label="流程">
			<ol className="ux flex flex-wrap items-start gap-x-2 gap-y-3">
				{steps.map((step, index) => {
					const state = step.done ? "done" : index === currentIndex ? "current" : "todo";
					return (
						<li key={step.key} className="flex items-start gap-x-2">
							<span
								data-state={state}
								className={cn(
									"u444-step relative inline-flex items-center gap-1.5 rounded-[10px] px-2.5 py-1 text-sm",
									state === "current"
										? "bg-primary/5 font-semibold text-primary"
										: state === "done"
											? "bg-success-soft text-success-fg"
											: "bg-muted/60 text-muted-foreground",
								)}
								aria-current={state === "current" ? "step" : undefined}
							>
								<span className="u444-dot" aria-hidden="true">
									{state === "done" ? (
										<Check className="size-3" />
									) : state === "current" ? (
										<span className="size-1.5 rounded-full bg-current" />
									) : (
										<span className="size-1.5 rounded-[2px] bg-border" />
									)}
								</span>
								{step.label}
								<span className="text-xs tabular-nums text-muted-foreground">{step.hint}</span>
								<span className="sr-only">
									{state === "done" ? "已完成" : state === "current" ? "当前阶段" : "未开始"}
								</span>
							</span>
							{index < steps.length - 1 ? (
								<ArrowRight className="mt-2 size-3.5 shrink-0 text-border" aria-hidden />
							) : null}
						</li>
					);
				})}
			</ol>
		</DetailRow>
	);
}

const SOURCE_ICONS = { excel: FileSpreadsheet, http: Globe, database: Database } as const;

function sourceEndpoint(record: DataSource): string {
	if (record.sourceType === "excel") {
		const excel = record.config.excel;
		if (!excel) return "Excel 读取位置未配置";
		return `工作表「${excel.sheet || "未设置"}」 · 表头第 ${excel.headerRow ?? "—"} 行 · 数据从第 ${excel.dataStartRow ?? "—"} 行起`;
	}
	if (record.sourceType === "http") {
		const http = record.config.http;
		if (!http) return "接口配置未填写";
		return `${http.method || "GET"} ${http.url || "未配置接口地址"}`;
	}
	const db = record.config.database;
	if (!db) return "数据库连接未配置";
	return `${db.user || "用户"}@${db.host || "主机"}:${db.port || 3306}/${db.name || "库"} · ${db.table || "未选择表"}`;
}

function SyncStateIcon({ status, at }: { status?: string; at?: string }) {
	const label = status ? (SYNC_STATUS_LABELS[status] ?? status) : "未同步";
	const title = at ? `${label} · 最近同步 ${formatLocalMinute(at)}` : label;
	let icon = <CircleDashed className="size-4 text-muted-foreground" aria-hidden />;
	if (status === "success") {
		icon = <CheckCircle2 className="size-4 text-success-fg" aria-hidden />;
	} else if (status === "failed") {
		icon = <XCircle className="size-4 text-destructive" aria-hidden />;
	} else if (status === "running") {
		icon = <Loader2 className="size-4 animate-spin text-primary" aria-hidden />;
	} else if (status === "pending") {
		icon = <Clock3 className="size-4 text-warn-fg" aria-hidden />;
	}
	return (
		<span className="inline-flex items-center align-middle" title={title}>
			{icon}
			<span className="sr-only">{label}</span>
		</span>
	);
}

function ScheduleTag({ mode }: { mode: SyncSchedule["mode"] }) {
	const tone =
		mode === "interval"
			? "border-transparent bg-hue-blue-soft text-hue-blue-fg"
			: mode === "cron"
				? "border-transparent bg-hue-violet-soft text-hue-violet-fg"
				: "text-muted-foreground";
	return (
		<Tag variant="outline" className={`px-1.5 ${tone}`}>
			{SCHEDULE_LABELS[mode] ?? mode}
		</Tag>
	);
}

export function DataSourcesPage({ openId }: { openId?: string }) {
	return (
		<DataResourcePage
			openId={openId}
			title="数据源"
			description="配置数据的对接方式：Excel 工作簿、HTTP 接口或数据库表，并指定要读取的列。"
			Icon={Database}
			permission="data_source"
			resource={dataApi.sources}
			impactTarget="data_source"
			getName={(row) => row.name}
			card={{
				icon: (row) => SOURCE_ICONS[row.sourceType] ?? Database,
				badges: (row) => (
					<>
						<DataStatus value={row.status} />
						<Tag
							variant="outline"
							className={
								row.sourceType === "excel"
									? "border-transparent bg-hue-emerald-soft text-hue-emerald-fg"
									: row.sourceType === "http"
										? "border-transparent bg-hue-violet-soft text-hue-violet-fg"
										: "border-transparent bg-hue-blue-soft text-hue-blue-fg"
							}
						>
							{TYPE_LABELS[row.sourceType] ?? row.sourceType}
						</Tag>
						{row.sourceType !== "excel" ? <SourceHealthTag status={row.healthStatus} /> : null}
					</>
				),
				summary: (row) => sourceEndpoint(row),
				metrics: (row) => [
					{ label: "有效列", value: `${row.config.fields.length} 列` },
					{
						label: "同步计划",
						value: (
							<ScheduleTag mode={row.sourceType === "excel" ? "manual" : (row.config.schedule?.mode ?? "manual")} />
						),
						title: SCHEDULE_LABELS[row.sourceType === "excel" ? "manual" : (row.config.schedule?.mode ?? "manual")],
					},
					{
						label: "最近同步",
						value: <SyncStateIcon status={row.lastSyncStatus} at={row.lastSyncedAt} />,
					},
				],
				footer: (row) => (
					<span className="flex min-w-0 items-center gap-2">
						<span className="shrink-0">{row.share === 1 ? "已共享" : "私有"}</span>
						<span aria-hidden>·</span>
						{row.sourceType === "excel" ? (
							<span className="truncate">人工导入</span>
						) : row.status === 1 ? (
							<SyncCountdown at={row.nextSyncAt} />
						) : (
							<span className="truncate">已停用，不定时同步</span>
						)}
					</span>
				),
			}}
			columns={[
				{
					key: "sourceType",
					label: "对接方式",
					render: (row) => TYPE_LABELS[row.sourceType] ?? row.sourceType,
				},
				{
					key: "health",
					label: "健康状态",
					render: (row) =>
						row.sourceType === "excel" ? (
							<span className="text-xs text-muted-foreground">不检查</span>
						) : (
							<SourceHealthTag status={row.healthStatus} />
						),
				},
				{ key: "fields", label: "有效列", render: (row) => row.config.fields.length },
				{
					key: "nextSync",
					label: "下次同步",
					render: (row) =>
						row.sourceType === "excel" ? (
							<span className="text-xs text-muted-foreground">人工导入</span>
						) : row.status === 1 ? (
							<SyncCountdown at={row.nextSyncAt} />
						) : (
							<span className="text-xs text-muted-foreground">已停用</span>
						),
				},
				{
					key: "sync",
					label: "最近同步",
					render: (row) =>
						row.lastSyncStatus ? (
							<span className="flex items-center gap-1.5">
								<SyncStatusTag status={row.lastSyncStatus} />
								{row.lastSyncedAt ? (
									<span className="text-xs text-muted-foreground">{formatLocalMinute(row.lastSyncedAt)}</span>
								) : null}
							</span>
						) : (
							<span className="text-xs text-muted-foreground">未同步</span>
						),
				},
				{ key: "share", label: "共享", render: (row) => (row.share === 1 ? "已共享" : "私有") },
			]}
			Editor={SourceEditor}
			Details={SourceDetails}
			extraAction={(row) =>
				row.sourceType === "excel" ? (
					<SourceImportButton source={row} />
				) : (
					<SyncNowButton sourceId={row.id} disabled={row.status !== 1} />
				)
			}
		/>
	);
}

/** 行内「立即同步」:入队后由后台 worker 执行，同步原始数据并写入档案。 */
function SyncNowButton({ sourceId, disabled }: { sourceId: string; disabled?: boolean }) {
	const canSync = useHasPerm("sys:data_source:sync");
	const client = useQueryClient();
	const request = useMutation({
		...dataApi.syncRuns.request.mutationOptions(),
		onSuccess: () => {
			toast.success("已加入同步队列");
			void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
			void client.invalidateQueries({ queryKey: ["data-system", "/data-source-syncs"] });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	if (!canSync) return null;
	return (
		<ActionIconButton
			label={request.isPending ? "同步排队中" : "同步数据"}
			disabled={disabled || request.isPending}
			onClick={() => request.mutate(sourceId)}
		>
			{request.isPending ? <Loader2 className="size-3.5 animate-spin" /> : <RefreshCw className="size-3.5" />}
		</ActionIconButton>
	);
}

/** Excel 数据源由人工导入:行内和详情共用同一个导入弹窗。 */
function SourceImportButton({ source }: { source: DataSource }) {
	const client = useQueryClient();
	const canImport = useHasPerm("sys:data_raw:import");
	const [open, setOpen] = useState(false);
	if (!canImport) return null;
	return (
		<>
			<ActionIconButton label={`导入${source.name}`} onClick={() => setOpen(true)}>
				<Upload className="size-3.5" />
			</ActionIconButton>
			{open ? (
				<RawImportDialog
					source={source}
					onClose={() => setOpen(false)}
					onDone={() => {
						void client.invalidateQueries({ queryKey: dataApi.rawRecords.queryKey });
						void client.invalidateQueries({ queryKey: dataApi.sources.queryKey });
					}}
				/>
			) : null}
		</>
	);
}
