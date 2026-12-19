import { useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import type { LucideIcon } from "lucide-react";
import { ChevronRight, Database, FolderOpen, GitMerge, Loader2, Play, Table2, Workflow } from "lucide-react";
import { type ReactNode, useEffect, useState } from "react";
import { toast } from "sonner";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { StatCards } from "#/components/modules/shared/stat-cards";
import { ActionIconButton } from "#/components/ui/action-button";
import { Alert } from "#/components/ui/alert";
import { Card } from "#/components/ui/card";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "#/components/ui/select";
import { SkeletonCardGrid, SkeletonCards } from "#/components/ui/skeleton";
import { Tag } from "#/components/ui/tag";
import { useHasPerm } from "#/hooks/use-perms";
import { dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import {
	breakHint,
	buildFlowChains,
	type FlowChain,
	type FlowStage,
	flowStageLabels,
} from "#/lib/data-system/flow-chains";
import { formatLocalMinute } from "#/lib/time";
import { cn } from "#/lib/utils";
import { SyncRunProgress } from "./sync-progress";
import { SyncStatusTag, syncRunSummary } from "./sync-run-list";

const STAGE_ICONS: Record<FlowStage, LucideIcon> = {
	source: Database,
	raw: Table2,
	pipeline: Workflow,
	mapping: GitMerge,
	subject: FolderOpen,
};

/**
 * 数据流程 —— 数据建档的横向传递带。
 *
 * 数据建档本身不产生新内容,只是「读原始行 → 治理 → 映射 → 写档案」这条输送带;
 * 每条链路一行,一眼看出断在哪一段:断点用虚线 + 未配置占位,点节点直达对应页面详情。
 */
export function DataFlowPage({ subjectType = "" }: { subjectType?: string }) {
	const navigate = useNavigate();
	const sources = useQuery(dataApi.sources.all.queryOptions({}));
	const pipelines = useQuery(dataApi.pipelines.all.queryOptions({}));
	const mappings = useQuery(dataApi.mappings.all.queryOptions({}));
	// 只取每类档案的数量,不拉全部档案分页。
	const subjectCounts = useQuery(dataApi.subjectCounts.queryOptions());
	const subjectTypeQuery = useQuery(dataApi.subjectTypes.all.queryOptions());
	const sourceRows = sources.data ?? [];
	const subjectCountMap: Record<string, { count: number; firstId?: string }> = {};
	for (const type of subjectTypeQuery.data ?? []) subjectCountMap[type.type] = { count: 0 };
	for (const row of subjectCounts.data ?? []) {
		subjectCountMap[row.type] = { count: row.total, ...(row.firstId ? { firstId: row.firstId } : {}) };
	}

	// 原始行数只有按数据源查询的接口,所以一个源一次请求(pageSize=1 只取 total)。
	const rawQueries = useQueries({
		queries: sourceRows.map((source) => ({
			...dataApi.rawRecords.list.queryOptions({ sourceId: source.id, page: 1, pageSize: 1 }),
			select: (page: { total: number }) => page.total,
		})),
	});
	const rawCounts = Object.fromEntries(sourceRows.map((source, index) => [source.id, rawQueries[index]?.data ?? 0]));

	// 链路是纯计算,量级是「几十条」,不必为它做记忆化。
	const { chains, stats, subjectTypes } = buildFlowChains({
		sources: sourceRows,
		pipelines: pipelines.data ?? [],
		mappings: mappings.data ?? [],
		subjects: [],
		subjectCounts: subjectCountMap,
		rawCounts,
		filter: { subjectType },
	});
	const selectedType = subjectTypes.find((item) => item.type === subjectType);
	// 类型码(people/house)是程序里的东西,页面上只显示中文类型名。
	const typeLabels = subjectTypeQuery.data ?? [];
	const labelOf = (type: string) => typeLabels.find((item) => item.type === type)?.label || type;

	const errors = Array.from(
		new Set(
			[sources, pipelines, mappings, subjectCounts, subjectTypeQuery, ...rawQueries]
				.filter((query) => query.isError)
				.map((query) => toApiError(query.error).message),
		),
	);
	const busy = [sources, pipelines, mappings, subjectCounts, subjectTypeQuery, ...rawQueries].some(
		(query) => query.isFetching,
	);
	const pending = [sources, pipelines, mappings, subjectCounts, subjectTypeQuery].some((query) => query.isPending);
	const refresh = () => {
		for (const query of [sources, pipelines, mappings, subjectCounts, subjectTypeQuery, ...rawQueries])
			void query.refetch();
	};

	return (
		<PageFrame>
			<PageHeader
				title="数据流程"
				description="数据建档是一条输送带:读原始行 → 数据治理 → 数据映射 → 写入主体档案。每条链路一行,断在哪一段一眼可见,点节点直达对应页面。"
				actions={
					<div className="flex flex-wrap items-center gap-2">
						{/* 按主体类型看链路:只看「人」时,房屋/案件那几条链就收起来。 */}
						<Select
							value={subjectType}
							onValueChange={(next) =>
								void navigate({ to: ".", search: next ? { subjectType: next } : {}, replace: true })
							}
						>
							<SelectTrigger aria-label="按主体类型过滤" className="h-8 w-52" size="sm">
								<SelectValue>
									{selectedType ? `${labelOf(selectedType.type)} · ${selectedType.subjects} 条档案` : "全部主体类型"}
								</SelectValue>
							</SelectTrigger>
							<SelectContent alignItemWithTrigger={false} align="end">
								<SelectItem value="">全部主体类型</SelectItem>
								{subjectTypes.map((item) => (
									<SelectItem key={item.type} value={item.type}>
										{labelOf(item.type)} · {item.subjects} 条档案
									</SelectItem>
								))}
							</SelectContent>
						</Select>
						<RefreshButton busy={busy} onClick={refresh} />
					</div>
				}
			/>
			{errors.length > 0 ? <Alert variant="danger">{errors.join("；")}</Alert> : null}
			{pending ? (
				<SkeletonCards count={5} />
			) : (
				<StatCards
					items={[
						{
							key: "sources",
							label: "数据源",
							value: stats.sources,
							Icon: Database,
							tone: "bg-hue-blue-soft text-hue-blue-fg",
						},
						{
							key: "raw",
							label: "原始数据",
							value: stats.raw,
							Icon: Table2,
							tone: "bg-hue-violet-soft text-hue-violet-fg",
						},
						{
							key: "pipelines",
							label: "数据治理",
							value: stats.pipelines,
							Icon: Workflow,
							tone: "bg-hue-teal-soft text-hue-teal-fg",
						},
						{
							key: "mappings",
							label: "数据映射",
							value: stats.mappings,
							Icon: GitMerge,
							tone: "bg-hue-amber-soft text-hue-amber-fg",
						},
						{
							key: "subjects",
							label: "主体档案",
							value: stats.subjects,
							Icon: FolderOpen,
							tone: "bg-hue-emerald-soft text-hue-emerald-fg",
						},
					]}
				/>
			)}
			{pending ? <SkeletonCardGrid count={3} /> : null}
			{subjectType ? (
				<p className="text-xs text-muted-foreground">
					只看「{labelOf(subjectType)}」：{chains.length} 条链路、{stats.subjects} 条档案。
					{chains.length === 0 ? " 还没有映射写出这类档案 —— 切回「全部主体类型」能看到完整链路。" : ""}
				</p>
			) : null}
			{!pending && errors.length === 0 && sourceRows.length === 0 ? (
				<p className="text-sm text-muted-foreground">
					还没有数据源 —— 先到
					<Link to="/data-system/sources" className="mx-1 text-primary underline-offset-4 hover:underline">
						数据源
					</Link>
					配置一个 Excel 数据源,这条输送带才会开始流动。
				</p>
			) : null}
			{!pending && chains.length > 0 ? (
				<ol className="flex flex-col gap-3">
					{groupChains(chains).map((group) => (
						<li key={group[0].key}>
							<ChainCard group={group} labelOf={labelOf} />
						</li>
					))}
				</ol>
			) : null}
		</PageFrame>
	);
}

const nodeClass =
	"flex min-w-0 flex-col gap-0.5 rounded-md border border-border bg-background px-2.5 py-2 text-left outline-none transition-colors duration-150 ease-brand hover:border-primary focus-visible:ring-[2px] focus-visible:ring-ring/40";

/**
 * 一个数据源 + 一条治理 = 一张卡。
 *
 * 同一份源常常喂多条映射(人一份、房一份),如果按「映射」一行铺开,左边三列会整段重复;
 * 所以卡的上半段(source → raw → pipeline)只画一次,下半段按映射分叉。
 */
/** 同一份源 + 同一条治理收成一组,它们的 source/raw/pipeline 三段完全重复。 */
function groupChains(chains: FlowChain[]): FlowChain[][] {
	const groups = new Map<string, FlowChain[]>();
	for (const chain of chains) {
		const key = `${chain.source.id}|${chain.pipeline?.id ?? ""}`;
		const group = groups.get(key);
		if (group) group.push(chain);
		else groups.set(key, [chain]);
	}
	return Array.from(groups.values());
}

function ChainCard({ group, labelOf }: { group: FlowChain[]; labelOf: (type: string) => string }) {
	const { source, pipeline } = group[0];
	const lead = group.find((chain) => !chain.breakAt);
	const connected = group.length > 0 && group.some((chain) => chain.mapping);
	const canSync = useHasPerm("sys:data_source:sync");
	// 运行状态放在整张卡上:同一数据源的几条映射共用一轮同步,进度也只该出现一份。
	const runState = useSourceRun(source.id);
	const runAction = (chain: FlowChain) => {
		if (!canSync || !chain.mapping) return undefined;
		const disabledReason =
			source.status !== 1
				? "数据源已停用"
				: pipeline?.status !== 1
					? "数据治理已停用"
					: chain.mapping.status !== 1
						? "数据映射已停用"
						: undefined;
		return (
			<ChainRunButton
				state={runState}
				mappingId={chain.mapping.id}
				disabled={Boolean(disabledReason)}
				disabledReason={disabledReason}
			/>
		);
	};

	return (
		<Card size="sm" className="gap-0">
			<div className="flex items-center justify-between gap-2 px-3 pt-2.5">
				<div className="flex min-w-0 items-center gap-2">
					<span className="truncate font-heading text-sm font-medium">{source.name}</span>
					<Tag variant="secondary">{source.status === 1 ? "启用" : "停用"}</Tag>
					{group.length > 1 ? (
						<span className="shrink-0 text-xs text-muted-foreground">{group.length} 条映射</span>
					) : null}
				</div>
				{lead ? (
					<Tag variant="outline" className="shrink-0 border-success/40 text-success">
						链路完整
					</Tag>
				) : (
					<span className="shrink-0 text-xs text-muted-foreground">
						{breakHint(group[0], group[0].mapping ? labelOf(group[0].mapping.targetSubjectType) : undefined)}
					</span>
				)}
			</div>
			{runState.run ? (
				<div className="px-3 pt-1.5">
					{runState.run.runStatus === "pending" || runState.run.runStatus === "running" ? (
						<SyncRunProgress run={runState.run} />
					) : (
						<div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
							<SyncStatusTag status={runState.run.runStatus} />
							<span
								className={runState.run.error ? "min-w-0 truncate text-destructive" : "min-w-0 truncate"}
								title={runState.run.error}
							>
								{syncRunSummary(runState.run)}
							</span>
							{runState.run.startedAt ? (
								<span className="whitespace-nowrap">{formatLocalMinute(runState.run.startedAt)}</span>
							) : null}
							<Link to="/data-system/sync-logs" className="ml-auto whitespace-nowrap text-primary hover:underline">
								查看日志
							</Link>
						</div>
					)}
				</div>
			) : null}
			<div className="overflow-x-auto px-3 pt-1.5 pb-3">
				{/* 固定栅格而不是 flex:断点卡片里分叉区只有一行,flex 会把治理那格拉宽,卡片之间列就对不齐。 */}
				<div className="grid min-w-[44rem] grid-cols-[minmax(0,1fr)_1.25rem_minmax(0,1fr)_1.25rem_minmax(0,1fr)_1.25rem_minmax(0,2fr)] items-start gap-y-1">
					<StageCell
						stage="source"
						label={source.name}
						detail={`${source.config.fields.length} 个有效列 · ${source.status === 1 ? "启用" : "停用"}`}
						to="/data-system/sources"
						open={source.id}
					/>
					<Connector solid />
					<StageCell
						stage="raw"
						label={`${group[0].rawCount} 行`}
						detail="导入的 Excel 原始行"
						to="/data-system/raw"
						open={source.id}
						param="source"
					/>
					<Connector solid />
					{pipeline ? (
						<StageCell
							stage="pipeline"
							label={pipeline.name}
							detail={`${pipeline.steps.length} 步 · 产出 ${pipeline.fields.length} 个字段`}
							to="/data-system/pipelines"
							open={pipeline.id}
						/>
					) : (
						<StageCell
							stage="pipeline"
							label="未配置"
							detail="点这里新建数据治理"
							to="/data-system/pipelines"
							create={source.id}
						/>
					)}
					<Connector solid={connected} />
					{/* 映射分叉:列表左对齐竖排,每条分支自带「映射 → 档案」。 */}
					{/* 分叉区放两条分支,占两格宽,否则映射名被挤成省略号。 */}
					<div className="flex min-w-0 flex-col justify-start gap-1.5 border-l-2 border-border pl-2">
						{group.map((chain, index) => (
							<div
								key={chain.key}
								className="grid min-w-0 grid-cols-[minmax(0,1fr)_1.25rem_minmax(0,1fr)] items-stretch"
							>
								{chain.mapping ? (
									<StageCell
										stage="mapping"
										label={chain.mapping.name}
										detail={
											chain.mapping.mapping.mode === "link"
												? "仅关联记录"
												: `${Object.keys(chain.mapping.mapping.fieldMap ?? {}).length} 个写入字段`
										}
										header={index === 0}
										to="/data-system/mappings"
										open={chain.mapping.id}
									/>
								) : pipeline ? (
									<StageCell
										stage="mapping"
										label="未配置"
										detail="点这里新建数据映射"
										header={index === 0}
										to="/data-system/mappings"
										create={pipeline.id}
									/>
								) : (
									<StageCell stage="mapping" label="未配置" detail="先配置数据治理" header={index === 0} />
								)}
								<Connector solid={Boolean(chain.mapping) && chain.subjectCount > 0} />
								{!chain.mapping ? (
									<StageCell stage="subject" label="未配置" detail="还没有数据映射" header={index === 0} />
								) : chain.subjectId ? (
									<StageCell
										stage="subject"
										label={labelOf(chain.mapping.targetSubjectType)}
										detail={`${chain.subjectCount} 条档案`}
										header={index === 0}
										to="/data-system/subjects"
										open={chain.subjectId}
										action={runAction(chain)}
									/>
								) : chain.subjectCount > 0 ? (
									<StageCell
										stage="subject"
										label={labelOf(chain.mapping.targetSubjectType)}
										detail={`${chain.subjectCount} 条档案`}
										header={index === 0}
										to="/data-system/subjects"
										open={chain.mapping.targetSubjectType}
										param="subjectType"
										action={runAction(chain)}
									/>
								) : (
									<StageCell
										stage="subject"
										label={labelOf(chain.mapping.targetSubjectType)}
										detail="还没有档案，点这里新建"
										header={index === 0}
										to="/data-system/subjects"
										create={chain.mapping.targetSubjectType}
										createParam="createType"
										action={runAction(chain)}
									/>
								)}
							</div>
						))}
					</div>
				</div>
			</div>
		</Card>
	);
}

/** 一个数据源的一轮同步:按钮、轮询和进度条共用同一条 run。 */
function useSourceRun(sourceId: string) {
	const client = useQueryClient();
	const [runId, setRunId] = useState("");
	const [requestedAt, setRequestedAt] = useState(0);
	const request = useMutation({
		...dataApi.syncRuns.request.mutationOptions(),
		onSuccess: (run) => {
			setRunId(run.id);
			setRequestedAt(Date.now());
			toast.message("已开始运行，跑完会在这里提示");
			// 同一查询 key 不会因为 runId 变化自动重取:必须主动失效,否则新 run 永远停在旧结果上。
			void client.invalidateQueries({ queryKey: dataApi.syncRuns.list.queryOptions(sourceId, 1, 1).queryKey });
		},
		onError: (error) => toast.error(toApiError(error).message),
	});
	// 排队中的任务不阻塞页面:盯着这条 run 的状态,结束时报出结果。
	// 不只在本次点击后查:刷新页面时也要能看见别的会话正在跑的进度。
	const latest = useQuery({
		...dataApi.syncRuns.list.queryOptions(sourceId, 1, 1),
		refetchInterval: (query) => {
			if (runId) return 1500;
			const current = query.state.data?.rows?.[0];
			return current && (current.runStatus === "pending" || current.runStatus === "running") ? 1500 : false;
		},
	});
	const latestRun = latest.data?.rows?.[0];
	const activeRun =
		latestRun && (latestRun.runStatus === "pending" || latestRun.runStatus === "running") ? latestRun : undefined;
	const run = runId ? (latestRun?.id === runId ? latestRun : undefined) : (activeRun ?? latestRun);
	useEffect(() => {
		if (!runId) return;
		// 请求后的列表已刷新，但最新一条不是本次 run：被更新的运行挤掉时停止轮询，避免永久运行中。
		if (
			latest.isSuccess &&
			!latest.isFetching &&
			requestedAt > 0 &&
			latest.dataUpdatedAt >= requestedAt &&
			latestRun?.id !== runId
		) {
			setRunId("");
			setRequestedAt(0);
			return;
		}
		if (!run || run.id !== runId) return;
		if (run.runStatus !== "success" && run.runStatus !== "failed") return;
		setRunId("");
		setRequestedAt(0);
		if (run.runStatus === "success") {
			toast.success(
				`运行完成 · 读取 ${run.fetchedRows} 行 · 更新 ${run.updatedSubjects} 份档案${run.createdSubjects ? ` · 新建 ${run.createdSubjects} 份` : ""} / ${run.updatedFields} 个字段${run.skippedFields ? ` · 跳过 ${run.skippedFields} 个` : ""}`,
			);
		} else {
			toast.error(`运行失败：${run.error || "未知错误"}`);
		}
		// 跑完刷新整条输送带的计数,卡片上的「原始行 / 档案数」跟着变。
		void client.invalidateQueries({ queryKey: ["data-system"] });
	}, [run, runId, requestedAt, latestRun, latest.isSuccess, latest.isFetching, latest.dataUpdatedAt, client]);
	return {
		run,
		running: Boolean(runId) || Boolean(activeRun),
		request,
		start: (mappingId?: string) => request.mutate({ sourceId, mappingId }),
	};
}

type SourceRunState = ReturnType<typeof useSourceRun>;

/** 运行按钮只负责触发;进度由卡片统一显示。 */
function ChainRunButton({
	state,
	mappingId,
	disabled = false,
	disabledReason,
}: {
	state: SourceRunState;
	mappingId: string;
	disabled?: boolean;
	disabledReason?: string;
}) {
	return (
		<ActionIconButton
			label={disabled ? (disabledReason ?? "暂不可运行") : state.running ? "正在运行…" : "运行这条链路"}
			disabled={disabled || state.request.isPending || state.running}
			onClick={() => state.start(mappingId)}
		>
			{state.running ? <Loader2 className="size-3.5 animate-spin" /> : <Play className="size-3.5" />}
		</ActionIconButton>
	);
}

type StageSpec = {
	stage: FlowStage;
	label: string;
	detail: string;
	/** 有 open 才可点;param 决定深链参数名(原始数据是 source,档案类型是 subjectType)。 */
	to?:
		| "/data-system/sources"
		| "/data-system/raw"
		| "/data-system/pipelines"
		| "/data-system/mappings"
		| "/data-system/subjects";
	open?: string;
	param?: "open" | "source" | "subjectType";
	/** 未配置时点了直接打开新建弹窗,值是预填的 id/类型。 */
	create?: string;
	createParam?: "create" | "createType";
	/** 分叉里只有第一行画列名 —— 下面的分支共用同一个表头。 */
	header?: boolean;
	/** 格子右下角的动作按钮(如「运行这条链路」),不放进链接里。 */
	action?: ReactNode;
};

function StageCell(props: StageSpec) {
	const Icon = STAGE_ICONS[props.stage];
	const search: Record<string, string> | null = props.open
		? { [props.param ?? "open"]: props.open }
		: props.create
			? { [props.createParam ?? "create"]: props.create }
			: null;
	const body = (
		<>
			<span className="flex min-w-0 items-center gap-1.5">
				{/* 可点的环节图标用品牌蓝,未配置的灰掉 —— 光看颜色就知道哪一段断着。 */}
				<Icon
					className={cn("size-3.5 shrink-0", props.open ? "text-primary" : "text-muted-foreground/60")}
					aria-hidden="true"
				/>
				<span className="truncate text-xs font-medium" title={props.label}>
					{props.label}
				</span>
			</span>
			<span className="truncate text-xs text-muted-foreground">{props.detail}</span>
		</>
	);
	return (
		<div className="flex min-w-0 flex-col justify-start">
			{props.header === false ? (
				<span className="mb-1 block h-4" aria-hidden="true" />
			) : (
				<span className="mb-1 block h-4 text-xs tracking-[0.05em] text-muted-foreground">
					{flowStageLabels[props.stage]}
				</span>
			)}
			<div className="relative min-w-0">
				{!props.to || !search ? (
					<div className="flex min-w-0 flex-col gap-0.5 rounded-md border border-dashed border-border-strong px-2.5 py-2">
						{body}
					</div>
				) : (
					<Link
						to={props.to}
						search={search}
						className={`${props.open ? nodeClass : `${nodeClass} border-dashed`} ${props.action ? "pr-8" : ""}`}
					>
						{body}
					</Link>
				)}
				{/* 动作按钮压在格子右上角,不占布局宽度。 */}
				{props.action ? <span className="absolute top-1 right-1">{props.action}</span> : null}
			</div>
		</div>
	);
}

function Connector({ solid }: { solid: boolean }) {
	return (
		<span className="mt-10 flex w-5 shrink-0 items-center justify-center" aria-hidden="true">
			{solid ? (
				<span className="flex w-full items-center text-muted-foreground">
					<span className="h-px flex-1 bg-border-strong" />
					<ChevronRight className="-ml-1 size-3.5 shrink-0" />
				</span>
			) : (
				<span className="h-0 w-full border-t border-dashed border-seal/60" />
			)}
		</span>
	);
}
