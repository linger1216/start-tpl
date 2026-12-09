import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { LucideIcon } from "lucide-react";
import { ChevronRight, Database, FolderOpen, GitMerge, Table2, Workflow } from "lucide-react";
import { Spinner } from "#/components/ui/spinner";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "#/components/ui/tabs";
import { Tag } from "#/components/ui/tag";
import {
	dataApi,
	type RelatedSubject,
	type SubjectLink,
	type SubjectOrigin,
	type SubjectRelations,
} from "#/lib/api/data-system";
import { toApiError } from "#/lib/api/error";
import { cn } from "#/lib/utils";

const nodeClass =
	"flex min-w-0 flex-col gap-0.5 rounded-lg border border-border bg-background px-2 py-1.5 text-left outline-none transition-colors duration-150 ease-brand hover:border-primary focus-visible:ring-[2px] focus-visible:ring-ring/40";

/**
 * 档案关系视图,拆成两半:
 * - `RelatedData`:数据关联视角 —— 关联档案自己带着什么数据,只看值不看配置。
 * - `SubjectStructure`:关系构成视角 —— 谁构建了它(来源),它和谁相关(关系树)。
 *
 * 档案自己不产生数据,所以构成视角必须是图:来源是数据源 → 治理 → 映射 → 本档案的输送带,
 * 关联是本档案向其他档案发散的树。点任一节点都跳到那份记录的详情,不用先回清单去找。
 */
export function SubjectRelationsView({ id, name, type }: { id: string; name: string; type: string }) {
	const relations = useQuery(dataApi.subjectRelations.queryOptions(id));
	if (relations.isPending) return <Spinner className="size-4" />;
	if (relations.isError) return <p className="text-sm text-destructive">{toApiError(relations.error).message}</p>;
	const data = relations.data as SubjectRelations;
	return (
		<div className="space-y-4">
			<OriginsGraph origins={data.origins} currentName={name} />
			<RelationTree current={{ id, name, type }} related={data.related} />
		</div>
	);
}

/** 主体类型的中文名由服务端从已有的档案里汇总,页面上不出现英文类型码。 */
function useTypeLabel() {
	const types = useQuery(dataApi.subjectTypes.all.queryOptions());
	return (type: string) => types.data?.find((item) => item.type === type)?.label || type || "未分类";
}

/** 点关联档案进它的详情页,和从清单点「详情」是同一个页面。 */
/**
 * 数据关联视角:关联档案各自的数据。按主体类型分组,字段按「名 值」平铺 ——
 * 这里不出现业务键、字段类型这些配置,看的是数据本身。
 */
export function RelatedDataView({ id }: { id: string }) {
	const relations = useQuery(dataApi.subjectRelations.queryOptions(id));
	const typeLabel = useTypeLabel();
	if (relations.isPending) return <Spinner className="size-4" />;
	if (relations.isError) return <p className="text-sm text-destructive">{toApiError(relations.error).message}</p>;
	const data = relations.data as SubjectRelations;
	if (data.related.length === 0) {
		return (
			<section className="rounded-lg border border-dashed border-border-strong px-3 py-2 text-sm text-muted-foreground">
				暂无关联档案 —— 两份档案有同名字段且取值相同时,这里会自动连起来。
			</section>
		);
	}
	const groups = groupByType(data.related);
	return (
		<section className="space-y-2">
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs font-medium text-muted-foreground">关联档案的数据</span>
				<Tag variant="secondary" className="tabular-nums text-xs">
					{data.related.length} 份
				</Tag>
			</div>
			<Tabs variant="card" defaultValue={groups[0][0]}>
				<TabsList>
					{groups.map(([type, items]) => (
						<TabsTrigger key={type} value={type}>
							{typeLabel(type)}
							<span className="ml-1 text-[11px] opacity-60 tabular-nums">{items.length}</span>
						</TabsTrigger>
					))}
				</TabsList>
				{groups.map(([type, items]) => (
					<TabsContent key={type} value={type} className="pt-2">
						<ul className="divide-y divide-border rounded-lg border border-border">
							{items.map((item) => (
								<li key={item.id} className="px-2.5 py-1.5">
									<Link
										to="/data-system/subjects/$id"
										params={{ id: item.id }}
										className="text-xs font-medium hover:text-primary hover:underline"
									>
										{item.subjectName}
									</Link>
									<dl className="mt-1 space-y-0.5">
										{item.fields.map((field) => {
											const linked = item.links.some((link) => link.targetFieldKey === field.key);
											return (
												<div key={field.key} className="flex min-w-0 items-baseline gap-2 text-[11px]">
													<dt className="w-16 shrink-0 truncate text-muted-foreground">{field.label}</dt>
													<dd
														className={cn(
															"min-w-0 flex-1 truncate",
															linked ? "font-medium text-primary" : "text-foreground",
														)}
														title={field.value}
													>
														{field.type === "date" ? field.value.slice(0, 10) : field.value}
													</dd>
												</div>
											);
										})}
									</dl>
								</li>
							))}
						</ul>
					</TabsContent>
				))}
			</Tabs>
			<p className="flex items-center gap-1 text-[11px] text-muted-foreground">
				<Table2 className="size-3 shrink-0" aria-hidden="true" />
				高亮的值是和这份档案相同的取值。
			</p>
		</section>
	);
}

/** 按主体类型分组,类型少时读起来像目录;组内保持接口顺序。 */
function groupByType(related: RelatedSubject[]): Array<[string, RelatedSubject[]]> {
	const groups = new Map<string, RelatedSubject[]>();
	for (const item of related) {
		const type = item.subjectType || "未分类";
		const bucket = groups.get(type);
		if (bucket) bucket.push(item);
		else groups.set(type, [item]);
	}
	return Array.from(groups.entries());
}

function OriginsGraph({ origins, currentName }: { origins: SubjectOrigin[]; currentName: string }) {
	if (origins.length === 0) {
		return (
			<section className="rounded-lg border border-dashed border-border-strong px-3 py-2 text-sm text-muted-foreground">
				这份档案还没有数据来源 —— 导入 Excel 后这里会出现「数据源 → 数据治理 → 数据映射」的写入路径。
			</section>
		);
	}
	return (
		<section className="space-y-1.5">
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs font-medium text-muted-foreground">构建来源</span>
				<Tag variant="secondary" className="tabular-nums text-xs">
					{origins.length} 条路径
				</Tag>
			</div>
			<div className="space-y-1.5">
				{origins.map((origin) => (
					<div
						key={originKey(origin)}
						className="grid min-w-[42rem] grid-cols-[minmax(0,1fr)_1.25rem_minmax(0,1fr)_1.25rem_minmax(0,1fr)_1.25rem_minmax(0,1.3fr)] items-center gap-1 overflow-x-auto rounded-lg border border-border/70 px-2 py-2"
					>
						<GraphNode
							Icon={Database}
							title={origin.sourceName || "（不可见的数据源）"}
							detail={origin.fileName ? `${origin.fileName}${origin.sheet ? ` · ${origin.sheet}` : ""}` : "原始数据"}
							to="/data-system/sources"
							open={origin.sourceId}
						/>
						<Arrow />
						<GraphNode
							Icon={Workflow}
							title={origin.pipelineName || "（不可见的治理配置）"}
							detail="数据治理"
							to="/data-system/pipelines"
							open={origin.pipelineId}
						/>
						<Arrow />
						<GraphNode
							Icon={GitMerge}
							title={origin.mappingName || "（不可见的映射）"}
							detail="数据映射"
							to="/data-system/mappings"
							open={origin.mappingId}
						/>
						<Arrow />
						<div className={cn(nodeClass, "cursor-default hover:border-border")}>
							<span className="flex min-w-0 items-center gap-1.5">
								<FolderOpen className="size-3.5 shrink-0 text-hue-emerald-fg" aria-hidden="true" />
								<span className="truncate text-xs font-medium" title={currentName}>
									{currentName}
								</span>
								<span className="ml-auto shrink-0 text-[10px] text-muted-foreground tabular-nums">
									{origin.rows} 行
								</span>
							</span>
							<span className="flex min-w-0 flex-wrap items-center gap-1" title={origin.fields.join("、")}>
								{origin.fields.slice(0, 3).map((field) => (
									<Tag key={field} variant="secondary" className="text-[10px]">
										{field}
									</Tag>
								))}
								{origin.fields.length > 3 ? (
									<Tag variant="ghost" className="text-[10px]">
										+{origin.fields.length - 3}
									</Tag>
								) : null}
							</span>
						</div>
					</div>
				))}
			</div>
		</section>
	);
}

function originKey(origin: SubjectOrigin) {
	return [origin.sourceId, origin.pipelineId, origin.mappingId, origin.fileName, origin.sheet].join("|");
}

type GraphTarget =
	| "/data-system/sources"
	| "/data-system/pipelines"
	| "/data-system/mappings"
	| "/data-system/subjects";

/** 图上的一个节点:有 id 且目标页面存在就是链接,否则退成静态卡片(不给出点了没反应的入口)。 */
function GraphNode({
	Icon,
	title,
	detail,
	to,
	open,
	tone,
}: {
	Icon: LucideIcon;
	title: string;
	detail?: string;
	to?: GraphTarget;
	open?: string;
	tone?: string;
}) {
	const body = (
		<>
			<span className="flex min-w-0 items-center gap-1.5">
				<Icon className={cn("size-3.5 shrink-0", tone ?? "text-primary")} aria-hidden="true" />
				<span className="truncate text-xs font-medium" title={title}>
					{title}
				</span>
			</span>
			{detail ? <span className="truncate text-[11px] text-muted-foreground">{detail}</span> : null}
		</>
	);
	if (!to || !open) {
		return <div className={cn(nodeClass, "cursor-default hover:border-border")}>{body}</div>;
	}
	return (
		<Link to={to} search={{ open }} className={nodeClass}>
			{body}
		</Link>
	);
}

function Arrow() {
	return (
		<span className="flex items-center justify-center text-muted-foreground/70" aria-hidden="true">
			<span className="flex w-full items-center">
				<span className="h-px flex-1 bg-border-strong" />
				<ChevronRight className="-ml-1 size-3 shrink-0" />
			</span>
		</span>
	);
}

/**
 * 关联树 —— 本档案在左,共享字段值的档案在右,每条边写明「字段 = 值」。
 *
 * 关系通常是一两份档案各连若干条,横向树比力导向图读得快;全库拓扑是「数据流程」页的事。
 */
function RelationTree({
	current,
	related,
}: {
	current: { id: string; name: string; type: string };
	related: RelatedSubject[];
}) {
	const typeLabel = useTypeLabel();
	if (related.length === 0) {
		return (
			<section className="rounded-lg border border-dashed border-border-strong px-3 py-2 text-sm text-muted-foreground">
				暂无关联档案 —— 两份档案有同名字段(业务键或中文名相同)且取值相同、非空时,这里会自动连起来。
			</section>
		);
	}
	const rows = related.length;
	return (
		<section className="space-y-1.5">
			<div className="flex items-center justify-between gap-2">
				<span className="text-xs font-medium text-muted-foreground">关联档案</span>
				<Tag variant="secondary" className="tabular-nums text-xs">
					{rows} 份
				</Tag>
			</div>
			<div className="flex items-start gap-3">
				<div
					className={cn(
						nodeClass,
						"w-52 shrink-0 cursor-default border-primary/40 bg-primary/5 hover:border-primary/40",
					)}
				>
					<span className="flex min-w-0 items-center gap-1.5">
						<FolderOpen className="size-3.5 shrink-0 text-primary" aria-hidden="true" />
						<span className="truncate text-xs font-medium" title={current.name}>
							{current.name}
						</span>
					</span>
					<span className="text-[10px] text-muted-foreground">{typeLabel(current.type)}</span>
				</div>
				{/* 竖脊用容器的左边框,每行一条横线接过去 —— 树的分叉靠线,不靠缩进猜。 */}
				<div className="min-w-0 flex-1 border-l-2 border-border-strong py-0.5 pl-4">
					<div className="space-y-2">
						{related.map((item) => (
							<div key={item.id} className="relative">
								<span className="absolute -left-4 top-4 h-px w-4 bg-border-strong" aria-hidden="true" />
								<Link to="/data-system/subjects/$id" params={{ id: item.id }} className={nodeClass}>
									<span className="flex min-w-0 items-center gap-1.5">
										<FolderOpen className="size-3.5 shrink-0 text-hue-emerald-fg" aria-hidden="true" />
										<span className="truncate text-xs font-medium">{item.subjectName}</span>
										<span className="ml-auto shrink-0">
											<Tag variant="outline" className="text-[10px]">
												{typeLabel(item.subjectType)}
											</Tag>
										</span>
									</span>
									<span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-muted-foreground">
										{item.links.map((link) => (
											<span key={linkKey(link)} className="inline-flex min-w-0 items-center gap-1">
												<EdgeChip label={link.fieldLabel || link.fieldKey} />
												<span>=</span>
												<span className="max-w-32 truncate font-medium text-foreground" title={link.value}>
													{link.value}
												</span>
												{link.targetFieldKey !== link.fieldKey ? (
													<span className="truncate" title={link.targetFieldLabel || link.targetFieldKey}>
														（对方 {link.targetFieldLabel || link.targetFieldKey}）
													</span>
												) : null}
											</span>
										))}
									</span>
								</Link>
							</div>
						))}
					</div>
				</div>
			</div>
			<p className="flex items-center gap-1 text-[11px] text-muted-foreground">
				<Table2 className="size-3 shrink-0" aria-hidden="true" />
				关联规则:两份档案有同名字段(业务键或中文名相同)且取值相同、非空,即自动建立关联。
			</p>
		</section>
	);
}

function linkKey(link: SubjectLink) {
	return `${link.fieldKey}|${link.targetFieldKey}`;
}

function EdgeChip({ label }: { label: string }) {
	return (
		<span className="inline-flex shrink-0 items-center rounded-sm border border-border px-1 py-px font-mono text-[10px] text-foreground">
			{label}
		</span>
	);
}
