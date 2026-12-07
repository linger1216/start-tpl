import { useQueries, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { LucideIcon } from "lucide-react";
import { ChevronRight, Database, FolderOpen, GitMerge, Table2, Workflow } from "lucide-react";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { StatCards } from "#/components/modules/shared/stat-cards";
import { Alert } from "#/components/ui/alert";
import { Card } from "#/components/ui/card";
import { RefreshButton } from "#/components/ui/refresh-button";
import { Spinner } from "#/components/ui/spinner";
import { Tag } from "#/components/ui/tag";
import { dataApi } from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import {
	breakHint,
	buildFlowChains,
	type FlowChain,
	type FlowStage,
	flowStageLabels,
} from "#/lib/data-system/flow-chains";
import { cn } from "#/lib/utils";

const STAGES: FlowStage[] = ["source", "raw", "pipeline", "mapping", "subject"];

const STAGE_ICONS: Record<FlowStage, LucideIcon> = {
	source: Database,
	raw: Table2,
	pipeline: Workflow,
	mapping: GitMerge,
	subject: FolderOpen,
};

/** 五段横向传递带;列宽平均分摊,连接列固定窄条。 */
const TRACK =
	"grid grid-cols-[minmax(0,1fr)_1.5rem_minmax(0,1fr)_1.5rem_minmax(0,1fr)_1.5rem_minmax(0,1fr)_1.5rem_minmax(0,1fr)] items-stretch";

/**
 * 数据流程 —— 数据建档的横向传递带。
 *
 * 数据建档本身不产生新内容,只是「读原始行 → 治理 → 映射 → 写档案」这条输送带;
 * 每条链路一行,一眼看出断在哪一段:断点用虚线 + 未配置占位,点节点直达对应页面详情。
 */
export function DataFlowPage() {
	const sources = useQuery(dataApi.sources.all.queryOptions({}));
	const pipelines = useQuery(dataApi.pipelines.all.queryOptions({}));
	const mappings = useQuery(dataApi.mappings.all.queryOptions({}));
	const subjects = useQuery(dataApi.subjects.all.queryOptions({}));
	const sourceRows = sources.data ?? [];

	// 原始行数只有按数据源查询的接口,所以一个源一次请求(pageSize=1 只取 total)。
	const rawQueries = useQueries({
		queries: sourceRows.map((source) => ({
			...dataApi.rawRecords.list.queryOptions({ sourceId: source.id, page: 1, pageSize: 1 }),
			select: (page: { total: number }) => page.total,
		})),
	});
	const rawCounts = Object.fromEntries(sourceRows.map((source, index) => [source.id, rawQueries[index]?.data ?? 0]));

	// 链路是纯计算,量级是「几十条」,不必为它做记忆化。
	const { chains, stats } = buildFlowChains({
		sources: sourceRows,
		pipelines: pipelines.data ?? [],
		mappings: mappings.data ?? [],
		subjects: subjects.data ?? [],
		rawCounts,
	});

	const errors = [sources, pipelines, mappings, subjects]
		.filter((query) => query.isError)
		.map((query) => toApiError(query.error).message);
	const busy = [sources, pipelines, mappings, subjects, ...rawQueries].some((query) => query.isFetching);
	const pending = [sources, pipelines, mappings, subjects].some((query) => query.isPending);
	const refresh = () => {
		for (const query of [sources, pipelines, mappings, subjects, ...rawQueries]) void query.refetch();
	};

	return (
		<PageFrame>
			<PageHeader
				title="数据流程"
				description="数据建档是一条输送带:读原始行 → 数据治理 → 数据映射 → 写入主体档案。每条链路一行,断在哪一段一眼可见,点节点直达对应页面。"
				actions={<RefreshButton busy={busy} onClick={refresh} />}
			/>
			{errors.length > 0 ? <Alert variant="danger">{errors.join("；")}</Alert> : null}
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
			{pending ? <Spinner className="size-4" /> : null}
			{!pending && sourceRows.length === 0 ? (
				<p className="text-sm text-muted-foreground">
					还没有数据源 —— 先到
					<Link to="/data-system/sources" className="mx-1 text-primary underline-offset-4 hover:underline">
						数据源
					</Link>
					配置一个 Excel 数据源,这条输送带才会开始流动。
				</p>
			) : null}
			{chains.length > 0 ? (
				<ol className="flex flex-col gap-3">
					{chains.map((chain) => (
						<li key={chain.key}>
							<ChainCard chain={chain} />
						</li>
					))}
				</ol>
			) : null}
		</PageFrame>
	);
}

function ChainCard({ chain }: { chain: FlowChain }) {
	const { source, pipeline, mapping } = chain;
	// 每一段是否接通:原始行挂在数据源上,所以「数据源 → 原始数据」恒通。
	const links = [true, Boolean(pipeline), Boolean(mapping), Boolean(mapping) && chain.subjectCount > 0];

	const nodes: NodeSpec[] = [
		{
			stage: "source",
			node: (body) => (
				<Link to="/data-system/sources" search={{ open: source.id }} className={nodeClass}>
					{body}
				</Link>
			),
			label: source.name,
			detail: `${source.config.fields.length} 个有效列 · ${source.status === 1 ? "启用" : "停用"}`,
		},
		{
			stage: "raw",
			node: (body) => (
				<Link to="/data-system/raw" search={{ source: source.id }} className={nodeClass}>
					{body}
				</Link>
			),
			label: `${chain.rawCount} 行`,
			detail: "导入的 Excel 原始行",
		},
		pipeline
			? {
					stage: "pipeline" as const,
					node: (body) => (
						<Link to="/data-system/pipelines" search={{ open: pipeline.id }} className={nodeClass}>
							{body}
						</Link>
					),
					label: pipeline.name,
					detail: `${pipeline.steps.length} 步 · 产出 ${pipeline.output.fields.length} 个字段`,
				}
			: { stage: "pipeline" as const, label: "未配置", detail: "还没有数据治理" },
		mapping
			? {
					stage: "mapping" as const,
					node: (body) => (
						<Link to="/data-system/mappings" search={{ open: mapping.id }} className={nodeClass}>
							{body}
						</Link>
					),
					label: mapping.name,
					detail: `${Object.keys(mapping.mapping.fieldMap).length} 个写入字段`,
				}
			: { stage: "mapping" as const, label: "未配置", detail: "还没有数据映射" },
		!mapping
			? { stage: "subject" as const, label: "未配置", detail: "还没有数据映射" }
			: chain.subjectId
				? {
						stage: "subject" as const,
						node: (body) => (
							<Link to="/data-system/subjects" search={{ open: chain.subjectId }} className={nodeClass}>
								{body}
							</Link>
						),
						label: mapping.targetSubjectType,
						detail: `${chain.subjectCount} 条档案`,
					}
				: {
						stage: "subject" as const,
						node: (body) => (
							<Link
								to="/data-system/subjects"
								search={{ subjectType: mapping.targetSubjectType }}
								className={nodeClass}
							>
								{body}
							</Link>
						),
						label: mapping.targetSubjectType,
						detail: chain.subjectCount > 0 ? `${chain.subjectCount} 条档案` : "还没有档案",
					},
	];

	return (
		<Card size="sm" className="gap-0">
			<div className="flex items-center justify-between gap-2 px-3 pt-2.5">
				<div className="flex min-w-0 items-center gap-2">
					<span className="truncate font-heading text-sm font-medium">{source.name}</span>
					<Tag variant="secondary">{source.status === 1 ? "启用" : "停用"}</Tag>
				</div>
				{chain.breakAt ? (
					<span className="shrink-0 text-[11px] text-muted-foreground">{breakHint(chain)}</span>
				) : (
					<Tag variant="outline" className="shrink-0 border-success/40 text-success">
						链路完整
					</Tag>
				)}
			</div>
			<div className="overflow-x-auto px-3 pt-1.5 pb-3">
				<div className={cn(TRACK, "min-w-[44rem] gap-y-1")}>
					{/* 五段表头只占节点列,连接列留空 —— 与下面的节点行同一条栅格。 */}
					{STAGES.flatMap((stage, index) => [
						<span key={`${stage}-label`} className="text-[11px] tracking-[0.05em] text-muted-foreground">
							{flowStageLabels[stage]}
						</span>,
						index < STAGES.length - 1 ? <span key={`${stage}-label-gap`} aria-hidden="true" /> : null,
					])}
					{nodes.flatMap((node, index) => [
						<NodeChip key={node.stage} {...node} />,
						index < nodes.length - 1 ? (
							<Connector key={`link-${node.stage}`} solid={links[index]} />
						) : (
							<span key={`link-gap-${node.stage}`} />
						),
					])}
				</div>
			</div>
		</Card>
	);
}

type NodeSpec = {
	stage: FlowStage;
	/** 有 node 才可点:它负责把内容包进带正确 search 参数的 Link;没有就是「未配置」占位。 */
	node?: (body: React.ReactNode) => React.ReactNode;
	label: string;
	detail: string;
};

const nodeClass =
	"flex min-w-0 flex-col gap-0.5 rounded-lg border border-border bg-background px-2.5 py-2 text-left outline-none transition-colors duration-150 ease-brand hover:border-primary focus-visible:ring-[2px] focus-visible:ring-ring/40";

function NodeChip({ stage, node, label, detail }: NodeSpec) {
	const Icon = STAGE_ICONS[stage];
	const body = (
		<>
			<span className="flex min-w-0 items-center gap-1.5">
				{/* 可点的环节图标用品牌蓝,未配置的灰掉 —— 光看颜色就知道哪一段断着。 */}
				<Icon
					className={cn("size-3.5 shrink-0", node ? "text-primary" : "text-muted-foreground/60")}
					aria-hidden="true"
				/>
				<span className="truncate text-xs font-medium" title={label}>
					{label}
				</span>
			</span>
			<span className="truncate text-[11px] text-muted-foreground">{detail}</span>
		</>
	);
	// 未配置的环节退成虚线占位,不可点 —— 断点处不该给出一个点了没反应的入口。
	if (!node) {
		return (
			<div className="flex min-w-0 flex-col gap-0.5 rounded-lg border border-dashed border-border-strong px-2.5 py-2">
				{body}
			</div>
		);
	}
	return <>{node(body)}</>;
}

function Connector({ solid }: { solid: boolean }) {
	return (
		<span className="flex items-center justify-center" aria-hidden="true">
			{solid ? (
				<span className="flex w-full items-center text-muted-foreground/70">
					<span className="h-px flex-1 bg-border-strong" />
					<ChevronRight className="-ml-1 size-3.5 shrink-0" />
				</span>
			) : (
				<span className="h-0 w-full border-t border-dashed border-seal/60" />
			)}
		</span>
	);
}
