import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useMemo } from "react";
import { findNavNodeIn, NAV_ICON_MAP, navToneOf } from "#/components/layout/nav-config";
import { useNavNodes } from "#/components/layout/nav-data";
import { PageFrame } from "#/components/layout/page-frame";
import { PageHeader } from "#/components/layout/page-header";
import { Tag } from "#/components/ui/tag";
import { biApi } from "#/lib/api/bi";
import { cn } from "#/lib/utils";

const BI_PAGE_DESCRIPTIONS: Record<string, string> = {
	"/bi/sources": "连接 MySQL / PostgreSQL 业务库,维护凭据并探测连通性、读取表结构。",
	"/bi/mappings": "把分组字段里的零散取值归并到统一口径,支持按目标分组补齐全部分组。",
	"/bi/filters": "保存可复用的关联表与条件树,供指标配置直接引用。",
	"/bi/metrics": "定义分组、聚合与同比 / 环比 / 占比等变体,并实时预览查询结果。",
	"/bi/sheets": "由多个指标列拼成分析报表,支持多级表头、格式与合计行。",
	"/bi/reports": "在画布上组合图表、指标与文本,生成可分享的可视化报告。",
	"/bi/shares": "向其他用户分享指标、报表与报告,管理接收人授权与撤销。",
};

const BI_PAGE_COUNT_META: Record<string, { unit: string }> = {
	"/bi/sources": { unit: "个数据源" },
	"/bi/mappings": { unit: "个映射" },
	"/bi/filters": { unit: "个筛选" },
	"/bi/metrics": { unit: "个指标" },
	"/bi/sheets": { unit: "张报表" },
	"/bi/reports": { unit: "份报告" },
};

/** 报表报告模块首页:由导航树派生可访问的子模块入口,附数据量(读取失败不阻塞)。 */
export function BiOverviewPage() {
	const nodes = useNavNodes();
	const node = useMemo(() => findNavNodeIn(nodes, "/bi"), [nodes]);
	const children = (node?.children ?? []).filter((child) => Boolean(child.path));

	const sourcesQuery = useQuery({
		...biApi.dataSources.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});
	const mappingsQuery = useQuery({
		...biApi.groupMappings.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});
	const filtersQuery = useQuery({
		...biApi.filters.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});
	const metricsQuery = useQuery({
		...biApi.metrics.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});
	const sheetsQuery = useQuery({
		...biApi.sheets.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});
	const reportsQuery = useQuery({
		...biApi.reports.list.queryOptions({ page: 1, pageSize: 1 }),
		retry: false,
	});

	const totals = useMemo<Record<string, number | undefined>>(
		() => ({
			"/bi/sources": sourcesQuery.data?.total,
			"/bi/mappings": mappingsQuery.data?.total,
			"/bi/filters": filtersQuery.data?.total,
			"/bi/metrics": metricsQuery.data?.total,
			"/bi/sheets": sheetsQuery.data?.total,
			"/bi/reports": reportsQuery.data?.total,
		}),
		[
			sourcesQuery.data?.total,
			mappingsQuery.data?.total,
			filtersQuery.data?.total,
			metricsQuery.data?.total,
			sheetsQuery.data?.total,
			reportsQuery.data?.total,
		],
	);

	if (!node) return null;
	const tone = navToneOf("/bi");

	return (
		<PageFrame className="page-enter">
			<PageHeader title={node.name} description={node.description} />

			{children.length === 0 ? (
				<p className="rounded-card border border-dashed border-border-strong bg-card px-4 py-12 text-center text-sm text-muted-foreground">
					暂无可访问的子页面,请联系管理员分配报表报告菜单权限。
				</p>
			) : (
				<div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
					{children.map((child) => {
						const path = child.path;
						if (!path) return null;
						const Icon = NAV_ICON_MAP[child.icon] ?? NAV_ICON_MAP["file-text"];
						const total = totals[path];
						const countMeta = BI_PAGE_COUNT_META[path];
						return (
							<Link
								key={path}
								to={path}
								className="group flex min-h-36 flex-col gap-3 rounded-card border border-border bg-card p-4 transition-[border-color,box-shadow] duration-150 ease-brand hover:border-border-strong hover:shadow-raise-1 focus-visible:outline-2 focus-visible:outline-primary focus-visible:outline-offset-2"
							>
								<div className="flex items-start justify-between gap-3">
									<span className={cn("grid size-9 shrink-0 place-items-center rounded-[10px]", tone.tile)}>
										<Icon className="size-4" aria-hidden="true" />
									</span>
									{typeof total === "number" && countMeta ? (
										<Tag variant="outline" className="tabular-nums">
											{total.toLocaleString()} {countMeta.unit}
										</Tag>
									) : null}
								</div>
								<div className="space-y-1">
									<h2 className="font-heading text-[15px] leading-snug font-semibold text-foreground">{child.name}</h2>
									<p className="text-sm leading-relaxed text-muted-foreground text-pretty">
										{BI_PAGE_DESCRIPTIONS[path] ?? "进入子模块查看与维护。"}
									</p>
								</div>
								<span className="mt-auto inline-flex items-center gap-1 text-xs font-medium text-primary">
									进入{child.name}
									<ChevronRight
										className="size-3.5 transition-transform duration-150 ease-brand group-hover:translate-x-0.5"
										aria-hidden="true"
									/>
								</span>
							</Link>
						);
					})}
				</div>
			)}
		</PageFrame>
	);
}
